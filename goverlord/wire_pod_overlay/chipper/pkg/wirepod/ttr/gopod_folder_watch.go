package wirepod_ttr

import (
	"io/fs"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/kercre123/wire-pod/chipper/pkg/logger"
)

// The guards' folder check: every battery_watch.folder_seconds, robots or no robots, the guards look
// over every card in the repo. A card or a whole folder added, changed or removed: once two looks in
// a row are the same (a copy or a pull has finished), the game reads its cards again (system-reload's
// path), between replies, never during a run. A new topic card: Brobot 1's guard says so; a format
// gap: he says what's off, once; cards that don't read: he says the last good ones stay.

// gopodFolderSeen: each card's last size and time; nil until the first look (the baseline).
var gopodFolderSeen = struct {
	sync.Mutex
	files map[string]string // what the game has read
	last  map[string]string // the look before this one
	gaps  map[string]bool
	ever  map[string]bool // every card seen since start: one moved out and back isn't new
}{gaps: map[string]bool{}, ever: map[string]bool{}}

// gopodFolderLook: every card in the repo - path -> size and time. Template folders (named "_..."),
// private files (z*, *.local.md) and what a run writes are skipped: never played.
func gopodFolderLook() map[string]string {
	out := map[string]string{}
	root := gopodRepoRoot()
	_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil // gone while we looked
		}
		name := d.Name()
		if d.IsDir() {
			if path != root && (strings.HasPrefix(name, ".") || (strings.HasPrefix(name, "_") && name != "_always") || name == "node_modules" || name == "runs" || name == "locks" || name == "chipper_backups") {
				return fs.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(name, gopodTopicExt) || strings.HasPrefix(name, "z") || strings.HasSuffix(name, ".local.md") {
			return nil
		}
		if info, err := d.Info(); err == nil {
			out[path] = info.ModTime().Format(time.RFC3339Nano) + " " + strconv.FormatInt(info.Size(), 10)
		}
		return nil
	})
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

func init() {
	if !gopodIsTestRun() {
		go gopodFolderWatch()
	}
}

func gopodFolderWatch() {
	for {
		every := gopodSecondsToDuration(gopodBrobotsSettings.BatteryWatch.FolderSeconds)
		if every <= 0 {
			every = 3 * time.Second
		}
		time.Sleep(every)
		if added, changed := gopodFolderCheck(gopodFolderLook()); len(changed) > 0 {
			gopodFolderTakeIn(added, changed)
		}
	}
}

// gopodFolderCheck: what to take in from this look; none while the folders are still changing. The
// first look is the baseline.
func gopodFolderCheck(now map[string]string) (added, changed []string) {
	gopodFolderSeen.Lock()
	defer gopodFolderSeen.Unlock()
	if gopodFolderSeen.files == nil {
		gopodFolderSeen.files, gopodFolderSeen.last = now, now
		gopodFolderFirstSeen(true, nil, now)
		return nil, nil
	}
	_, moving := gopodFolderDiff(gopodFolderSeen.last, now)
	gopodFolderSeen.last = now
	if len(moving) > 0 {
		return nil, nil // still being copied, pulled or written: wait for it to settle
	}
	added, changed = gopodFolderDiff(gopodFolderSeen.files, now)
	gopodFolderSeen.files = now
	return gopodFolderFirstSeen(false, added, now), changed
}

// gopodFolderKeptLine: the guard's words when the cards don't read (battery_watch.folder_kept).
func gopodFolderKeptLine(err error) string {
	return strings.ReplaceAll(gopodBrobotsSettings.BatteryWatch.FolderKept, "{gap}", err.Error())
}

// gopodFolderSay: Brobot 1's guard says lines, his Brobot's reply never cut.
func gopodFolderSay(lines []string) {
	guard := gopodBrobotsSettings.BatteryWatch.Guards["Brobot 1"]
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

// gopodFolderTakeIn: the game reads its cards again, then the guard says what's new and any gap.
func gopodFolderTakeIn(added, changed []string) {
	for gopodReplyBusy() || gopodRunActive() {
		time.Sleep(2 * time.Second)
	}
	if err := gopodChaptersReload(); err != nil {
		gopodFolderSay([]string{gopodFolderKeptLine(err)})
		return
	}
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
		n := 0
		for _, p := range added {
			if !strings.HasPrefix(p, gopodTopicRoot()+string(filepath.Separator)) {
				continue // a page, not a topic card: read again, not announced
			}
			n++
			f := filepath.Base(filepath.Dir(p))
			if !folders[f] {
				folders[f] = true
				names = append(names, f)
			}
		}
		if n > 0 {
			lines = append(lines, strings.NewReplacer("{cards}", strconv.Itoa(n), "{folder}", strings.Join(names, ", ")).Replace(bw.FolderNew))
		}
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
	gopodFolderSay(lines)
}

// ## EOF
