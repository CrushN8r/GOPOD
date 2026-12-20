// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_blocks_save_test.go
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

// TestBlocksSaveTool: the tool's own tests (blocks_save_001.py) - every song and card, saved unchanged, is
// the same file.
func TestBlocksSaveTool(t *testing.T) {
	test := filepath.Join(gopodChipperRoot(), "gopod_probes", "tools", "test_blocks_save_001.py")
	if out, err := exec.Command("python3", test).CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
}

// TestBlocksSave: a save is written and undone whole; another site's, an unknown kind and one that can't be
// written change nothing.
func TestBlocksSave(t *testing.T) {
	dir := t.TempDir()
	oldUndo, oldCompose := gopodUndoPath, gopodBlocksCompose
	gopodUndoPath = filepath.Join(dir, "undo.json")
	defer func() { gopodUndoPath, gopodBlocksCompose = oldUndo, oldCompose }()
	knobs, story := filepath.Join(dir, "knobs.json"), filepath.Join(dir, "story.md")
	read := func() string {
		a, _ := os.ReadFile(knobs)
		b, _ := os.ReadFile(story)
		return string(a) + "|" + string(b)
	}
	os.WriteFile(knobs, []byte("k1"), 0o644)
	os.WriteFile(story, []byte("s1"), 0o644)
	files := map[string]string{knobs: "k2", story: "s2"}
	gopodBlocksCompose = func([]byte) (map[string]string, error) { return files, nil }
	post := func(path, kind, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
		r.Header.Set("Content-Type", kind)
		r.RemoteAddr = "127.0.0.1:5000"
		w := httptest.NewRecorder()
		http.DefaultServeMux.ServeHTTP(w, r)
		return w
	}
	const save, undo = "/api-sdk/gopod_blocks_save", "/api-sdk/gopod_blocks_undo"
	if w := post(save, "text/plain", `{"kind":"song","id":"x"}`); w.Code != http.StatusForbidden || read() != "k1|s1" {
		t.Errorf("another site's: %d, %s", w.Code, read())
	}
	if post(save, "application/json", `{"kind":"x"}`); read() != "k1|s1" {
		t.Errorf("an unknown kind: %s", read())
	}
	if w := post(save, "application/json", `{"kind":"song","id":"x"}`); !strings.Contains(w.Body.String(), `"ok":true`) || read() != "k2|s2" {
		t.Errorf("a song: %s, %s", w.Body, read())
	}
	if w := post(undo, "application/json", `{}`); read() != "k1|s1" {
		t.Errorf("undone: %s, %s", w.Body, read())
	}
	files = map[string]string{knobs: "k2", filepath.Join(dir, "gone", "story.md"): "s2"}
	if w := post(save, "application/json", `{"kind":"song","id":"x"}`); strings.Contains(w.Body.String(), `"ok":true`) || read() != "k1|s1" {
		t.Errorf("one that can't be written: %s, %s", w.Body, read())
	}
}

// TestBlocksSaveSetting: a setting changed since, or given another kind of value, isn't saved.
func TestBlocksSaveSetting(t *testing.T) {
	file := gopodSettingsFileFor([]string{"countdown"})
	before, _ := os.ReadFile(file)
	defer func() {
		if now, _ := os.ReadFile(file); string(now) != string(before) {
			os.WriteFile(file, before, 0o644)
			t.Error("the settings file was changed")
		}
	}()
	for _, body := range []string{
		`{"kind":"setting","name":"countdown","changes":[{"path":["rattle_sound_seconds"],"was":-5,"now":3}]}`,
		`{"kind":"setting","name":"countdown","changes":[{"path":["no_such"],"was":1,"now":2}]}`,
	} {
		if said, ok := gopodBlocksSave([]byte(body)); ok {
			t.Errorf("%s: %s", body, said)
		}
	}
}

// ## EOF
