package wirepod_ttr

import (
	"strings"
	"testing"
)

// TestScoutAlerts: a Scout found once, then missing two checks in a row, gets its guard's
// not-detected alert, once; back, his detected line. A Scout never found is never worried about.
func TestScoutAlerts(t *testing.T) {
	bw := gopodBrobotsSettings.BatteryWatch
	for _, robot := range []string{"Scout 1", "Scout 2"} {
		if bw.Guards[robot] == "" || gopodRobotWearer(robot) == "" {
			t.Fatalf("%s: no guard (battery_watch.guards) or nobody wears it", robot)
		}
	}
	gopodScouts.Lock()
	keptUp, keptMiss, keptGone, keptSeen := gopodScouts.up, gopodScouts.misses, gopodScouts.gone, gopodScoutSeen
	gopodScouts.up, gopodScouts.misses, gopodScouts.gone, gopodScoutSeen = map[string]string{}, map[string]int{}, map[string]bool{}, map[string]bool{}
	gopodScouts.Unlock()
	defer func() {
		gopodScouts.Lock()
		gopodScouts.up, gopodScouts.misses, gopodScouts.gone, gopodScoutSeen = keptUp, keptMiss, keptGone, keptSeen
		gopodScouts.Unlock()
	}()
	was := gopodRobotsOffOn.Load()
	gopodRobotsOffOn.Store(true) // the alerts are decided, not spoken
	defer gopodRobotsOffOn.Store(was)
	guard := gopodRobotWearer("Scout 1")
	check := func(up bool, wantGone bool) {
		t.Helper()
		gopodScouts.Lock()
		gopodScouts.up = map[string]string{}
		if up {
			gopodScouts.up[guard] = "scout"
		}
		gopodScouts.Unlock()
		gopodScoutAlerts()
		gopodScouts.Lock()
		got := gopodScouts.gone[guard]
		gopodScouts.Unlock()
		if got != wantGone {
			t.Errorf("Scout 1 up=%v: gone alert %v, want %v", up, got, wantGone)
		}
	}
	check(false, false) // never found: nobody's worried
	check(false, false)
	check(true, false)
	check(false, false) // one miss
	check(false, true)  // two: not detected
	check(false, true)
	check(true, false) // back
	if !strings.Contains(gopodGuardLine(bw.GuardDown, gopodCallName(guard)), "not detected") {
		t.Errorf("guard_down doesn't say not detected: %q", bw.GuardDown)
	}
}
