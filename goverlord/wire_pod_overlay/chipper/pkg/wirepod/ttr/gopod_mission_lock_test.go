// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_mission_lock_test.go
package wirepod_ttr

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// LOCKED the company mission, the four lines, word for word.
var gopodMissionLines = []string{
	"Clarity through Confusion",
	"Focus through Distraction",
	"Bravery through Fear",
	"Success through Failure",
}

// Reworded versions that must never come back.
var gopodMissionRewords = []string{
	"distraction into focus",
	"fear into bravery",
	"failure into forward motion",
}

func TestMissionLock(t *testing.T) {
	root := os.Getenv("GOPOD_OVERLAY_CHIPPER")
	if root == "" {
		t.Skip("GOPOD_OVERLAY_CHIPPER not set (the deploy sets it)")
	}
	repo := filepath.Join(root, "..", "..", "..")
	for _, f := range []string{
		"goverlord/wire_pod_overlay/chipper/gopod_probes/foundation_packs/gopod_core.txt",
		"goverlord/wire_pod_overlay/chipper/gopod_probes/topic_clusters/company/README.md",
		"docs/ACCESSMATH.md",
	} {
		data, err := os.ReadFile(filepath.Join(repo, f))
		if err != nil {
			t.Errorf("LOCKED: %s is missing: %v", f, err)
			continue
		}
		for _, l := range gopodMissionLines {
			if !strings.Contains(string(data), l) {
				t.Errorf("LOCKED: %s lost the mission line %q", f, l)
			}
		}
	}
	filepath.Walk(repo, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if info.IsDir() {
			if n := info.Name(); n == ".git" || n == ".claude" || n == "node_modules" {
				return filepath.SkipDir
			}
			return nil
		}
		if ext := filepath.Ext(p); ext != ".md" && ext != ".txt" && ext != ".json" {
			return nil
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return nil
		}
		low := strings.ToLower(string(data))
		for _, r := range gopodMissionRewords {
			if strings.Contains(low, r) {
				t.Errorf("LOCKED: %s rewords the mission (%q) - the four lines are word for word", p, r)
			}
		}
		return nil
	})
}

// The closer ends on DOC's Take: a live take, then "Boom! Done! Class Dismissed!" - with no take
// back from the model, the line is the ending alone.
func TestDocsTakeCloser(t *testing.T) {
	var line string
	for _, l := range gopodBrobotsSettings.SignOff.Lines {
		if strings.Contains(l.Text, gopodDocsTakeSlot) {
			line = l.Text
		}
	}
	if !strings.HasSuffix(line, "Boom! Done! Class Dismissed!") {
		t.Fatalf("no DOC's Take line ending the sign-off: %q", line)
	}
	if got := strings.TrimSpace(strings.ReplaceAll(line, gopodDocsTakeSlot, gopodDocsTake(""))); got != "Boom! Done! Class Dismissed!" {
		t.Errorf("no take: %q", got)
	}
	if got := gopodDocsTake("  DOC's Take: \"Numbers lie less than people do.\"\n"); got != "Numbers lie less than people do." {
		t.Errorf("take cleaned = %q", got)
	}
	if p := gopodDocsTakePrompt(); p == "" || strings.Contains(p, "{asked}") {
		t.Errorf("take prompt = %q", p)
	}
}

// ## EOF
