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
	var people []struct{ ID, Call, Body string }
	if err := json.Unmarshal([]byte(strings.TrimSuffix(strings.TrimSpace(list), ";")), &people); err != nil || len(people) == 0 {
		t.Fatalf("the page's personas: %v, %d of them", err, len(people))
	}
	for _, p := range people {
		if gopodReporterVoice(p.Call) == "" {
			t.Errorf("%s: %q has no voice", p.ID, p.Call)
		}
		_, cozmo := gopodBrobotsSettings.Cozmos.Hosts[p.Call]
		_, scout := gopodBrobotsSettings.Scouts.Hosts[p.Call]
		if cozmo != (p.Body == "Cozmo") || scout != (p.Body == "Scout") {
			t.Errorf("%s: its card says robot: %s, the settings differ (cozmos.hosts, scouts.hosts)", p.ID, p.Body)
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

// ## EOF
