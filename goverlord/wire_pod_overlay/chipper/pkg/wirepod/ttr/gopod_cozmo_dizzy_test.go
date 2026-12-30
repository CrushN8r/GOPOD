// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_cozmo_dizzy_test.go
package wirepod_ttr

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// TestCozmoDizzy: an intern says his dizzy line once when his Cozmo runs low, its own security guard
// says which Cozmo is gone (or left released too long) and what to do, once, and that it's back, and asked if he's dizzy
// an intern gives his Cozmo's battery level.
func TestCozmoDizzy(t *testing.T) {
	bw := gopodBrobotsSettings.BatteryWatch
	for _, v := range []string{bw.CozmoDown, bw.CozmoReleased, bw.AskStates["cozmo_missing"]} {
		if !strings.Contains(v, "ift its arm, then robots-cozmos capture") {
			t.Fatalf("dizzy-brobots.md doesn't say what to do: %q", v)
		}
	}
	gopodCozmos.Lock()
	kept := gopodCozmos.how
	gopodCozmos.how = map[string]gopodCozmoHow{}
	gopodCozmos.Unlock()
	defer func() { gopodCozmos.Lock(); gopodCozmos.how = kept; gopodCozmos.Unlock() }()
	now := time.Now()
	q := 0
	for robot, guard := range map[string]string{"Cozmo 1": "INTEL 404 PNFH", "Cozmo 2": "INTEL 404 PNFT"} {
		intern := gopodRobotWearer(robot)
		if intern == "" {
			t.Fatalf("nobody has %s", robot)
		}
		good := fmt.Sprintf("COZMO_UP battery %.2f V", bw.RecoverVolts+0.1)
		low := fmt.Sprintf("COZMO_UP battery %.2f V", bw.CozmoLowVolts-0.05)
		read := func(out string, wantWho, wantIn string) {
			t.Helper()
			who, line := gopodCozmoReading(intern, out, now)
			if who != wantWho || (wantIn == "") != (line == "") || !strings.Contains(line, wantIn) {
				t.Errorf("%s %q: %q says %q, want %q with %q", intern, out, who, line, wantWho, wantIn)
			}
		}
		ask := func(want string) {
			t.Helper()
			q++
			if line, note := gopodDizzy(intern, strings.Repeat(" ", q)+"Are you feeling dizzy?"); !strings.Contains(line, want) || strings.Contains(line, "{") || note == "" {
				t.Errorf("%s asked: %q / %q, want %q", intern, line, note, want)
			}
		}
		read("COZMO_DOWN starting", "", "") // never seen here: nobody's worried
		read("COZMO_DOWN starting", "", "")
		read("COZMO_DOWN starting", "", "")
		ask("robots-cozmos capture")
		read(good, "", "")
		ask(fmt.Sprintf("%.2f volts", bw.RecoverVolts+0.1))
		read(low, "", "") // one dip
		read(good, "", "")
		read(low, "", "")
		read(low, intern, "dizzy")
		read(low, "", "") // once
		ask("dizzy")
		read(low+", on the charger, charging", "", "")
		read(low, "", "")
		read(low, intern, "charger")
		read("", "", "") // one missed answer
		read(good, "", "")
		read("COZMO_DOWN timeout", "", "")
		read("COZMO_DOWN timeout", guard, robot)
		read("COZMO_DOWN timeout", "", "")
		read(good, guard, "detected") // back: his guard says so, once
		read(good, "", "")
		read("COZMO_DOWN released", "", "")
		now = now.Add(gopodSecondsToDuration(bw.CozmoReleasedMin*60 - 30))
		read("COZMO_DOWN released", "", "")
		now = now.Add(time.Minute)
		read("COZMO_DOWN released", guard, robot)
		read("COZMO_DOWN released", "", "")
	}
}

// ## EOF
