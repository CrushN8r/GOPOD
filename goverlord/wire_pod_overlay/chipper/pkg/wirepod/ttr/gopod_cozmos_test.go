// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_cozmos_test.go
package wirepod_ttr

import (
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

// ## EOF
