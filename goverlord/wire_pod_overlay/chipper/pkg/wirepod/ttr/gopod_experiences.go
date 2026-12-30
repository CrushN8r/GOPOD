// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_experiences.go
package wirepod_ttr

import (
	"math/rand"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/kercre123/wire-pod/chipper/pkg/logger"
)

// gopodExperienceList: Bingo, then the settings' experiences, in order.
func gopodExperienceList() []*gopodExperience {
	list := []*gopodExperience{&gopodBrobotsSettings.Bingo}
	for i := range gopodBrobotsSettings.Experiences {
		list = append(list, &gopodBrobotsSettings.Experiences[i])
	}
	return list
}

var gopodExperiencePlayedFlags sync.Map // name -> *atomic.Bool
var gopodExperiencePlayedAt sync.Map    // name -> time.Time, its last run's start

// gopodExperiencePlayed: the experience has been played since this Wire-Pod start (Bingo's is
// gopodBingoPlayed, gopod_brobot_personas.go).
func gopodExperiencePlayed(e *gopodExperience) *atomic.Bool {
	if e.Name == gopodBrobotsSettings.Bingo.Name && e.RunMarker == gopodBrobotsSettings.Bingo.RunMarker {
		return &gopodBingoPlayed
	}
	v, _ := gopodExperiencePlayedFlags.LoadOrStore(e.Name, new(atomic.Bool))
	return v.(*atomic.Bool)
}

// gopodExperienceInMemory: its run is in the shared chat memory (its snapshot note).
func gopodExperienceInMemory(e *gopodExperience) bool {
	if strings.TrimSpace(e.SnapshotNote) == "" {
		return false
	}
	for _, msg := range gopodSharedBrobotChat() {
		if strings.HasPrefix(msg.Content, e.SnapshotNote) {
			return true
		}
	}
	return false
}

// gopodExperienceRan: played since this start, or still in the chat memory.
func gopodExperienceRan(e *gopodExperience) bool {
	return gopodExperiencePlayed(e).Load() || gopodExperienceInMemory(e)
}

// gopodIsExperienceQuestion: the question is about it (question_word), not one of its
// not_a_test_phrases ("Chocolate Bingo" is the party game, not the test).
func gopodIsExperienceQuestion(e *gopodExperience, userMessage string) bool {
	word := strings.ToLower(strings.TrimSpace(e.QuestionWord))
	if word == "" {
		return false
	}
	lower := strings.ToLower(userMessage)
	for _, phrase := range e.NotATest {
		if gopodHasWholeWords(lower, strings.ToLower(phrase)) {
			return false
		}
	}
	return strings.Contains(lower, word)
}

// gopodIsBingoQuestion: the question is about the Bingo test.
func gopodIsBingoQuestion(userMessage string) bool {
	return gopodIsExperienceQuestion(&gopodBrobotsSettings.Bingo, userMessage)
}

// gopodExperienceMarkPlayed: the session's record of the songs played - a line said in a song's own
// run (run: its check-in name) holding its run_marker means it has been played; the same words said
// anywhere else (a Brobot's answer, a reminder) never count (gopod_chat_feed.go).
func gopodExperienceMarkPlayed(who, text, run string) {
	if who == "Operator" {
		return
	}
	for _, e := range gopodExperienceList() {
		if gopodExperienceMarkerLine(e, text, run) {
			gopodExperiencePlayed(e).Store(true)
			gopodExperiencePlayedAt.Store(e.Name, time.Now())
		}
	}
}

// gopodExperienceClosing: the end of an answer about an experience - played, his closing remark
// word for word (his take); not played, the move to start it (the redirect).
func gopodExperienceClosing(esn, question string) string {
	if e := gopodExperienceAsked(question); e != nil {
		if gopodExperienceRan(e) {
			return strings.TrimSpace(e.Closing[gopodBrobotName(esn)])
		}
		if _, first := gopodAllFirstAnswer.Load(esn); !first && e.RunName != "" {
			return gopodExperienceMove(e.RunName)
		}
		return ""
	}
	return gopodTopicClosing(question)
}

// gopodExperienceMove: one of experience_moves, {run} filled.
func gopodExperienceMove(run string) string {
	moves := gopodBrobotsSettings.ExperienceMoves
	if len(moves) == 0 {
		return ""
	}
	return strings.TrimSpace(strings.ReplaceAll(moves[rand.Intn(len(moves))], "{run}", run))
}

// gopodExperienceAsked: the experience a question asks about having had - its word and an
// experience ask (brain_chain.experience_asks: "how was", "did you"...); "do you do bingo?" is the
// gig, not the run.
func gopodExperienceAsked(question string) *gopodExperience {
	q := " " + strings.Join(gopodLookupTokens(question), " ") + " "
	asked := false
	for _, w := range strings.Split(gopodBrobotsSettings.BrainChain.ExperienceAsks, ",") {
		if w = strings.Join(gopodLookupTokens(w), " "); w != "" && strings.Contains(q, " "+w+" ") {
			asked = true
			break
		}
	}
	if !asked {
		return nil
	}
	for _, e := range gopodExperienceList() {
		if gopodIsExperienceQuestion(e, question) {
			return e
		}
	}
	return nil
}

// gopodExperienceFacts: for a question about an experience, its one brain line - played or not
// (brain_chain.experience_yes / experience_no, {run} filled).
func gopodExperienceFacts(esn, question string) []string {
	e := gopodExperienceAsked(question)
	if e == nil {
		return nil
	}
	bc := gopodBrobotsSettings.BrainChain
	line := bc.ExperienceNo
	if gopodExperienceRan(e) {
		line = bc.ExperienceYes
	}
	run := e.RunName
	if run == "" {
		run = e.Name
	}
	if line = strings.TrimSpace(strings.ReplaceAll(line, "{run}", run)); line == "" {
		return nil
	}
	out := []string{line}
	name := gopodBrobotName(esn)
	ran := gopodExperienceRan(e)
	if ran {
		if a := strings.TrimSpace(e.PostAttitude[name]); a != "" {
			out = append(out, a)
		}
		if t := strings.TrimSpace(e.Takes[name]); t != "" {
			out = append(out, t)
		}
		if n := gopodExperienceAfter(e); n != "" {
			out = append(out, n)
		}
	} else if a := strings.TrimSpace(e.PreAttitude[name]); a != "" {
		out = append(out, a)
	}
	if lines := gopodExperienceRunLines(e); len(lines) > 0 && strings.TrimSpace(bc.ExperienceLines) != "" {
		out = append(out, strings.ReplaceAll(bc.ExperienceLines, "{run}", run)+"\n"+strings.Join(lines, "\n"))
	}
	return out
}

// gopodExperienceAfter: the experience's note for a run that played before it this session (its
// card's after: <run name>), the latest such run's.
func gopodExperienceAfter(e *gopodExperience) string {
	at, ok := gopodExperiencePlayedAt.Load(e.Name)
	if !ok {
		return ""
	}
	note, best := "", time.Time{}
	for other, n := range e.After {
		if v, ok := gopodExperiencePlayedAt.Load(other); ok {
			if t := v.(time.Time); t.Before(at.(time.Time)) && t.After(best) {
				note, best = strings.TrimSpace(n), t
			}
		}
	}
	return note
}

// gopodExperienceWhen: a scripted line's when for an experience asked about - "<name>_played" once
// its run has played, "<name>_not_played" before (the run card's lines, said by the code).
func gopodExperienceWhen(when, question string) bool {
	e := gopodExperienceAsked(question)
	if e == nil || e.Name == "" {
		return false
	}
	if gopodExperienceRan(e) {
		return when == e.Name+"_played"
	}
	return when == e.Name+"_not_played"
}

// gopodExperienceRunLines: the experience's last run in the chat history, its own lines word for
// word ("Bingo Ball: B-1", "Brobot 2: B-1? That's true! I be, the one!") - from its run_marker line
// until a run_gap_seconds pause, the same run the chat memory folds into its snapshot note. Lines
// the page only shows are left out, the balls kept; at most brain_chain.experience_max_lines.
func gopodExperienceRunLines(e *gopodExperience) []string {
	if strings.TrimSpace(e.RunMarker) == "" {
		return nil
	}
	s := gopodBrobotsSettings
	var run, cur []string
	var prev time.Time
	in := false
	for _, ev := range gopodChatFeedSince(time.Time{}) {
		at := time.UnixMilli(ev.TimeMS)
		if in && at.Sub(prev) >= gopodSecondsToDuration(e.RunGapSeconds) {
			in, run = false, cur
		}
		prev = at
		if !in && gopodExperienceMarkerLine(e, ev.Text, ev.Run) {
			in, cur = true, nil
		}
		if !in || ev.Who == "Operator" || (gopodPageOnlyRole(ev.Who) && ev.Who != s.BingoBall.Role) {
			continue
		}
		text := ev.Text
		if strings.HasPrefix(text, "generating:") {
			if i := strings.Index(text, "|"); i >= 0 {
				text = text[i+1:]
			}
		}
		if text = strings.Join(strings.Fields(strings.ReplaceAll(text, s.ScriptedSplit.SegmentMarker, " ")), " "); text == "" || strings.HasPrefix(text, "/") {
			continue
		}
		if runes := []rune(text); len(runes) > gopodBrobotsSettings.SharedChat.MaxPerformedLineChars {
			text = string(runes[:gopodBrobotsSettings.SharedChat.MaxPerformedLineChars])
		}
		cur = append(cur, ev.Who+": "+text)
	}
	if in {
		run = cur
	}
	if max, _ := strconv.Atoi(strings.Trim(s.BrainChain.ExperienceMax, "` ")); max > 0 && len(run) > max {
		run = run[len(run)-max:]
	}
	return run
}

// gopodExperiencePacks: the topic packs a question gets.
func gopodExperiencePacks(question string, packets []loadedScenarioPacket) []loadedScenarioPacket {
	if e := gopodExperienceAsked(question); e != nil {
		var out []loadedScenarioPacket
		if gopodExperienceRan(e) {
			for _, p := range packets {
				if p.Name == e.RunPack {
					out = append(out, p)
				}
			}
		}
		return out
	}
	var out []loadedScenarioPacket
	for _, p := range packets {
		if !gopodIsRunPack(p.Name) {
			out = append(out, p)
		}
	}
	return out
}

// gopodIsRunPack: a run's own pack (an experience's run_pack).
func gopodIsRunPack(pack string) bool {
	for _, e := range gopodExperienceList() {
		if e.RunPack != "" && pack == e.RunPack {
			return true
		}
	}
	return false
}

// gopodExperienceMarkerLine: the line starts the experience's run - its run_marker, said in its own
// song run.
func gopodExperienceMarkerLine(e *gopodExperience, text, run string) bool {
	return e.RunMarker != "" && strings.Contains(text, e.RunMarker) && gopodExperienceBySession(run) == e
}

// gopodExperienceBySession: the experience of the run checked in under this name (its run card's
// session), nil for none.
func gopodExperienceBySession(run string) *gopodExperience {
	for _, r := range gopodBrobotsSettings.Game.Runs {
		if r.Session == "" || r.Session != run {
			continue
		}
		for _, e := range gopodExperienceList() {
			if e.Name == r.Name {
				return e
			}
		}
	}
	return nil
}

const gopodOpenerKeyPrefix = "opener:"

// gopodOpenerAhead: a run has just played - each experience that opens after it (its card's opener:
// <this run>: <Brobot>) has its opener asked for now: that Brobot's own take on its after note, in
// his attitude from the run just played (session.riff's prompt).
func gopodOpenerAhead(played *gopodExperience) {
	prompt := strings.TrimSpace(gopodBrobotsSettings.Session.Riff.Prompt)
	if played == nil || prompt == "" {
		return
	}
	for _, e := range gopodExperienceList() {
		who, note := strings.TrimSpace(e.Opener[played.Name]), strings.TrimSpace(e.After[played.Name])
		if e == played || who == "" || note == "" {
			continue
		}
		persona := strings.TrimSpace(who + ". " + strings.TrimSpace(played.PostAttitude[who]))
		gopodAskAhead(gopodOpenerKeyPrefix+e.Name, strings.NewReplacer("{persona}", persona, "{line}", note).Replace(prompt), 80)
	}
}

// gopodOpenerSay: the run starting opens with its Brobot's take when the run it answers (its after
// runs) is the one that played last - after this run's own last play, this session. Nothing is said
// without the take (the language model off or not back in session.riff.wait_seconds).
func gopodOpenerSay(e *gopodExperience) {
	if e == nil {
		return
	}
	var mine time.Time
	if v, ok := gopodExperiencePlayedAt.Load(e.Name); ok {
		mine = v.(time.Time)
	}
	last, best := "", time.Time{}
	for other := range e.Opener {
		if v, ok := gopodExperiencePlayedAt.Load(other); ok {
			if t := v.(time.Time); t.After(mine) && t.After(best) {
				last, best = other, t
			}
		}
	}
	if last == "" {
		return
	}
	for _, p := range gopodExperienceList() {
		if p.Name == last {
			gopodOpenerAhead(p) // asked for at its end already; asked now if not
		}
	}
	wait := time.Duration(gopodBrobotsSettings.Session.Riff.WaitSeconds * float64(time.Second))
	line := strings.Trim(strings.Join(strings.Fields(gopodAskAheadGet(gopodOpenerKeyPrefix+e.Name, wait)), " "), "\"'“”‘’ ")
	if line == "" {
		return
	}
	logger.Println("GOPOD_OPENER " + e.Name + " after " + last + ": " + e.Opener[last])
	gopodOpenerSayLine(strings.TrimSpace(e.Opener[last]), line)
}

// gopodOpenerSayLine: who says the opener (a variable, so a test can stand in for the robots).
var gopodOpenerSayLine = gopodAnySay

// ## EOF
