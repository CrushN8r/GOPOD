// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_scout_senses_test.go
package wirepod_ttr

import (
	"strings"
	"testing"
	"time"
)

// A fresh Scout reading reaches the brain (brain_chain.senses_line, from the brain card); a stale
// one, or none, says nothing.
func TestSensesLine(t *testing.T) {
	bc := gopodBrobotsSettings.BrainChain
	if bc.SensesLine == "" || bc.SensesAhead == "" || bc.SensesSees == "" {
		t.Fatal("brain_chain senses lines didn't load from goverlord-brain.md")
	}
	if gopodBrobotsSettings.Scouts.SenseTool == "" || gopodBrobotsSettings.Scouts.SenseFreshSeconds <= 0 {
		t.Fatal("scouts.sense_tool / sense_fresh_seconds not set")
	}
	gopodScoutSenses.Lock()
	saved := gopodScoutSenses.got
	cm := 31
	gopodScoutSenses.got = map[string]gopodScoutSense{
		"INTEL 404 PNFH": {CM: &cm, Sees: "person", At: time.Now()},
		"INTEL 404 PNFT": {Sees: "dog", At: time.Now().Add(-time.Hour)},
	}
	gopodScoutSenses.Unlock()
	defer func() { gopodScoutSenses.Lock(); gopodScoutSenses.got = saved; gopodScoutSenses.Unlock() }()
	got := gopodSensesLine()
	for _, want := range []string{"31 cm", "person"} {
		if !strings.Contains(got, want) {
			t.Errorf("senses line %q lacks %q", got, want)
		}
	}
	if strings.Contains(got, "dog") {
		t.Errorf("senses line %q says a stale reading", got)
	}
	gopodScoutSenses.Lock()
	gopodScoutSenses.got = map[string]gopodScoutSense{}
	gopodScoutSenses.Unlock()
	if got := gopodSensesLine(); got != "" {
		t.Errorf("no readings, got %q", got)
	}
}
