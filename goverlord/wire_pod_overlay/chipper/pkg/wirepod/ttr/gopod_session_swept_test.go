// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_session_swept_test.go
package wirepod_ttr

import (
	"os"
	"strings"
	"testing"
)

// TestSweptDrillsDeeper: the same ask in a later turn gives the card's next points, none already
// given; the same turn gives the same take (the bubble and the prompt agree); with nothing new
// left, the take is what was already given.
func TestSweptDrillsDeeper(t *testing.T) {
	if os.Getenv("GOPOD_OVERLAY_CHIPPER") == "" {
		t.Skip("GOPOD_OVERLAY_CHIPPER not set")
	}
	saved := gopodTurnNow.Load()
	defer func() { gopodTurnNow.Store(saved); gopodSweptReset() }()
	gopodSweptReset()
	q := "what is foodmath?"
	take := func() (string, map[string][]string) {
		fact, _, swept := gopodLookupFactSwept("Brobot 1", q, gopodSweptRecall())
		for card, points := range swept {
			gopodSweptAdd(card, points)
		}
		return fact, swept
	}
	gopodTurnNow.Store(901)
	first, swept1 := take()
	again, _ := take()
	if first == "" || len(swept1) == 0 {
		t.Fatalf("turn 1: nothing looked up: %q", first)
	}
	if again != first {
		t.Errorf("the same turn gave a different take:\n%s\n%s", first, again)
	}
	gopodTurnNow.Store(902)
	second, swept2 := take()
	for card, points := range swept2 {
		for _, p := range points {
			for _, was := range swept1[card] {
				if strings.EqualFold(p, was) {
					t.Errorf("turn 2 repeated %s's point %q", card, p)
				}
			}
		}
	}
	if second == "" {
		t.Error("turn 2: no take at all")
	}
	// drilled until every point was given: the take is then what was already given
	all := map[string][]string{}
	for i := 0; i < 500; i++ {
		f, _, swept := gopodLookupFactSwept("Brobot 1", q, all)
		if len(swept) == 0 {
			if !strings.Contains(f, "foodmath") {
				t.Errorf("nothing new left, and the take isn't what was given: %q", f)
			}
			return
		}
		for card, points := range swept {
			all[card] = append(all[card], points...)
		}
	}
	t.Error("the cards never ran out of new points")
}

// ## EOF
