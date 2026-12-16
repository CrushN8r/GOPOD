// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_office_building_test.go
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

// TestOfficeBuilding: every building in the ops manual stands - its folders are real and hold
// rooms; the mission is under it word for word; a persona's room carries its chat colours' key.
func TestOfficeBuilding(t *testing.T) {
	ob := gopodBrobotsSettings.OfficeBuilding
	if len(ob.Buildings) == 0 || ob.Penthouse == "" || ob.Floor == "" || ob.Basement == "" {
		t.Fatal("office_building is needed (ops_manual/office_building.md)")
	}
	for _, b := range ob.Buildings {
		for _, rel := range b.Folders {
			if st, err := os.Stat(filepath.Join(gopodRepoRoot(), strings.TrimSpace(rel))); err != nil || !st.IsDir() {
				t.Errorf("%s: no folder %q", b.Name, strings.TrimSpace(rel))
			}
		}
	}
	if got := strings.Join(gopodOfficeMission(), ", "); got != "Clarity through Confusion, Focus through Distraction, Bravery through Fear, Success through Failure" {
		t.Errorf("the mission under the buildings: %q", got)
	}
	persona := false
	for _, b := range gopodOfficeBuildings() {
		rooms := len(b.Penthouse)
		for _, f := range b.Floors {
			rooms += len(f)
			for _, r := range f {
				persona = persona || r.Persona != ""
			}
		}
		if rooms == 0 {
			t.Errorf("%s has no rooms", b.Name)
		}
	}
	if !persona {
		t.Error("no persona's room carries its colours")
	}
	rec := httptest.NewRecorder()
	http.DefaultServeMux.ServeHTTP(rec, httptest.NewRequest("GET", "/gopod_office_building.json", nil))
	var got struct {
		Buildings []gopodOfficeBuilding `json:"buildings"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil || len(got.Buildings) != len(ob.Buildings) {
		t.Errorf("the page's feed: %v, %d buildings", err, len(got.Buildings))
	}
}

// ## EOF
