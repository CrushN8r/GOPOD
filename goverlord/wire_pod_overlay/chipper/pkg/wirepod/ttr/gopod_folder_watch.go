package wirepod_ttr

import (
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/kercre123/wire-pod/chipper/pkg/logger"
)

// The guards' folder check: with each battery reading, the guards also look over the playing field
// (the topic-cluster folders and the repo's front-page cards). A card added, changed or removed:
// the game reads its cards again (system-reload's path), between replies, never during a run. A new
// card: Brobot 1's guard says so; a card with a format gap: he says what's off, once.

// gopodFolderSeen: each card's last size and time; nil until the first look (the baseline).
var gopodFolderSeen = struct {
	sync.Mutex
	files map[string]string
	gaps  map[string]bool
	ever  map[string]bool // every card seen since start: one moved out and back isn't new
}{gaps: map[string]bool{}, ever: map[string]bool{}}

// gopodFolderLook: every card on the playing field - path -> size and time. Template folders
// (named "_...") are skipped: they're copied from, never played.
func gopodFolderLook() map[string]string {
	out := map[string]string{}
	add := func(path string, info fs.FileInfo) {
		out[path] = info.ModTime().Format(time.RFC3339Nano) + " " + strconv.FormatInt(info.Size(), 10)
	}
	filepath.WalkDir(gopodTopicRoot(), func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() && strings.HasPrefix(d.Name(), "_") && d.Name() != "_always" {
			return filepath.SkipDir
		}
		if !d.IsDir() && strings.HasSuffix(d.Name(), gopodTopicExt) {
			if info, err := d.Info(); err == nil {
				add(path, info)
			}
		}
		return nil
	})
	if entries, err := os.ReadDir(gopodRepoRoot()); err == nil {
		for _, e := range entries {
			if !e.IsDir() && strings.HasSuffix(e.Name(), gopodTopicExt) {
				if info, err := e.Info(); err == nil {
					add(filepath.Join(gopodRepoRoot(), e.Name()), info)
				}
			}
		}
	}
	return out
}

// gopodFolderDiff: what changed between two looks - new cards, and every card added, changed or
// removed.
func gopodFolderDiff(was, now map[string]string) (added, changed []string) {
	for p, v := range now {
		old, ok := was[p]
		if !ok {
			added = append(added, p)
			changed = append(changed, p)
		} else if old != v {
			changed = append(changed, p)
		}
	}
	for p := range was {
		if _, ok := now[p]; !ok {
			changed = append(changed, p)
		}
	}
	sort.Strings(added)
	sort.Strings(changed)
	return added, changed
}

// gopodFolderFirstSeen: of the cards added, the ones never seen since start (a card moved out and
// back in isn't new); every card now on the field is seen. Called with gopodFolderSeen locked.
func gopodFolderFirstSeen(baseline bool, added []string, now map[string]string) []string {
	var fresh []string
	for _, p := range added {
		if !baseline && !gopodFolderSeen.ever[p] {
			fresh = append(fresh, p)
		}
	}
	for p := range now {
		gopodFolderSeen.ever[p] = true
	}
	return fresh
}

// gopodFolderCheck: one look, with the battery reading. The first look is the baseline.
func gopodFolderCheck() {
	now := gopodFolderLook()
	gopodFolderSeen.Lock()
	was := gopodFolderSeen.files
	gopodFolderSeen.files = now
	added, changed := gopodFolderDiff(was, now)
	added = gopodFolderFirstSeen(was == nil, added, now)
	gopodFolderSeen.Unlock()
	if was == nil {
		return
	}
	if len(changed) == 0 {
		return
	}
	go gopodFolderTakeIn(added, changed)
}

// gopodFolderTakeIn: the game reads its cards again, then the guard says what's new and any gap.
func gopodFolderTakeIn(added, changed []string) {
	for gopodReplyBusy() || gopodRunActive() {
		time.Sleep(2 * time.Second)
	}
	gopodChaptersReload()
	root := gopodRepoRoot()
	rel := func(p string) string {
		if r, err := filepath.Rel(root, p); err == nil {
			return r
		}
		return p
	}
	logger.Println("GOPOD_FOLDER_WATCH read again: " + strconv.Itoa(len(changed)) + " card(s) changed")
	bw := gopodBrobotsSettings.BatteryWatch
	var lines []string
	if len(added) > 0 && bw.FolderNew != "" {
		folders := map[string]bool{}
		var names []string
		for _, p := range added {
			f := filepath.Base(filepath.Dir(p))
			if !folders[f] {
				folders[f] = true
				names = append(names, f)
			}
		}
		lines = append(lines, strings.NewReplacer("{cards}", strconv.Itoa(len(added)), "{folder}", strings.Join(names, ", ")).Replace(bw.FolderNew))
	}
	if bw.FolderGap != "" {
		mine := map[string]bool{}
		for _, p := range changed {
			mine[rel(p)] = true
		}
		for _, prob := range gopodCardFormatProblems(root) {
			file, gap, _ := strings.Cut(prob, ": ")
			gopodFolderSeen.Lock()
			said := gopodFolderSeen.gaps[prob]
			gopodFolderSeen.gaps[prob] = true
			gopodFolderSeen.Unlock()
			if mine[file] && !said {
				lines = append(lines, strings.NewReplacer("{card}", filepath.Base(file), "{gap}", gap).Replace(bw.FolderGap))
			}
		}
	}
	guard := bw.Guards["Brobot 1"]
	for _, line := range lines {
		logger.Println("GOPOD_FOLDER_WATCH " + guard + ": " + line)
	}
	if guard == "" || len(lines) == 0 || GopodRobotsOff() {
		return
	}
	defer gopodBatterySafeSpot()()
	for _, line := range lines {
		gopodReporterSay(guard, line, true, true)
	}
}
