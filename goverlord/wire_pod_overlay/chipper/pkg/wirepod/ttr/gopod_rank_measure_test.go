// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_rank_measure_test.go
package wirepod_ttr

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestCardRankingSoftLock: the game's questions that miss their own card first are no more than the
// lock says (locks/card_ranking_soft_lock.json) - the score to beat. Fewer: GOPOD_RELOCK=1 sets the new bar.
func TestCardRankingSoftLock(t *testing.T) {
	path := filepath.Join(gopodChipperRoot(), "gopod_probes", "locks", "card_ranking_soft_lock.json")
	found, total, misses, _ := gopodRankCount()
	if os.Getenv("GOPOD_RELOCK") == "1" {
		data, _ := json.MarshalIndent(map[string]int{"found": found, "of": total, "misses": len(misses)}, "", "  ")
		if err := os.WriteFile(path, append(data, '\n'), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	var lock struct{ Found, Of, Misses int }
	data, err := os.ReadFile(path)
	if err != nil || json.Unmarshal(data, &lock) != nil {
		t.Fatalf("no ranking lock (%v) - GOPOD_RELOCK=1 makes it", err)
	}
	if len(misses) > lock.Misses {
		t.Errorf("SOFT-LOCKED: %d of %d game questions find their card first, %d miss - the lock is %d misses (%d of %d). GOPOD_RANK_MEASURE=1 TestRankMeasure lists them", found, total, len(misses), lock.Misses, lock.Found, lock.Of)
	} else if len(misses) < lock.Misses {
		t.Logf("better than the lock: %d miss, the lock says %d - GOPOD_RELOCK=1 raises the bar", len(misses), lock.Misses)
	}
}

// TestRankMeasure: a measurement, not a gate - it runs only with GOPOD_RANK_MEASURE=1: the score, the
// misses (GOPOD_RANK_MEASURE_OUT, a file to write them to) and the ties for first.
func TestRankMeasure(t *testing.T) {
	if os.Getenv("GOPOD_RANK_MEASURE") != "1" {
		t.Skip("a measurement - GOPOD_RANK_MEASURE=1 runs it")
	}
	found, total, misses, ties := gopodRankCount()
	t.Logf("RANK_MEASURE %d of %d find their card first (%d tie first)", found, total, len(ties))
	for _, tie := range ties {
		t.Logf("RANK_TIE %s", tie)
	}
	if out := os.Getenv("GOPOD_RANK_MEASURE_OUT"); out != "" {
		os.WriteFile(out, []byte(strings.Join(misses, "\n")+"\n"), 0o644)
	}
}
