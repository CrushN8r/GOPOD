// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_guard_for_test.go
package wirepod_ttr

import "testing"

// Each guard gives his own robots' warnings; when his Scout drops out and the other's is up, the
// other guard takes them.
func TestGuardForCovers(t *testing.T) {
	saved, savedUp := gopodBrobotsSettings.BatteryWatch.Guards, gopodScouts.up
	defer func() { gopodBrobotsSettings.BatteryWatch.Guards, gopodScouts.up = saved, savedUp }()
	gopodBrobotsSettings.BatteryWatch.Guards = map[string]string{"Brobot 1": "G1", "Cozmo 2": "G2"}
	for _, c := range []struct {
		up          map[string]string
		robot, want string
	}{
		{map[string]string{"G1": "a", "G2": "b"}, "Brobot 1", "G1"},
		{map[string]string{"G2": "b"}, "Brobot 1", "G2"},
		{map[string]string{"G1": "a"}, "Cozmo 2", "G1"},
		{map[string]string{}, "Brobot 1", "G1"},
		{map[string]string{"G1": "a"}, "Scout 9", ""},
	} {
		gopodScouts.up = c.up
		if got := gopodGuardFor(c.robot); got != c.want {
			t.Errorf("up %v, %s: got %q, want %q", c.up, c.robot, got, c.want)
		}
	}
}
