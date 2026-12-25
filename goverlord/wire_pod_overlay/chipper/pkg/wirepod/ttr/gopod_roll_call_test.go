// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_roll_call_test.go
package wirepod_ttr

import (
	"strings"
	"testing"
	"time"
)

// The roll call: the live robots panel gives each robot here its state - a Brobot's battery, a
// Cozmo's battery and its box's heat, what a Scout senses - from the checks' last readings.
func TestRollCallStates(t *testing.T) {
	bc := gopodBrobotsSettings.BrainChain
	if bc.RollState == "" || bc.RollBattery == "" || bc.RollBox == "" {
		t.Fatal("brain_chain roll lines didn't load from goverlord-brain.md")
	}
	esn := gopodBrobotESN("Brobot 1")
	gopodBatteryLast.Lock()
	savedText, had := gopodBatteryLast.text[esn]
	gopodBatteryLast.text[esn] = "3.95 V, NOMINAL, on the charger"
	gopodBatteryLast.Unlock()
	defer func() { // as it was: no reading left behind (the run's security sweep counts readings)
		gopodBatteryLast.Lock()
		if had {
			gopodBatteryLast.text[esn] = savedText
		} else {
			delete(gopodBatteryLast.text, esn)
		}
		gopodBatteryLast.Unlock()
	}()
	if got := gopodRollState("DOC", "Brobot 1", "Vector"); !strings.Contains(got, "3.95 V") {
		t.Errorf("Brobot state %q lacks its battery", got)
	}
	gopodCozmos.Lock()
	savedHow, hadHow := gopodCozmos.how["CACHE PYC"]
	gopodCozmos.how["CACHE PYC"] = gopodCozmoHow{up: true, volts: 4.39, onCharger: true}
	gopodCozmos.Unlock()
	gopodT95Last.Store("CACHE PYC", 51.6)
	defer func() {
		gopodCozmos.Lock()
		if hadHow {
			gopodCozmos.how["CACHE PYC"] = savedHow
		} else {
			delete(gopodCozmos.how, "CACHE PYC")
		}
		gopodCozmos.Unlock()
		gopodT95Last.Delete("CACHE PYC")
	}()
	got := gopodRollState("CACHE PYC", "Cozmo 1", "Cozmo")
	for _, want := range []string{"4.39 V", "on the charger", "52 C"} {
		if !strings.Contains(got, want) {
			t.Errorf("Cozmo state %q lacks %q", got, want)
		}
	}
	cm := 31
	gopodScoutSenses.Lock()
	savedSense := gopodScoutSenses.got
	gopodScoutSenses.got = map[string]gopodScoutSense{"INTEL 404 PNFH": {CM: &cm, At: time.Now()}}
	gopodScoutSenses.Unlock()
	defer func() { gopodScoutSenses.Lock(); gopodScoutSenses.got = savedSense; gopodScoutSenses.Unlock() }()
	if got := gopodRollState("INTEL 404 PNFH", "Scout 1", "Scout"); !strings.Contains(got, "31 cm") {
		t.Errorf("Scout state %q lacks what it senses", got)
	}
}
