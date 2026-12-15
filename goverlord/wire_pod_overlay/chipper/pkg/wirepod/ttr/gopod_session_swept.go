// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_session_swept.go
package wirepod_ttr

import (
	"sync"
	"time"
)

// The session's swept cards: each card the look-up gave a persona, and the flat points it gave
// from it - the shared experience in the session aura, for any persona to recall. A new ask on a
// card already swept drills past the points already given; nothing new left, it answers from them.

type gopodSweptCard struct {
	At     time.Time
	Turn   int64
	Card   string
	Points []string
}

var gopodSwept = struct {
	sync.Mutex
	recs []gopodSweptCard
}{}

// gopodSweptAdd: a card swept this turn and the points it gave. A line with no turn (the opener,
// a test) isn't kept - only the chat's own turns are the session's experience.
func gopodSweptAdd(card string, points []string) {
	turn := gopodTurnNow.Load()
	if turn == 0 || card == "" || len(points) == 0 {
		return
	}
	gopodSwept.Lock()
	gopodSwept.recs = append(gopodSwept.recs, gopodSweptCard{At: time.Now(), Turn: turn, Card: card, Points: append([]string(nil), points...)})
	gopodSwept.Unlock()
}

// gopodSweptRecall: card -> the points already given from it, in earlier turns within
// brain_chain.recent_minutes, each once, in the order given.
func gopodSweptRecall() map[string][]string {
	since := time.Now().Add(-time.Duration(gopodBrobotsSettings.BrainChain.RecentMinutes * float64(time.Minute)))
	turn := gopodTurnNow.Load()
	out := map[string][]string{}
	seen := map[string]bool{}
	gopodSwept.Lock()
	defer gopodSwept.Unlock()
	for _, r := range gopodSwept.recs {
		if r.At.Before(since) || r.Turn == turn {
			continue
		}
		for _, p := range r.Points {
			if k := r.Card + "\n" + p; !seen[k] {
				seen[k] = true
				out[r.Card] = append(out[r.Card], p)
			}
		}
	}
	return out
}

// gopodSweptReset: a new session's experience (gopodBrainReset).
func gopodSweptReset() {
	gopodSwept.Lock()
	gopodSwept.recs = nil
	gopodSwept.Unlock()
}

// ## EOF
