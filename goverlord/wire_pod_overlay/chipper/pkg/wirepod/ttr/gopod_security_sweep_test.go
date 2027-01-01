package wirepod_ttr

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// A Brobot just reconnecting is waited for, not called missing; a guard's "he's back" buzz from
// before a sweep isn't said after it; each sweep line is one of the card's own.
func TestSecuritySweepWaitsForAComeback(t *testing.T) {
	bw := &gopodBrobotsSettings.BatteryWatch
	if wait, n := bw.SweepWaitSeconds, len(bw.SweepClear); wait <= 0 || n < 2 {
		t.Fatalf("security-guards.md: sweep_wait_seconds %v, sweep_clear has %d lines", wait, n)
	}
	low := bw.LowVolts
	t.Cleanup(func() {
		gopodBatteryLast.Lock()
		gopodBatteryLast.text, gopodBatteryLast.at = map[string]string{}, map[string]time.Time{}
		gopodBatteryLast.Unlock()
		gopodSweepRecheck = gopodBatteryCheck
	})
	set := func(esn, text string, volts float64) {
		gopodBatteryRemember(esn, text)
		gopodBatteryLow.Lock()
		gopodBatteryLow.prev[esn] = volts
		gopodBatteryLow.Unlock()
	}
	set(gopodBrobot1ESN, "unknown: off", 0)
	set(gopodBrobot2ESN, "4.0 V", low+0.3)
	reads := 0
	gopodSweepRecheck = func(esn string) { // he's back on the second read
		if reads++; reads == 2 {
			set(esn, "4.0 V", low+0.3)
		}
	}
	buzzFrom := time.Now().UnixMilli()
	if !gopodSecuritySweep() {
		t.Error("Brobot 1 came back during the wait, the run was held")
	}
	if reads < 2 {
		t.Errorf("Brobot 1 was read %d times during the wait", reads)
	}
	if gopodSweepDone.Load() < buzzFrom {
		t.Error("the sweep's end isn't kept, so a buzz from before it would be said after it")
	}
	line, _ := gopodSweepLine(gopodBrobot2ESN)
	line = strings.ReplaceAll(line, gopodSameLineMark, " ")
	name := gopodBrobotName(gopodBrobot2ESN)
	found := false
	for _, l := range bw.SweepClear {
		want := gopodPronounsFor(strings.NewReplacer("{brobot}", name, "{volts}", fmt.Sprintf("%.2f", low+0.3)).Replace(gopodTemplatePieces(l)), name)
		found = found || line == strings.ReplaceAll(want, gopodSameLineMark, " ")
	}
	if !found {
		t.Errorf("sweep line %q is none of the card's sweep_clear lines", line)
	}
}
