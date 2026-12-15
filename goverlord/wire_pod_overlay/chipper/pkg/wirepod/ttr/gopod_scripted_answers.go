// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_scripted_answers.go
package wirepod_ttr

import (
	"io"
	"os"
	"os/user"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/kercre123/wire-pod/chipper/pkg/logger"
	"github.com/sashabaranov/go-openai"
)

type gopodDraftLine struct {
	Who  string `json:"who"`
	Text string `json:"text"`
}

type gopodDraftAnswer struct {
	Brobot     string           `json:"brobot"`
	Points     []string         `json:"points"`
	Cue        string           `json:"cue"` // edit to change the animation
	Say        string           `json:"say"` // edit to change the words
	Spoken     []string         `json:"spoken"`
	LLMSeconds float64          `json:"llm_seconds"`
	Moves      []gopodDraftMove `json:"moves,omitempty"`
}

type gopodDraftQuestion struct {
	N        int                `json:"n"`
	Chapter  string             `json:"chapter,omitempty"`
	Topic    string             `json:"topic,omitempty"`
	To       string             `json:"to"`      // "Brobot 1", "Brobot 2" or "Brobots"
	Ask      string             `json:"ask"`     // the operator's line
	ReadBy   string             `json:"read_by"` // the reporter who reads it out
	Before   []gopodDraftLine   `json:"before,omitempty"`
	Answers  []gopodDraftAnswer `json:"answers"`
	After    []gopodDraftLine   `json:"after,omitempty"`
	Pictures []string           `json:"pictures,omitempty"`
}

type gopodDraft struct {
	About     string               `json:"about"`
	Run       string               `json:"run"`
	Model     string               `json:"model"`
	Score     string               `json:"score"`
	Seconds   float64              `json:"seconds"`
	Opening   []gopodDraftLine     `json:"opening"`
	Closing   []gopodDraftLine     `json:"closing,omitempty"` // the reporters' closing (bookends_from_draft)
	Questions []gopodDraftQuestion `json:"questions"`
	Ending    []gopodDraftLine     `json:"ending"`
	Closer    []gopodDraftLine     `json:"closer,omitempty"`
}

var gopodScript = struct {
	sync.Mutex
	pending  map[string]gopodDraftAnswer // esn -> the draft's answer to its next question
	ask      map[string]string           // esn -> that question
	readBy   string                      // the reporter who reads the next question ("" = read_by)
	asking   string                      // the question being put in now
	moves    map[string][]gopodDraftMove // esn -> the moves of the answer being said
	logged   map[string][]gopodDraftMove // esn -> those moves, for the session score
	movesAt  []string                    // every move phrase in the playing draft, lower case
	own      bool
	chapter  string
	pictures []string
}{pending: map[string]gopodDraftAnswer{}, ask: map[string]string{}, moves: map[string][]gopodDraftMove{}, logged: map[string][]gopodDraftMove{}}

var gopodPageHidden atomic.Bool

// GopodPageShown: the chat page is showing (true) or hidden - another tab, minimised.
func GopodPageShown(shown bool) {
	if shown {
		gopodPageSeenMS.Store(time.Now().UnixMilli())
	}
	changed := gopodPageHidden.Swap(!shown) != !shown
	if changed {
		gopodPagePause(!shown)
	} else if shown && gopodBrobotsSettings.Session.PageHiddenFile != "" {
		os.Remove(filepath.Join(gopodChipperRoot(), gopodBrobotsSettings.Session.PageHiddenFile))
	}
}

// gopodPagePause: the run is paused - its flag and its paused line - only once the page has stayed
// hidden session.pause_after_ms; shown again before then, nothing is said.
var gopodPagePauseState = struct {
	sync.Mutex
	timer  *time.Timer
	paused bool
}{}

func gopodPagePause(hidden bool) {
	gopodPagePauseState.Lock()
	defer gopodPagePauseState.Unlock()
	if gopodPagePauseState.timer != nil {
		gopodPagePauseState.timer.Stop()
		gopodPagePauseState.timer = nil
	}
	if !hidden {
		if gopodPagePauseState.paused {
			gopodPagePauseState.paused = false
			go gopodPageHiddenFlag(false)
		}
		return
	}
	if gopodPagePauseState.paused {
		return
	}
	if gopodRunCheckSilent() {
		return
	}
	gopodPagePauseState.timer = time.AfterFunc(time.Duration(gopodBrobotsSettings.Session.PauseAfterMS)*time.Millisecond, func() {
		gopodPagePauseState.Lock()
		if !gopodPageHidden.Load() || gopodPagePauseState.paused {
			gopodPagePauseState.Unlock()
			return
		}
		gopodPagePauseState.paused = true
		gopodPagePauseState.timer = nil
		gopodPagePauseState.Unlock()
		gopodPageHiddenFlag(true)
	})
}

// gopodPageHiddenFlag: the song engine waits before its next step while session.page_hidden_file
// exists; Goverlord says the run's paused_text / continues_text (a song, the draft, or a session
// replay).
func gopodPageHiddenFlag(hidden bool) {
	ss := gopodBrobotsSettings.Session
	if ss.PageHiddenFile != "" {
		flag := filepath.Join(gopodChipperRoot(), ss.PageHiddenFile)
		if hidden {
			gopodWriteFile(flag, nil, 0o666)
		} else {
			os.Remove(flag)
		}
	}
	name := ""
	if r, ok := gopodRunNow(); ok {
		name = gopodRunText("{run}", r.Name)
	} else if gopodReplayPlaying.Load() {
		name, _ = gopodReplayNow.Load().(string)
	}
	if name == "" {
		return
	}
	text := ss.ContinuesText
	if hidden {
		text = strings.ReplaceAll(ss.PausedText, "{run}", name)
		logger.Println("GOPOD_SESSION " + text)
		GopodChatFeedAdd(gopodBrobotsSettings.SignOff.SystemRole, text)
		return
	}
	gopodSessionSay(strings.ReplaceAll(text, "{run}", name))
}

// gopodScriptWaitAnswered waits for each answer to start (the reporter reads the question first)
// and then to be said; with two answers (the sign-off), the brother's too, if he hasn't already
// answered.
func gopodScriptWaitAnswered(answers int) {
	deadline := time.Now().Add(gopodTiming("scripted_answers_max_seconds"))
	waitStart := gopodTiming("scripted_first_answer_wait_seconds")
	for i := 0; i < answers; i++ {
		start := time.Now().Add(waitStart)
		for !gopodReplyBusy() && time.Now().Before(start) {
			time.Sleep(200 * time.Millisecond)
		}
		for gopodReplyBusy() && time.Now().Before(deadline) {
			time.Sleep(200 * time.Millisecond)
		}
		waitStart = gopodTiming("scripted_next_answer_wait_seconds")
	}
}

// gopodScriptAnswer: the draft's answer for this Brobot's question, while the draft is playing
// ("cue___ words"); taken once.
func gopodScriptAnswer(esn, question string) (string, bool) {
	gopodScript.Lock()
	defer gopodScript.Unlock()
	a, ok := gopodScript.pending[esn]
	if !ok {
		return "", false
	}
	if !gopodSameQuestion(gopodAddressWords(gopodScript.ask[esn]), gopodAddressWords(question)) {
		logger.Println("GOPOD_SCRIPT not the draft's question, the LLM answers: " + question)
		return "", false
	}
	delete(gopodScript.pending, esn)
	for _, p := range a.Points {
		go gopodCoverageMark(p)
	}
	gopodScript.moves[esn] = append([]gopodDraftMove(nil), a.Moves...)
	gopodScript.logged[esn] = append([]gopodDraftMove(nil), a.Moves...)
	say := gopodScriptFill(esn, a.Say)
	if a.Cue == "" {
		return say, true
	}
	return a.Cue + gopodAnimationMarker + " " + say, true
}

// gopodScriptTakeLoggedMoves: the moves of this Brobot's scripted answer, once, for the session
// score (gopod_session_log.go).
func gopodScriptTakeLoggedMoves(esn string) []gopodDraftMove {
	gopodScript.Lock()
	defer gopodScript.Unlock()
	m := gopodScript.logged[esn]
	delete(gopodScript.logged, esn)
	return m
}

// gopodChatStream is the LLM's reply stream, or a draft's answer standing in for it.
type gopodChatStream interface {
	Recv() (openai.ChatCompletionStreamResponse, error)
}

type gopodScriptedStream struct {
	text string
	sent bool
}

func (s *gopodScriptedStream) Recv() (openai.ChatCompletionStreamResponse, error) {
	if s.sent {
		return openai.ChatCompletionStreamResponse{}, io.EOF
	}
	s.sent = true
	return openai.ChatCompletionStreamResponse{Choices: []openai.ChatCompletionStreamChoice{
		{Delta: openai.ChatCompletionStreamChoiceDelta{Content: s.text}},
	}}, nil
}

// gopodHomePath: "~/" as the home of the user who owns GOPOD's overlay folder (Wire-Pod runs as
// root).
func gopodHomePath(path string) string {
	path = strings.TrimSpace(path)
	if !strings.HasPrefix(path, "~/") {
		return path
	}
	_, uid, _ := gopodRecordRoot()
	home := ""
	if u, err := user.LookupId(strconv.Itoa(uid)); err == nil {
		home = u.HomeDir
	}
	return filepath.Join(home, path[2:])
}

// gopodReporterHost: the reporter host ("Brobot 3") for a name or its label ("Reporter 1, Brobot
// 3"); "" when it isn't one.
func gopodReporterHost(who string) string {
	rv := gopodBrobotsSettings.ReporterVoices
	who = strings.TrimSpace(who)
	if gopodIsBodiedBrobot(who) {
		return "" // a Brobot's page voice is in the same map, but he isn't a reporter
	}
	if _, ok := rv.Hosts[who]; ok {
		return who
	}
	for host, label := range rv.Labels {
		if strings.EqualFold(label, who) {
			return host
		}
	}
	return ""
}

// gopodScriptQuestionReader: the reporter who reads this line - the comm check's asker - or "".
func gopodScriptQuestionReader(to, text string) string {
	return gopodCommCheckAsker(text)
}

// gopodScriptMovePhrases: the playing draft's move phrases (gopodJoinPieces).
func gopodScriptMovePhrases() []string {
	gopodScript.Lock()
	defer gopodScript.Unlock()
	return gopodScript.movesAt
}

// gopodBookends: the reporters' opening (or closing) - the opener song's own lines, else reporter_voices'.
func gopodBookends(opening bool) []gopodHostLine {
	rv := gopodBrobotsSettings.ReporterVoices
	own := rv.Closing
	if opening {
		own = rv.Opening
		if lines, ok := gopodOpenerLLMSongLines(); ok {
			return lines
		}
	}
	return own
}

// gopodGameQuestion: one game question - its card's "ask N" line (game_questions, filled from the
// cards at load: gopod_chapters_folder.go).
type gopodGameQuestion struct {
	Chapter string `json:"chapter"`
	Topic   string `json:"topic"`
	To      string `json:"to"`
	Ask     string `json:"ask"`
	Point   int    `json:"point,omitempty"`
}

// gopodCoverageMark: a scripted answer reveals its point ("topic#n") - once.
func gopodCoverageMark(id string) {
	f := strings.SplitN(id, "#", 2)
	if len(f) != 2 {
		return
	}
	n, err := strconv.Atoi(f[1])
	if err != nil || !gopodCorePoint(f[0], n) {
		return
	}
	gopodCoverage.Lock()
	defer gopodCoverage.Unlock()
	said := gopodCoverageSaid[f[0]]
	if said == nil {
		said = map[int]bool{}
	}
	if said[n] {
		return
	}
	said[n] = true
	gopodCoverageSaid[f[0]] = said
	gopodCoverage.revealed[f[0]]++
	logger.Println("BROBOT_VALUE_POINT topic=" + f[0] + " point=" + f[1] + " (a scripted answer)")
}

// ## EOF
