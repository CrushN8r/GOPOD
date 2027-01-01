package wirepod_ttr

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/kercre123/wire-pod/chipper/pkg/vars"
)

// Every voice command's script is found from the overlay folder, and both places that run one
// (spoken and typed) find it the same way.
func TestIntentScriptsFound(t *testing.T) {
	root := gopodChipperRoot()
	b, err := os.ReadFile(filepath.Join(root, "customIntents.json"))
	if err != nil {
		t.Fatal(err)
	}
	var intents []struct{ Name, Exec string }
	if err := json.Unmarshal(b, &intents); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GOPOD_OVERLAY_CHIPPER", root)
	for _, c := range intents {
		if c.Exec == "" {
			continue
		}
		p := vars.GopodExecPath(c.Exec)
		if fi, err := os.Stat(p); err != nil || fi.Mode()&0o111 == 0 {
			t.Errorf("%s: %s is not a runnable file", c.Name, p)
		}
	}
	raw := regexp.MustCompile(`exec\.Command\(c\.Exec\b`)
	for _, f := range []string{"matchIntentSend.go", "gopod_typed_input.go"} {
		src, err := os.ReadFile(filepath.Join(root, "pkg", "wirepod", "ttr", f))
		if err != nil {
			t.Fatal(err)
		}
		if raw.Match(src) {
			t.Errorf("%s runs a voice command's script without vars.GopodExecPath", f)
		}
	}
}
