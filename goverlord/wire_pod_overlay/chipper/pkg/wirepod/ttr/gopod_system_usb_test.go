// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_system_usb_test.go
package wirepod_ttr

import (
	"encoding/json"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Git Repo's panel, PLAYHEAD's assignment: each port by its job, what isn't plugged in said so.
func TestUSBPanel(t *testing.T) {
	if title := gopodUSBPanelTitle(); !strings.Contains(title, "GIT REPO") || !strings.Contains(title, "PLAYHEAD") {
		t.Errorf("whose panel it is: %q", title)
	}
	// Its own mic and numpad IDs: a machine without the rig's gets one stand-in device for both.
	np := &gopodBrobotsSettings.NumpadPTT
	mic, pad := np.MicUSBIDs, np.NumpadUSBIDs
	np.MicUSBIDs, np.NumpadUSBIDs = []string{"0000:00a1"}, []string{"0000:00a2"}
	defer func() { np.MicUSBIDs, np.NumpadUSBIDs = mic, pad }()
	ports, rest := gopodUSBPorts([]gopodUSBDevice{{ID: np.MicUSBIDs[0], Name: "a mic"}, {ID: "0000:0001", Name: "a thing"}, {ID: "0000:0002", Name: "USB2.0 Hub"}})
	if len(ports) != 2+len(np.USBPorts) || ports[0].Name != "a mic" || ports[1].Job != "numpad" || ports[1].ID != "" {
		t.Errorf("the ports: %+v", ports)
	}
	if len(rest) != 1 || rest[0].Name != "a thing" {
		t.Errorf("the rest, no hubs: %+v", rest)
	}
	for _, p := range np.USBPorts {
		if job, ids, ok := strings.Cut(p, " > "); !ok || job == "" || !strings.Contains(ids, ":") {
			t.Errorf("a port on Git Repo's job card: %q - job > id, id", p)
		}
	}
}

// The weather run's map: every piece the run says is on it, each field is in the API's answer, and the
// API's calls are the ones the code makes. The key is never shown.
func TestWeatherRunMap(t *testing.T) {
	lw := gopodBrobotsSettings.LiveWeather
	answers := map[string]any{}
	for call, text := range map[string]string{
		"geocode": `{"name":"Windsor","state":"Ontario","country":"CA","lat":42.3,"lon":-83}`,
		"weather": `{"weather":[{"description":"clear sky"}],"main":{"temp":20.4},"dt":1790000000,"timezone":-14400}`,
	} {
		var v any
		if err := json.Unmarshal([]byte(text), &v); err != nil {
			t.Fatal(err)
		}
		answers[call] = v
	}
	facts := gopodWeatherFacts{Name: "Windsor", State: "Ontario", Country: "CA", Description: "clear sky", TempC: 20.4, Local: time.Unix(1790000000-14400, 0).UTC(), Answers: answers}
	cacheKey := strings.ToLower(lw.Location)
	gopodWeatherCache.Lock()
	old, had := gopodWeatherCache.places[cacheKey]
	gopodWeatherCache.places[cacheKey] = gopodWeatherCached{facts: facts, at: time.Now()}
	gopodWeatherCache.Unlock()
	defer func() {
		gopodWeatherCache.Lock()
		defer gopodWeatherCache.Unlock()
		if delete(gopodWeatherCache.places, cacheKey); had {
			gopodWeatherCache.places[cacheKey] = old
		}
	}()
	mapped := map[string]bool{}
	for _, row := range lw.APIMap {
		f := strings.Split(row, " > ")
		if len(f) != 4 {
			t.Errorf("a row of the map: %q - steps > piece > call > fields", row)
			continue
		}
		mapped[f[1]] = true
		if f[2] == "none" {
			continue
		}
		for _, field := range strings.Split(f[3], ",") {
			if gopodWeatherField(answers[f[2]], strings.TrimSpace(field)) == "" {
				t.Errorf("%s: %s has no %s", f[1], f[2], field)
			}
		}
	}
	for slot := range gopodWeatherSlots("", facts) {
		if !mapped[slot] {
			t.Errorf("%s is said in the run, and isn't on its map", slot)
		}
	}
	lines := strings.Join(gopodWeatherMapLines(facts, nil), "\n")
	for _, want := range []string{"main.temp = 20.4", "20° Celsius", "weather.0.description = clear sky", "name = Windsor"} {
		if !strings.Contains(lines, want) {
			t.Errorf("the map doesn't show %q:\n%s", want, lines)
		}
	}
	bad := strings.Join(gopodWeatherMapLines(gopodWeatherFacts{}, &url.Error{Op: "Get", URL: "http://x?appid=SECRET", Err: errors.New("no route")}), "\n")
	if strings.Contains(bad, "SECRET") || !strings.Contains(bad, "no route") {
		t.Errorf("offline: %s", bad)
	}
	if root := os.Getenv("GOPOD_OVERLAY_CHIPPER"); root != "" {
		code, err := os.ReadFile(filepath.Join(root, "pkg/wirepod/ttr/gopod_live_weather.go"))
		if err != nil {
			t.Fatal(err)
		}
		for call, at := range lw.APICalls {
			if !strings.Contains(string(code), "://"+at+"?") {
				t.Errorf("the %s call isn't %s in the code", call, at)
			}
		}
	}
	t.Log("\n" + lines)
}

// ## EOF
