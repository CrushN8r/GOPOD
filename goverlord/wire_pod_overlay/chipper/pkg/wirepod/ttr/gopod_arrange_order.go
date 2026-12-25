package wirepod_ttr

import (
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/kercre123/wire-pod/chipper/pkg/logger"
)

// The brain bubble Gomad, Arrange: its six Gominions sweep (who, where, what, the fact, the memory,
// the chat); Arrange picks the order that fits this point in the chat - the fact first, then the
// earlier lines this ask calls up (the most words in common first), then the song now and the
// senses when the ask touches them - and says what was just said on it, to add to, not
// repeat - of the lines recalled, only what's relevant to this point (brain_chain.arrange_line).

// gopodBrainArrange: Arrange's line, filled once the song-now and senses lines are known; "" when
// there's no order to give (one thought, nothing just said).
func gopodBrainArrange(self, question string, facts map[string]string, recalled []gopodBrainRecord) func(now, sense string) string {
	return func(now, sense string) string {
		bc := gopodBrobotsSettings.BrainChain
		if strings.TrimSpace(bc.ArrangeLine) == "" {
			return ""
		}
		var order []string
		if strings.TrimSpace(facts["{fact}"]) != "" {
			order = append(order, bc.ArrangeFact)
		}
		if strings.TrimSpace(facts["{memory}"]) != "" {
			order = append(order, bc.ArrangeMemory)
		}
		chat := append([]gopodBrainRecord(nil), recalled...)
		sort.SliceStable(chat, func(i, j int) bool {
			a, b := gopodRecallCount(question, chat[i].Question), gopodRecallCount(question, chat[j].Question)
			if a != b {
				return a > b
			}
			return chat[i].Seq > chat[j].Seq
		})
		for i, r := range chat {
			if bc.ArrangeChatMax > 0 && i >= bc.ArrangeChatMax {
				break
			}
			order = append(order, strings.ReplaceAll(bc.ArrangeChat, "{seq}", strconv.Itoa(r.Seq)))
		}
		if now != "" && gopodRecallCount(question, now) > 0 {
			order = append(order, bc.ArrangeSong)
		}
		if sense != "" && gopodRecallCount(question, sense) > 0 {
			order = append(order, bc.ArrangeSenses)
		}
		said := ""
		for i := len(recalled) - 1; i >= 0; i-- {
			if r := recalled[i]; r.Full != "" && r.Kind != gopodBrainPerformedKind && r.To != self {
				said = strings.NewReplacer("{to}", r.To, "{answer}", gopodBrainNoteTo(r.Full, bc.AnswerChars)).Replace(bc.ArrangeSaid)
				break
			}
		}
		var parts []string
		for _, o := range order {
			if o = strings.TrimSpace(o); o != "" {
				parts = append(parts, o)
			}
		}
		if len(parts) < 2 && said == "" {
			return ""
		}
		line := strings.ReplaceAll(bc.ArrangeLine, "{order}", strings.Join(parts, bc.ArrangeThen))
		if len(parts) < 2 {
			line = ""
		}
		return strings.TrimSpace(line + said)
	}
}

// Who speaks: a line to one Brobot - his brother, who heard it too, waits for the answer, then
// chimes in once when it's his to add to: the answer names him, or the ask calls up something he
// said earlier (addressing.chime_in, at most once every chime_gap_seconds, never over a song).
var gopodChime = struct {
	sync.Mutex
	last time.Time
}{}

// gopodChimeWatch: run when esn stays quiet on a line to his brother.
func gopodChimeWatch(esn, text string) {
	ad := gopodBrobotsSettings.Addressing
	if !ad.ChimeIn || esn == "" {
		return
	}
	brother := gopodBrotherOf(esn)
	if brother == "" || gopodIsWeatherAsk(brother, text) || gopodSongNowLine() != "" {
		return
	}
	started := time.Now()
	for !gopodReplyGoing(brother) {
		if time.Since(started) > gopodSecondsToDuration(ad.ChimeWaitSeconds) {
			return
		}
		time.Sleep(250 * time.Millisecond)
	}
	for gopodReplyGoing(brother) {
		if time.Since(started) > gopodSecondsToDuration(ad.AllNextWaitSeconds) {
			return
		}
		time.Sleep(250 * time.Millisecond)
	}
	time.Sleep(time.Second) // his answer into the brain
	self := gopodAnswerer(gopodBrobotName(esn))
	recs := gopodBrainWithin(gopodBrainSnapshot(), gopodBrobotsSettings.BrainChain.RecentMinutes)
	if !gopodChimePick(self, text, recs) {
		return
	}
	gopodChime.Lock()
	if !gopodChime.last.IsZero() && time.Since(gopodChime.last) < gopodSecondsToDuration(ad.ChimeGapSeconds) {
		gopodChime.Unlock()
		return
	}
	gopodChime.last = time.Now()
	gopodChime.Unlock()
	logger.Println("GOPOD_CHIME " + gopodBrobotName(esn) + " adds to his brother's answer: " + text)
	gopodAnswerNext.Store(esn, true)
	gopodFollowingUp.Store(esn, true)
	if _, err := gopodAskAs(esn, gopodBrobotName(esn), text); err != nil {
		logger.Println("LLM error (chime): " + err.Error())
	}
	gopodFollowingUp.Delete(esn)
	gopodAnswerNext.Delete(esn)
}

// gopodChimePick: self has something to add - the newest answer (not his) names him, or the ask
// calls up a line he answered earlier.
func gopodChimePick(self, question string, recs []gopodBrainRecord) bool {
	newest := -1
	for i := len(recs) - 1; i >= 0; i-- {
		if recs[i].Full != "" && recs[i].Kind != gopodBrainPerformedKind {
			newest = i
			break
		}
	}
	if newest < 0 || recs[newest].To == self {
		return false
	}
	said := strings.ToLower(recs[newest].Full)
	for _, name := range []string{self, gopodCallName(self)} {
		if name = strings.ToLower(strings.TrimSpace(name)); name != "" && gopodHasWholeWords(said, name) {
			return true
		}
	}
	for i, r := range recs {
		if i != newest && r.To == self && gopodRecalled(question, r.Question) {
			return true
		}
	}
	return false
}
