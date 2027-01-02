// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_song_standard_test.go
package wirepod_ttr

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// The song standard: every song folder has a status line, both files name the same steps, and every
// note is one the song's player knows.
var (
	gopodSongStatusLine = regexp.MustCompile(`^\*\*Status:\*\* (GOLDEN|WIP)$`)
	gopodSongStepLine   = regexp.MustCompile(`^## STEP (\S+)\s*$`)
	gopodEngineNotes    = map[string]bool{"wake_both": true, "brobots_ready_together": true, "say_turn": true,
		"say": true, "animation": true, "emotion_beat": true, "arm_cue": true, "nod": true,
		"wheel_nudge": true, "countdown": true, "weather": true, "connect": true, "pause": true, "exit": true,
		"sleep_both": true, "stir": true, "all_asleep": true, "system_line": true, "look": true, "combo": true, "sound": true, "wake_sleepy": true, "picture": true, "thinking": true,
		"reboot_both": true, "wake_all": true, "cubewave": true, "sequence": true,
		"swivel": true, "sideways": true, "forward": true, "stop": true, "night_vision": true, "explore": true} // this line: every robot's moves (robot_commands_001.py NOTES)
)

func TestSongFoldersFollowTheStandard(t *testing.T) {
	songs := filepath.Join(gopodChipperRoot(), "..", "..", "runtime", "songs")
	dirs, err := os.ReadDir(songs)
	if err != nil {
		t.Skip("no songs folder: " + err.Error())
	}
	checked := 0
	for _, d := range dirs {
		if !d.IsDir() || d.Name() == "tools" {
			continue
		}
		dir := filepath.Join(songs, d.Name())
		story, err := os.ReadFile(filepath.Join(dir, "story.md"))
		if err != nil {
			t.Errorf("%s: no story.md", d.Name())
			continue
		}
		checked++
		lines := strings.Split(string(story), "\n")
		status := false
		for i, l := range lines {
			if i >= 6 {
				break
			}
			status = status || gopodSongStatusLine.MatchString(strings.TrimSpace(l))
		}
		if !status {
			t.Errorf("%s/story.md: no status line (**Status:** GOLDEN|WIP) under the title", d.Name())
		}
		storySteps := map[string]bool{}
		for _, l := range lines {
			if m := gopodSongStepLine.FindStringSubmatch(strings.TrimSpace(l)); m != nil {
				storySteps[m[1]] = true
			}
		}
		for _, knobsName := range []string{"knobs.json", "zKnobs.json"} {
			data, err := os.ReadFile(filepath.Join(dir, knobsName))
			if err != nil {
				if knobsName == "knobs.json" {
					t.Errorf("%s: no knobs.json", d.Name())
				}
				continue
			}
			var k struct {
				SongType string `json:"song_type"`
				Steps    []struct {
					StepID string `json:"step_id"`
					Note   string `json:"note"`
				} `json:"steps"`
			}
			if err := json.Unmarshal(data, &k); err != nil {
				t.Errorf("%s/%s: %v", d.Name(), knobsName, err)
				continue
			}
			if len(k.Steps) == 0 {
				continue // a launched program, not a step song (the Bingo game)
			}
			known := gopodEngineNotes
			if k.SongType == "llm_warm" {
				known = gopodOpenerNotes
			}
			inKnobs := map[string]bool{}
			for _, s := range k.Steps {
				inKnobs[s.StepID] = true
				if !known[s.Note] {
					t.Errorf("%s/%s: step %s has an unknown note %q", d.Name(), knobsName, s.StepID, s.Note)
				}
				if !storySteps[s.StepID] {
					t.Errorf("%s: step %s is in %s but not in story.md", d.Name(), s.StepID, knobsName)
				}
			}
			for id := range storySteps {
				if !inKnobs[id] {
					t.Errorf("%s: step %s is in story.md but not in %s", d.Name(), id, knobsName)
				}
			}
		}
	}
	if checked == 0 {
		t.Error("no song folders checked")
	}
}

// Anchor folders: a card outside one links to the folder's head card (or, for the alias play
// studio, one of its own guides or a folder's head card), never deeper, so what sits inside can drop
// in or out without editing anything else.
func TestCardsLinkOnlyToAnchors(t *testing.T) {
	repo := filepath.Join(gopodChipperRoot(), "..", "..", "..")
	anchors := []struct {
		dir string
		ok  *regexp.Regexp
	}{
		{"goverlord/runtime/songs", regexp.MustCompile(`^(README\.md)?$`)},
		{"docs/alias_play_studio", regexp.MustCompile(`^([^/]+\.md|[^/]+/(README\.md)?)?$`)},
		{"goverlord/wire_pod_overlay", regexp.MustCompile(`^(.*/)?(README\.md)?$`)},
	}
	link := regexp.MustCompile(`(!?)\[[^\]]*\]\(([^)#\s]+)`)
	var tracked map[string]bool // the repo's own files: a private, git-ignored one (a .local.md) isn't a card
	if out, err := exec.Command("git", "-C", repo, "ls-files").Output(); err == nil {
		tracked = map[string]bool{}
		for _, f := range strings.Split(string(out), "\n") {
			tracked[f] = true
		}
	}
	_ = filepath.WalkDir(repo, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if n := d.Name(); n == ".git" || n == "locks" || n == "node_modules" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(p, ".md") {
			return nil
		}
		rel, _ := filepath.Rel(repo, p)
		if tracked != nil && !tracked[filepath.ToSlash(rel)] {
			return nil
		}
		if rel == "docs/BROBOT_ASKS.md" { // the generated card index: it lists every card
			return nil
		}
		data, _ := os.ReadFile(p)
		for _, m := range link.FindAllStringSubmatch(string(data), -1) {
			if m[1] == "!" || strings.Contains(m[2], "://") { // a picture shown, or a web link
				continue
			}
			target, _ := filepath.Rel(repo, filepath.Join(filepath.Dir(p), m[2]))
			target = filepath.ToSlash(target)
			if strings.HasSuffix(m[2], "/") {
				target += "/"
			}
			for _, a := range anchors {
				if strings.HasPrefix(rel, a.dir+"/") || !strings.HasPrefix(target, a.dir+"/") {
					continue
				}
				if inside := strings.TrimPrefix(target, a.dir+"/"); !a.ok.MatchString(inside) {
					t.Errorf("%s links inside the %s anchor (%s): link its head card instead", rel, a.dir, m[2])
				}
			}
		}
		return nil
	})
}
