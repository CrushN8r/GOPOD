// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_blocks_test.go
package wirepod_ttr

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestBlocksPersonas: every persona on the blocks page has a voice, and the robot its card names is the one
// the settings move.
func TestBlocksPersonas(t *testing.T) {
	js, err := gopodBlocksPersonas()
	if err != nil {
		t.Fatal(err)
	}
	_, list, _ := strings.Cut(string(js), "const PERSONAS = ")
	var people []struct{ ID, Call, Robot, Body string }
	if err := json.Unmarshal([]byte(strings.TrimSuffix(strings.TrimSpace(list), ";")), &people); err != nil || len(people) == 0 {
		t.Fatalf("the page's personas: %v, %d of them", err, len(people))
	}
	for _, p := range people {
		if gopodReporterVoice(p.Call) == "" {
			t.Errorf("%s: %q has no voice", p.ID, p.Call)
		}
		_, cozmo := gopodBrobotsSettings.Cozmos.Hosts[p.Robot]
		_, scout := gopodBrobotsSettings.Scouts.Hosts[p.Robot]
		if (cozmo || scout) && gopodRobotWearer(p.Robot) != p.Call {
			t.Errorf("%s: its card has %s, and so does %s's", p.ID, p.Robot, gopodRobotWearer(p.Robot))
		}
		if cozmo != (p.Body == "Cozmo") || scout != (p.Body == "Scout") {
			t.Errorf("%s: its card says robot: %s, not one in the settings (cozmos.hosts, scouts.hosts)", p.ID, p.Robot)
		}
	}
}

// TestBlocksRun: a song from the page is written under the page's own song id and started once; with
// no steps, before LLM Ready, or sent from another site, nothing starts.
func TestBlocksRun(t *testing.T) {
	oldStart, oldDir, gate := gopodBlocksStart, gopodBlocksDir, gopodWarmGateClosed.Load()
	dir, started := filepath.Join(t.TempDir(), "song"), ""
	gopodBlocksDir = func() string { return dir }
	gopodBlocksStart = func(dir string) error { started = dir; return nil }
	gopodWarmGateClosed.Store(false)
	defer func() { gopodBlocksStart, gopodBlocksDir = oldStart, oldDir; gopodWarmGateClosed.Store(gate) }()
	post := func(kind, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodPost, "/api-sdk/gopod_blocks_run", strings.NewReader(body))
		r.Header.Set("Content-Type", kind)
		r.RemoteAddr = "127.0.0.1:5000"
		w := httptest.NewRecorder()
		http.DefaultServeMux.ServeHTTP(w, r)
		return w
	}
	song := `{"knobs":{"song_id":"../../x","steps":[{"step_id":"brobots_wake_0001","note":"wake_both"}]},"story":"# x"}`
	if w := post("text/plain", song); w.Code != http.StatusForbidden || started != "" {
		t.Errorf("another site's post: %d, started %q", w.Code, started)
	}
	if w := post("application/json", `{"knobs":{"steps":[]},"story":"# x"}`); !strings.Contains(w.Body.String(), "no steps") || started != "" {
		t.Errorf("no steps: %s, started %q", w.Body, started)
	}
	if w := post("application/json", song); !strings.Contains(w.Body.String(), `"ok":true`) || started != dir {
		t.Fatalf("a song: %s, started %q", w.Body, started)
	}
	var knobs struct {
		SongID string `json:"song_id"`
	}
	b, _ := os.ReadFile(filepath.Join(dir, "knobs.json"))
	if json.Unmarshal(b, &knobs); knobs.SongID != gopodBlocksSongID {
		t.Errorf("its song id: %q", knobs.SongID)
	}
	gopodWarmGateClosed.Store(true)
	started = ""
	if w := post("application/json", song); strings.Contains(w.Body.String(), `"ok":true`) || started != "" {
		t.Errorf("before LLM Ready: %s", w.Body)
	}
}

// TestBlocksRepo (a folder starting with _ is a template, not a song): the page's shelf has every song in the repo with its steps and words, a folder opens, one
// outside GOPOD doesn't, and a song with its own start isn't run from the page.
func TestBlocksRepo(t *testing.T) {
	js, err := gopodBlocksRepo()
	if err != nil {
		t.Fatal(err)
	}
	_, list, _ := strings.Cut(string(js), "const SHELF = ")
	var shelf []struct {
		ID    string
		Steps []json.RawMessage
	}
	if err := json.NewDecoder(strings.NewReader(list)).Decode(&shelf); err != nil {
		t.Fatal(err)
	}
	songs := map[string]int{}
	for _, s := range shelf {
		songs[s.ID] = len(s.Steps)
	}
	files, _ := filepath.Glob(filepath.Join(gopodChipperRoot(), "..", "..", "runtime", "songs", "[^_]*", "knobs.json"))
	for _, file := range files {
		var song struct {
			ID    string            `json:"song_id"`
			Steps []json.RawMessage `json:"steps"`
		}
		if b, _ := os.ReadFile(file); json.Unmarshal(b, &song) != nil || songs[song.ID] != len(song.Steps) {
			t.Errorf("%s: %d steps, %d on the page", file, len(song.Steps), songs[song.ID])
		}
	}
	if len(files) == 0 {
		t.Error("no songs found")
	}
	ask := func(path string) int {
		w := httptest.NewRecorder()
		http.DefaultServeMux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/gopod_blocks/repo_folder?path="+path, nil))
		return w.Code
	}
	if got := ask("goverlord/runtime/songs"); got != http.StatusOK {
		t.Errorf("the songs' folder: %d", got)
	}
	for _, path := range []string{"../../..", "/etc", ".git"} {
		if got := ask(path); got != http.StatusNotFound {
			t.Errorf("%s: %d", path, got)
		}
	}
	if _, err := gopodBlocksWrite(map[string]any{"song_type": "lyric_video", "steps": []any{map[string]any{"step_id": "x", "note": "y"}}}, "# x"); err == nil {
		t.Error("a song with its own start was written")
	}
}

// ## EOF
