// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_robot_bodies_test.go
package wirepod_ttr

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Every persona knows its own robot body, from its card, and everyone else's; a voice knows it has none.
func TestEveryPersonaKnowsItsRobotBody(t *testing.T) {
	bodies := 0
	for _, who := range gopodPersonaProfileHosts(&gopodBrobotsSettings) {
		if key := gopodNumpadKeyToday(who); key == "" || !strings.Contains(gopodRobotBody(who), key) {
			t.Errorf("%s doesn't know its numpad key: %q", who, key)
		}
		robot, body, can := gopodRobotOf(who)
		brain := gopodBrainText(who, "What's up?")
		if body == "" {
			if !strings.Contains(brain, "I have no robot body") {
				t.Errorf("%s: a voice doesn't know it has no body", who)
			}
			continue
		}
		bodies++
		if gopodRobotBodyParts(body) == "" {
			t.Errorf("%s: robot-bodies.md has no section for a %s", who, body)
		}
		if !strings.Contains(brain, "a "+body+" robot body") || !strings.Contains(brain, can) || !strings.Contains(brain, robot) {
			t.Errorf("%s: its brain doesn't have its own robot, %s", who, robot)
		}
		if f := gopodRobotBodyFact(who, "What robot body do you have?"); !strings.Contains(f, robot) {
			t.Errorf("%s: asked its body: %q", who, f)
		}
		if !strings.Contains(brain, gopodRobotBodies()) || !strings.Contains(gopodRobotBodies(), gopodCallName(who)) {
			t.Errorf("%s: the bodies here leave it out: %s", who, gopodRobotBodies())
		}
	}
	if bodies == 0 {
		t.Fatal("no persona has a robot body")
	}
	if gopodRobotWearer("Cozmo 1") == "" || gopodRobotWearer("Cozmo 9") != "" {
		t.Errorf("who has Cozmo 1: %q, Cozmo 9: %q", gopodRobotWearer("Cozmo 1"), gopodRobotWearer("Cozmo 9"))
	}
	if f := gopodRobotBodyFact("CHALK", "What's the weather?"); f != "" {
		t.Errorf("not about its body: %q", f)
	}
	if f := gopodRobotBodyFact("CHALK", "Which key is Git Repo on?"); !strings.Contains(f, "GIT REPO has Cozmo 1") || !strings.Contains(f, "KP3") {
		t.Errorf("who's on which key: %q", f)
	}
	if bad, _ := gopodSourceCheckKeys(); len(bad) > 0 {
		t.Error(strings.Join(bad, "\n"))
	}
	t.Log(gopodRobotBodies())
	t.Log(gopodRobotBody("GIT REPO"))
}

// The one command pipeline's own tests (robot_commands_001.py): no robot is reached.
func TestRobotCommandPipeline(t *testing.T) {
	test := filepath.Join(gopodChipperRoot(), "..", "..", "runtime", "songs", "tools", "test_robot_commands_001.py")
	if out, err := exec.Command("python3", test).CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
}

// A song's knobs.json and zKnobs.md: the one changed last is played (knobs_md_001.py).
func TestKnobsChangedLast(t *testing.T) {
	test := filepath.Join(gopodChipperRoot(), "..", "..", "runtime", "songs", "tools", "test_knobs_md_001.py")
	if out, err := exec.Command("python3", test).CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
}

// ## EOF
