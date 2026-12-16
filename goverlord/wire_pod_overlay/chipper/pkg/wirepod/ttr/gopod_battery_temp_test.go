package wirepod_ttr

import "testing"

// TestBatteryTempLine: a robot's thermal zones read as one log line, the hottest first.
func TestBatteryTempLine(t *testing.T) {
	max, line := gopodBatteryTempLine("mdm-usr 84000\ncamera-usr 82000\ncpu0-2-lowf 85000\n")
	if max != 85 || line != "max=85C mdm-usr=84 camera-usr=82 cpu0-2-lowf=85" {
		t.Errorf("got %d %q", max, line)
	}
	if _, line := gopodBatteryTempLine("no zones here"); line != "" {
		t.Errorf("no zones: got %q", line)
	}
	if gopodBrobotsSettings.BatteryWatch.TempEverySeconds <= 0 {
		t.Errorf("battery_watch.temp_every_seconds is not set (the security guards' job card)")
	}
}
