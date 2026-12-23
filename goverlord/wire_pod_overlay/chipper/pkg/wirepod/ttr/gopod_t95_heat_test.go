package wirepod_ttr

import (
	"strings"
	"testing"
)

// TestT95Heat: a box at 85 or more gets one warning from its Cozmo's guard; back under 80, one
// all-clear; the temperature line never reaches the Cozmo check.
func TestT95Heat(t *testing.T) {
	var intern string
	for robot := range gopodBrobotsSettings.Cozmos.Hosts {
		if robot == "Cozmo 2" {
			intern = gopodRobotWearer(robot)
		}
	}
	if intern == "" {
		t.Skip("no Cozmo 2 wearer")
	}
	defer gopodT95Hot.Delete(intern)
	if out := gopodT95Heat(intern, "COZMO_UP battery 4.1 V\nT95_TEMP 75397"); out != "COZMO_UP battery 4.1 V" {
		t.Fatalf("temperature line left in: %q", out)
	}
	who, line := gopodT95Reading(intern, 86.4)
	if who != "INTEL 404 PNFT" || !strings.Contains(line, "T95 box 2 is running hot, 86 degrees") {
		t.Fatalf("hot: %q %q", who, line)
	}
	if _, again := gopodT95Reading(intern, 90); again != "" {
		t.Fatalf("warned twice: %q", again)
	}
	if _, cool := gopodT95Reading(intern, 82); cool != "" {
		t.Fatalf("cleared above t95_cool_c: %q", cool)
	}
	if _, cool := gopodT95Reading(intern, 79); !strings.Contains(cool, "T95 box 2 is back down to 79") {
		t.Fatalf("cool: %q", cool)
	}
}
