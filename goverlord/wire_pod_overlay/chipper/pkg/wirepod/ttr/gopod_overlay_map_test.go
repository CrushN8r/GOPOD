package wirepod_ttr

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Every .go file in the overlay's ttr folder is in overlay.json - a file left out is never built or
// tested.
func TestOverlayMapHasEveryFile(t *testing.T) {
	root := os.Getenv("GOPOD_OVERLAY_CHIPPER")
	if root == "" {
		t.Skip("GOPOD_OVERLAY_CHIPPER not set (the deploy sets it)")
	}
	raw, err := os.ReadFile(filepath.Join(filepath.Dir(root), "overlay.json"))
	if err != nil {
		t.Fatal(err)
	}
	var m struct{ Replace map[string]string }
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	have := map[string]bool{}
	for _, v := range m.Replace {
		have[filepath.Base(v)] = true
	}
	files, _ := filepath.Glob(filepath.Join(root, "pkg", "wirepod", "ttr", "*.go"))
	for _, f := range files {
		if b := filepath.Base(f); !have[b] && strings.HasPrefix(b, "gopod_") {
			t.Errorf("%s is not in overlay.json - add it, or it is never built or tested", b)
		}
	}
}
