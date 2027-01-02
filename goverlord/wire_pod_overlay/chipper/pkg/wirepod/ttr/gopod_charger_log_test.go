package wirepod_ttr

import (
	"strings"
	"testing"
	"time"
)

// TestChargerLog: a line where he starts, one at each change with how long and the volts then and
// now, and one at each charger_log_minutes mark - none in between.
func TestChargerLog(t *testing.T) {
	keep := gopodBrobotsSettings.BatteryWatch.ChargerLogMinutes
	gopodBrobotsSettings.BatteryWatch.ChargerLogMinutes = []float64{1, 5}
	defer func() { gopodBrobotsSettings.BatteryWatch.ChargerLogMinutes = keep }()
	esn := "test-charger"
	defer func() { gopodChargerStates.Lock(); delete(gopodChargerStates.by, esn); gopodChargerStates.Unlock() }()
	at := time.Date(2027, 1, 2, 10, 0, 0, 0, time.Local)
	want := func(line, has string) {
		t.Helper()
		if !strings.Contains(line, has) {
			t.Fatalf("want %q in %q", has, line)
		}
	}
	want(gopodChargerLog(esn, "Brobot 1", 3.61, true, false, at), "on the charger: 3.61 V")
	if line := gopodChargerLog(esn, "Brobot 1", 3.61, true, false, at.Add(30*time.Second)); line != "" {
		t.Fatalf("nothing between marks: %q", line)
	}
	at = at.Add(2 * time.Hour)
	want(gopodChargerLog(esn, "Brobot 1", 3.62, false, false, at), "off the charger after 2 h 0 min on it: 3.61 V then, 3.62 V now (+0.01)")
	want(gopodChargerLog(esn, "Brobot 1", 3.85, false, false, at.Add(70*time.Second)), "off the charger 1 min: 3.85 V (+0.23 since the change)")
	if line := gopodChargerLog(esn, "Brobot 1", 3.90, false, false, at.Add(3*time.Minute)); line != "" {
		t.Fatalf("the 1 min mark is logged once: %q", line)
	}
	want(gopodChargerLog(esn, "Brobot 1", 3.98, false, false, at.Add(5*time.Minute)), "off the charger 5 min: 3.98 V")
}
