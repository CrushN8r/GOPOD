// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_speaking_now.go
package wirepod_ttr

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/kercre123/wire-pod/chipper/pkg/logger"
)

// The chat bubble page highlights the sentence a robot is saying.
var gopodSpeakingNowPath = gopodPathWithEnvOverride(
	"GOPOD_SPEAKING_NOW_PATH", "webroot/gopod_speaking_now.json",
)

var gopodSpeakingNowMu sync.Mutex
var gopodSpeakingNowSeq int64
var gopodSpeakingNowLast = map[string]string{}
var gopodSpeakingNowLastPiece = map[string]int{}

// gopodLastBrobotFeed: each Brobot's newest bubble's chat event id.
var gopodLastBrobotFeed sync.Map

type gopodSpeakingNow struct {
	ESN         string `json:"esn"`
	Text        string `json:"text"`
	Active      bool   `json:"active"`
	Interrupted bool   `json:"interrupted"`
	Piece       int    `json:"piece"`
	Seq         int64  `json:"seq"`
	Feed        int    `json:"feed,omitempty"`
	TimeMs      int64  `json:"time_ms"`
}

// gopodSpeakingRobots: what each robot says now - both can talk at once, and the page lights each
// robot's own bubble.
var gopodSpeakingRobots = map[string]gopodSpeakingNow{}

type gopodSpeakingFile struct {
	gopodSpeakingNow
	Robots map[string]gopodSpeakingNow `json:"robots"`
}

func gopodWriteSpeakingNow(esn, text string, active, interrupted bool) {
	gopodWriteSpeakingPiece(esn, text, -1, active, interrupted)
}

// gopodWriteSpeakingPiece is gopodWriteSpeakingNow with the bubble piece's number.
func gopodWriteSpeakingPiece(esn, text string, piece int, active, interrupted bool) {
	if active {
		logger.LogDebugUI(fmt.Sprintf("GOPOD_HIGHLIGHT %s piece=%d: %s", gopodBrobotName(esn), piece, text))
	}
	gopodSpeakingNowMu.Lock()
	defer gopodSpeakingNowMu.Unlock()
	gopodSpeakingNowSeq++
	if active {
		gopodSpeakingNowLast[esn] = text
		gopodSpeakingNowLastPiece[esn] = piece
	}
	feed := 0
	if v, ok := gopodLastBrobotFeed.Load(gopodBrobotName(esn)); ok {
		feed, _ = v.(int)
	}
	now := gopodSpeakingNow{ESN: GopodESNLabel(esn), Text: text, Active: active, Interrupted: interrupted, Piece: piece, Seq: gopodSpeakingNowSeq, TimeMs: time.Now().UnixMilli(), Feed: feed}
	gopodSpeakingRobots[now.ESN] = now
	data, _ := json.Marshal(gopodSpeakingFile{now, gopodSpeakingRobots})
	tmp := gopodSpeakingNowPath + ".tmp"
	if err := gopodWriteFile(tmp, data, 0644); err != nil {
		logger.Println("GOPOD speaking-now write failed: " + err.Error())
		return
	}
	if err := os.Rename(tmp, gopodSpeakingNowPath); err != nil {
		logger.Println("GOPOD speaking-now write failed: " + err.Error())
	}
}

// gopodMarkSpeakingInterrupted: a touch (or wake word) interrupt was accepted - the sentence this
// robot is saying is written again with interrupted=true, so the page shows it solid right away.
func gopodMarkSpeakingInterrupted(esn string) {
	gopodSpeakingNowMu.Lock()
	text, piece := gopodSpeakingNowLast[esn], gopodSpeakingNowLastPiece[esn]
	gopodSpeakingNowMu.Unlock()
	gopodWriteSpeakingPiece(esn, text, piece, false, true)
}

// GopodSpeakSentences: a song line (sdkapp say_text with sentence_highlight=1) said one sentence at
// a time, the same split and the same file as a chat reply, so the chat page lights each sentence
// of a Bingo bubble while it is said.
func GopodSpeakSentences(esn, text string, offset int, say func(sentence string)) {
	if pieces := gopodPausePieces(text); offset < 0 && len(pieces) > 0 {
		gopodSpeakPaused(esn, text, pieces, say)
		return
	}
	marked := strings.Contains(text, gopodBrobotsSettings.ScriptedSplit.SegmentMarker)
	pieces := gopodSpeakPieces(text)
	if offset >= 0 && !marked {
		pieces = []string{strings.TrimSpace(text)} // one piece of the bubble ("... Lol!")
	}
	for i, sentence := range pieces {
		piece := -1
		if marked {
			piece = i // the page shows the song's own marked pieces, in this order
		}
		if offset >= 0 {
			piece = offset + i
		}
		gopodWriteSpeakingPiece(esn, sentence, piece, true, false)
		say(sentence)
	}
	gopodWriteSpeakingNow(esn, "", false, false)
}

// gopodPausePiece: words between a line's pause marks, lit after seconds into the line.
type gopodPausePiece struct {
	text string
	at   float64
}

// gopodPausePieces: a line timed with its own pause marks (scripted_split.pause_mark, the " " in
// what?," ",what?) cut at them; nil for a line with none. It is still said in one go.
func gopodPausePieces(text string) []gopodPausePiece {
	s := gopodBrobotsSettings.ScriptedSplit
	if s.PauseMark == "" || !strings.Contains(text, s.PauseMark) {
		return nil
	}
	var out []gopodPausePiece
	at := 0.0
	for i, part := range strings.Split(text, s.PauseMark) {
		if i > 0 {
			at += s.PauseSeconds
		}
		part = strings.TrimSpace(strings.TrimLeft(part, ", "))
		n := len(gopodHighlightWords(part))
		if n == 0 {
			continue
		}
		if strings.TrimRight(part, ",") != part && strings.ContainsAny(strings.TrimRight(part, ","), ".!?") {
			part = strings.TrimRight(part, ",")
		}
		out = append(out, gopodPausePiece{part, at})
		at += math.Max(s.PauseSeconds, float64(n)*s.WordSeconds)
	}
	return out
}

// GopodPauseDisplay: the bubble for a line with pause marks - its words, in the pieces that light,
// no marks. Any other line is unchanged.
func GopodPauseDisplay(text string) string {
	pieces := gopodPausePieces(text)
	if len(pieces) == 0 {
		return text
	}
	words := make([]string, len(pieces))
	for i, p := range pieces {
		words[i] = p.text
	}
	return strings.Join(words, gopodBrobotsSettings.ScriptedSplit.SegmentMarker)
}

// gopodSpeakPaused says the line in one go and lights each piece at its time in it.
func gopodSpeakPaused(esn, text string, pieces []gopodPausePiece, say func(sentence string)) {
	done, lit := make(chan struct{}), make(chan struct{})
	start := time.Now()
	go func() {
		defer close(lit)
		for i, p := range pieces {
			select {
			case <-done:
				return
			case <-time.After(time.Until(start.Add(time.Duration(p.at * float64(time.Second))))):
				gopodWriteSpeakingPiece(esn, p.text, i, true, false)
			}
		}
	}()
	say(text)
	close(done)
	<-lit
	gopodWriteSpeakingNow(esn, "", false, false)
}

// gopodSpeakPieces: a scripted song line arrives already split by the song engine, its pieces
// joined with scripted_split.segment_marker (gopod_brobots_settings.json) - the robot says exactly
// those pieces, the same ones the chat bubble lights.
func gopodSpeakPieces(text string) []string {
	marker := gopodBrobotsSettings.ScriptedSplit.SegmentMarker
	if marker == "" || !strings.Contains(text, marker) {
		return gopodSentences(text)
	}
	var pieces []string
	for _, piece := range strings.Split(text, marker) {
		if piece = strings.TrimSpace(piece); piece != "" {
			pieces = append(pieces, piece)
		}
	}
	return pieces
}

// ## EOF
