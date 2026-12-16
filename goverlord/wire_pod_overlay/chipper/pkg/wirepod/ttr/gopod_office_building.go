// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_office_building.go
package wirepod_ttr

import (
	"encoding/json"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// The GOPOD office buildings (ops_manual/office_building.md): each building is a list of repo
// folders - the penthouse is each folder's README headline, each floor down one level deeper, each
// room a card (its # label and summary); the company mission under every building. Built live
// from the cards for /gopod_office_building.html.

type gopodOfficeRoom struct {
	Title   string `json:"title"`
	Head    string `json:"head"`
	Path    string `json:"path"`
	Persona string `json:"persona,omitempty"` // its persona_colours key, when the card is a persona's
}

type gopodOfficeBuilding struct {
	Name      string              `json:"name"`
	Slug      string              `json:"slug"`
	Penthouse []gopodOfficeRoom   `json:"penthouse"`
	Floors    [][]gopodOfficeRoom `json:"floors"`
}

var (
	gopodOfficeLabelRE   = regexp.MustCompile(`(?m)^# (.+)$`)
	gopodOfficeSummaryRE = regexp.MustCompile(`(?m)^- (?:\*\*)?summary:(?:\*\*)? ?(.+)$`)
	gopodOfficeLinkRE    = regexp.MustCompile(`\[([^\]]+)\]\([^)]*\)`)
	gopodOfficeVarRE     = regexp.MustCompile(`\{([A-Z0-9 ]+)\.(?:call|name|nickname)\}`)
	gopodOfficeMissionRE = regexp.MustCompile(`Clarity through Confusion, Focus through Distraction, Bravery through Fear, Success through Failure`)
)

func gopodOfficePlain(s string) string {
	s = gopodOfficeLinkRE.ReplaceAllString(s, "$1")
	s = gopodOfficeVarRE.ReplaceAllString(s, "$1")
	s = strings.NewReplacer("**", "", "`", "").Replace(s)
	return strings.Join(strings.Fields(s), " ")
}

// gopodOfficeRoomOf: a card's title and headline - its summary, else its first plain line.
func gopodOfficeRoomOf(path string, personas map[string]string) gopodOfficeRoom {
	data, _ := os.ReadFile(path)
	t := string(data)
	room := gopodOfficeRoom{Title: filepath.Base(path), Path: strings.TrimPrefix(path, gopodRepoRoot()+string(os.PathSeparator))}
	if m := gopodOfficeLabelRE.FindStringSubmatch(t); m != nil {
		room.Title = gopodOfficePlain(m[1])
	}
	if m := gopodOfficeSummaryRE.FindStringSubmatch(t); m != nil {
		room.Head = gopodOfficePlain(m[1])
	} else {
		for _, l := range strings.Split(t, "\n") {
			l = strings.TrimSpace(l)
			if l != "" && !strings.HasPrefix(l, "#") && !strings.HasPrefix(l, "-") && !strings.HasPrefix(l, "|") && !strings.HasPrefix(l, "<!--") && !strings.HasPrefix(l, "```") {
				room.Head = gopodOfficePlain(l)
				break
			}
		}
	}
	room.Persona = personas[filepath.Clean(path)]
	return room
}

// gopodOfficePersonas: each persona card -> its key in the chat page's persona_colours.
func gopodOfficePersonas() map[string]string {
	out := map[string]string{}
	data, err := gopodSettingsMerged()
	if err != nil {
		return out
	}
	var page struct {
		Colours map[string]json.RawMessage `json:"persona_colours"`
	}
	if json.Unmarshal(data, &page) != nil {
		return out
	}
	for key := range page.Colours {
		if f := gopodPersonaProfileFile(key); f != "" {
			out[filepath.Clean(f)] = key
		}
	}
	return out
}

// gopodOfficeMission: the company mission's four lines, as gopod_core.txt says them.
func gopodOfficeMission() []string {
	data, _ := os.ReadFile(filepath.Join(gopodChipperRoot(), "gopod_probes", "foundation_packs", "gopod_core.txt"))
	m := gopodOfficeMissionRE.FindString(string(data))
	if m == "" {
		return nil
	}
	return strings.Split(m, ", ")
}

func gopodOfficeBuildings() []gopodOfficeBuilding {
	ob := gopodBrobotsSettings.OfficeBuilding
	skip := map[string]bool{}
	for _, s := range ob.Skip {
		skip[strings.TrimSpace(s)] = true
	}
	personas := gopodOfficePersonas()
	var out []gopodOfficeBuilding
	for _, b := range ob.Buildings {
		bld := gopodOfficeBuilding{Name: b.Name, Slug: b.Slug}
		levels := map[int][]gopodOfficeRoom{}
		for _, rel := range b.Folders {
			root := filepath.Join(gopodRepoRoot(), strings.TrimSpace(rel))
			if st, err := os.Stat(root); err != nil || !st.IsDir() {
				continue
			}
			if _, err := os.Stat(filepath.Join(root, "README.md")); err == nil {
				bld.Penthouse = append(bld.Penthouse, gopodOfficeRoomOf(filepath.Join(root, "README.md"), personas))
			}
			_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
				if err != nil {
					return nil
				}
				depth := strings.Count(strings.TrimPrefix(p, root), string(os.PathSeparator))
				if d.IsDir() {
					if p != root && (skip[d.Name()] || ob.MaxFloors > 0 && depth >= ob.MaxFloors) {
						return fs.SkipDir
					}
					return nil
				}
				if !strings.HasSuffix(p, ".md") || filepath.Dir(p) == root && d.Name() == "README.md" {
					return nil
				}
				lvl := depth // a subfolder's README sits on the floor above its cards
				if d.Name() == "README.md" {
					lvl--
				}
				levels[lvl] = append(levels[lvl], gopodOfficeRoomOf(p, personas))
				return nil
			})
		}
		var keys []int
		for k := range levels {
			keys = append(keys, k)
		}
		sort.Ints(keys)
		for _, k := range keys {
			bld.Floors = append(bld.Floors, levels[k])
		}
		out = append(out, bld)
	}
	return out
}

func init() {
	http.HandleFunc("/gopod_office_building.json", func(w http.ResponseWriter, r *http.Request) {
		ob := gopodBrobotsSettings.OfficeBuilding
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"title": ob.Title, "tag": ob.Tag, "tower_tag": ob.TowerTag, "penthouse": ob.Penthouse,
			"floor": ob.Floor, "basement": ob.Basement, "city_basement": ob.CityBasement, "more": ob.More,
			"no_readme": ob.NoReadme, "skyline": ob.Skyline, "max_rooms": ob.MaxRooms,
			"mission": gopodOfficeMission(), "buildings": gopodOfficeBuildings(),
		})
	})
}

// ## EOF
