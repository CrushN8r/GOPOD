// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_cozmos_test.go
package wirepod_ttr

import (
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Every show moment's look is one the Cozmo helper has, and the show's three moments are set.
func TestGopodCozmoLooks(t *testing.T) {
	cz := gopodBrobotsSettings.Cozmos
	cmd := exec.Command("python3", filepath.Join(gopodChipperRoot(), cz.Tool), "looks")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("the helper's looks: %v %s", err, out)
	}
	have := map[string]bool{}
	for _, l := range strings.Fields(string(out)) {
		have[l] = true
	}
	for moment, look := range cz.Looks {
		if f := strings.Fields(look); len(f) == 0 || !have[f[0]] {
			t.Errorf("%s: %q is not one of the helper's looks: %s", moment, look, out)
		}
	}
	for _, moment := range []string{"wake_call", "good_run", "close"} {
		if cz.Looks[moment] == "" {
			t.Errorf("no look for %s", moment)
		}
	}
}

// A made voice's mouth shapes go with it to the Cozmo; none, or anything but the shapes' letters, sends none.
func TestGopodCozmoMouth(t *testing.T) {
	file := filepath.Join(t.TempDir(), "line.wav")
	for words, want := range map[string]string{
		`{"words": [], "mouth": "RRAALLOORR"}`: "RRAALLOORR",
		`{"words": []}`:                        "",
		`{"mouth": "RR; reboot"}`:              "",
	} {
		if err := os.WriteFile(strings.TrimSuffix(file, ".wav")+".words.json", []byte(words), 0o644); err != nil {
			t.Fatal(err)
		}
		if got := gopodCozmoMouth(file); got != want {
			t.Errorf("%s: %q, want %q", words, got, want)
		}
	}
	if got := gopodCozmoMouth(file + "x"); got != "" {
		t.Errorf("no words file: %q", got)
	}
}

// ## EOF

// A Cozmo line for a robot nobody wears is refused, not made in some voice.
func TestRobotLineNobodyWears(t *testing.T) {
	r := httptest.NewRequest(http.MethodPost, "/api-sdk/gopod_robot_line", strings.NewReader("robot=Cozmo+9&text=hi"))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	http.DefaultServeMux.ServeHTTP(w, r)
	if w.Code != http.StatusNotFound {
		t.Fatalf("Cozmo 9: %d, want 404", w.Code)
	}
}
