// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_scriptures.go
package wirepod_ttr

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// gopodScripturesTests: the system tests (set at start - the test list itself runs system-check, which
// reads the Scrolls, so it's handed over after).
var gopodScripturesTests = func() []gopodSystemTest { return nil }

func init() { gopodScripturesTests = func() []gopodSystemTest { return gopodSystemTests } }

// gopodScripturesDir: the scriptures' own scrolls, one file each.
const gopodScripturesDir = "docs/system_scrolls"

// gopodScriptureFiles: every scroll GOPOD writes - the main scroll and each scripture's own file - by
// its path from the repo's root.
func gopodScriptureFiles() map[string]string {
	files := map[string]string{"docs/GOPOD_SYSTEM_SCROLLS.md": gopodScripturesPage()}
	all := append([]gopodScripture{gopodScripturesIntro()}, gopodScriptureList()...)
	for i, sc := range all {
		files[sc.File] = gopodScripturePage(all, i)
	}
	return files
}

// gopodScripturePage: one scripture's scroll - its title, its plain paragraphs (or its guide),
// its commandments, and the way on.
func gopodScripturePage(all []gopodScripture, i int) string {
	sc := all[i]
	var b strings.Builder
	w := func(lines ...string) {
		for _, l := range lines {
			b.WriteString(l + "\n")
		}
	}
	// the whole title is one word too ("scripture 3 edit words and settings"): its comma would
	// split it in two, each weaker than the title said whole
	words := []string{strings.Join(strings.Fields(strings.ReplaceAll(strings.ToLower(sc.Title), ",", " ")), " "), strings.ToLower(sc.Title)}
	for _, c := range sc.Commandments {
		if cmd, _, ok := strings.Cut(c, ","); ok {
			words = append(words, strings.TrimSpace(cmd))
		}
	}
	summary := sc.Guide // what the wide sweep reads: the scripture's guide, else its first tour line
	if summary == "" && len(sc.Tour) > 0 {
		summary = sc.Tour[0]
	}
	w("# "+sc.Title,
		"- **words:** "+strings.Join(words, ", "),
		"- **ask:** What's in "+sc.Title+"?",
		"- **summary:** "+sc.Title+": "+summary,
		"- **about:** written by GOPOD from the system window (system-menu.md) - system-scrolls writes it again; system-tour reads it from here",
		"---", "")
	numbered := func(title string, lines []string) {
		if len(lines) == 0 {
			return
		}
		w("## " + title)
		for n, l := range lines {
			w(strconv.Itoa(n+1) + ". " + l)
		}
		w("")
	}
	tour := sc.Tour
	if len(tour) == 0 && sc.Guide != "" {
		tour = []string{sc.Guide}
	}
	numbered("Tour", tour)
	numbered("Commandments", sc.Commandments)
	if sc.Next != "" {
		numbered("Next", []string{sc.Next})
	}
	nav := []string{"[GOPOD SYSTEM SCROLLS](../../GOPOD_SYSTEM_SCROLLS.md)"}
	if i > 0 {
		nav = append([]string{"[" + all[i-1].Title + "](../" + filepath.Base(filepath.Dir(all[i-1].File)) + "/README.md)"}, nav...)
	}
	if i+1 < len(all) {
		nav = append(nav, "["+all[i+1].Title+"](../"+filepath.Base(filepath.Dir(all[i+1].File))+"/README.md)")
	}
	w(strings.Join(nav, " · "))
	return b.String()
}

// gopodScripturesIntro: scripture 0, the intro - the opening and the window's intro (scriptures.intro_title;
// system_menu.intro).
func gopodScripturesIntro() gopodScripture {
	tw := gopodBrobotsSettings.Scriptures
	title := strings.NewReplacer("{n}", "0", "{title}", tw.IntroTitle).Replace(tw.Scripture)
	tour := []string{tw.Opening}
	if t := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(gopodBrobotsSettings.SystemMenu.Intro), tw.Opening)); t != "" {
		tour = append(tour, t)
	}
	return gopodScripture{Title: title, Tour: tour, File: gopodScriptureFileName(0, tw.IntroTitle)}
}

// gopodScriptureFileName: each scripture is its own folder, its scroll the folder's README.md -
// "Scripture 1, Restart and check" -> system_scrolls/scripture-01-restart-and-check/README.md.
func gopodScriptureFileName(n int, title string) string {
	var words []string
	for _, f := range strings.FieldsFunc(strings.ToLower(title), func(r rune) bool { return !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9') }) {
		words = append(words, f)
	}
	num := strconv.Itoa(n)
	if n < 10 {
		num = "0" + num
	}
	return gopodScripturesDir + "/scripture-" + num + "-" + strings.Join(words, "-") + "/README.md"
}

// gopodScripturesFirstSentence: a paragraph's first sentence, for the main scroll's list.
func gopodScripturesFirstSentence(p string) string {
	for i, r := range p {
		if (r == '.' || r == '?' || r == '!') && (i+1 == len(p) || p[i+1] == ' ') {
			return strings.TrimSpace(p[:i+1])
		}
	}
	return strings.TrimSpace(p)
}

// gopodScripturesPage: the scrolls, from the settings as they are now.
func gopodScripturesPage() string {
	var raw struct {
		SystemMenu struct {
			Intro  string `json:"intro"`
			Groups []struct {
				Title string `json:"title"`
				Guide string `json:"guide"`
				Next  string `json:"next"`
				Runs  bool   `json:"runs"`
				Items []struct {
					Cmd   string `json:"cmd"`
					About string `json:"about"`
				} `json:"items"`
			} `json:"groups"`
		} `json:"system_menu"`
	}
	data, _ := gopodSettingsFull()
	_ = json.Unmarshal(data, &raw)
	s := gopodBrobotsSettings
	var b strings.Builder
	w := func(lines ...string) {
		for _, l := range lines {
			b.WriteString(l + "\n")
		}
	}
	tw := s.Scriptures
	b.WriteString("# GOPOD SYSTEM SCROLLS\n" + gopodCardHead(tw.PageWords, strings.Join(tw.PageSummary, " | ")))
	w("> "+tw.Opening, "",
		"The master reference for GOPOD's system window: every scripture (the window's groups), every commandment (its",
		"commands), every test, every run. A fun take, not a religious one. GOPOD writes these scrolls itself from its",
		"running settings, so they always match the system as it grows - `system-check` says when they've fallen behind,",
		"`system-scrolls` writes them again; `system-tour` goes through them in the chat.", "")
	if t := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(raw.SystemMenu.Intro), tw.Opening)); t != "" {
		w("*"+t+"*", "")
	}
	w("## The Scriptures", "")
	for _, sc := range append([]gopodScripture{gopodScripturesIntro()}, gopodScriptureList()...) {
		about := ""
		if len(sc.Tour) > 0 {
			about = " - " + gopodScripturesFirstSentence(sc.Tour[0])
		}
		w("- [" + sc.Title + "](" + strings.TrimPrefix(sc.File, "docs/") + ")" + about)
	}
	w("")
	w("## The Commandments", "", "Every system commandment, as `system-help` gives it:", "", "```")
	for _, l := range strings.Split(strings.TrimSpace(gopodSystemHelp()), "\n") {
		w(strings.TrimRight(l, " "))
	}
	w("```", "", "## The Tests", "", "Each checks one thing, nothing said or moved (`system-test-<name>`; `system-test-all` runs the audit).", "",
		"| Test | What it checks |", "|---|---|")
	for _, t := range gopodScripturesTests() {
		w("| `" + t.name + "` | " + strings.ReplaceAll(t.about, "|", "/") + " |")
	}
	w("", "The audit's order: "+strings.Join(s.SystemTests.Audit, ", ")+".", "", "## The Runs", "",
		"One card per run (`game.runs`) - start it, stop it, its song.", "",
		"| Run | Start | Stop | Song |", "|---|---|---|---|")
	for _, r := range s.Game.Runs {
		song := r.Song
		if r.Pending {
			song += " - pending, not on the menu yet"
		}
		w("| " + r.Title + " | `" + r.Start + "` | `" + r.Stop + "` | " + song + " |")
	}
	var themes []string
	for k := range s.SystemMenu.Themes {
		themes = append(themes, k)
	}
	sort.Strings(themes)
	w("", "## The Looks", "", "The system window's looks (`system-menu-theme <name>`, then F5): "+strings.Join(themes, ", ")+".", "",
		"---", "", "GOPOD - [README](../README.md) · [asks](BROBOT_ASKS.md) · [the studio](ALIAS-PLAY-STUDIO.md)")
	return b.String()
}

func itoaScriptures(n int) string { return strconv.Itoa(n) }

// gopodScripture: one group of the system window, in the Scrolls' words.
type gopodScripture struct {
	Title, Guide, Next string
	Tour               []string // the tour's plain paragraphs (system_menu.groups[].tour)
	File               string   // its own scroll, from the repo's root (system_scrolls/scripture-01-.../README.md)
	Commandments       []string // "{cmd}, {about}"
}

// gopodMenuGroup: one of the system window's groups, as the settings hold it.
type gopodMenuGroup struct {
	Title string   `json:"title"`
	Guide string   `json:"guide"`
	Next  string   `json:"next"`
	Runs  bool     `json:"runs"`
	Tour  []string `json:"tour"`
	Items []struct {
		Cmd   string `json:"cmd"`
		About string `json:"about"`
	} `json:"items"`
}

// gopodSystemMenuGroups: the system window's groups (system_menu.groups, from system-menu.md).
func gopodSystemMenuGroups() []gopodMenuGroup {
	var raw struct {
		SystemMenu struct {
			Groups []gopodMenuGroup `json:"groups"`
		} `json:"system_menu"`
	}
	data, _ := gopodSettingsFull()
	_ = json.Unmarshal(data, &raw)
	return raw.SystemMenu.Groups
}

// gopodScriptureList: the system window's groups as scriptures (scriptures's words): "Scripture 1,
// Restart and check", each item "system-status, Wire-Pod, ...", its next line "Go to scripture 2".
func gopodScriptureList() []gopodScripture {
	tw := gopodBrobotsSettings.Scriptures
	var out []gopodScripture
	for i, g := range gopodSystemMenuGroups() {
		title := strings.TrimSpace(g.Title)
		if at := strings.Index(title, ". "); at >= 0 && at < 4 {
			title = strings.TrimSpace(title[at+2:])
		}
		sc := gopodScripture{Title: strings.NewReplacer("{n}", strconv.Itoa(i+1), "{title}", title).Replace(tw.Scripture), Guide: g.Guide, Tour: g.Tour, File: gopodScriptureFileName(i+1, title)}
		add := func(cmd, about string) {
			sc.Commandments = append(sc.Commandments, strings.NewReplacer("{cmd}", cmd, "{about}", about).Replace(tw.Commandment))
		}
		if g.Runs {
			for _, r := range gopodBrobotsSettings.Game.Runs {
				if !r.Pending {
					add(r.Start, r.MenuAbout)
				}
			}
		}
		for _, it := range g.Items {
			add(it.Cmd, it.About)
		}
		sc.Next = g.Next
		if tw.NextFrom != "" {
			sc.Next = strings.ReplaceAll(sc.Next, tw.NextFrom, tw.NextTo)
		}
		out = append(out, sc)
	}
	return out
}

// gopodScripturesBehind: a scroll doesn't match the system now (or an old one is left).
func gopodScripturesBehind() bool {
	files := gopodScriptureFiles()
	for rel, want := range files {
		data, err := os.ReadFile(filepath.Join(gopodRepoRoot(), rel))
		if err != nil || string(data) != want {
			return true
		}
	}
	return len(gopodScripturesStale(files)) > 0
}

// gopodScripturesStale: scripture scrolls left in system_scrolls/ that the system no longer has.
func gopodScripturesStale(files map[string]string) []string {
	var out []string
	flat, _ := filepath.Glob(filepath.Join(gopodRepoRoot(), gopodScripturesDir, "SCRIPTURE_*.md"))
	out = append(out, flat...) // the one-file scrolls
	dirs, _ := filepath.Glob(filepath.Join(gopodRepoRoot(), gopodScripturesDir, "scripture-*"))
	for _, d := range dirs {
		if _, ok := files[gopodScripturesDir+"/"+filepath.Base(d)+"/README.md"]; !ok {
			out = append(out, d)
		}
	}
	return out
}

// gopodWriteScriptures writes every scroll again (and drops the stale ones).
func gopodWriteScriptures() error {
	files := gopodScriptureFiles()
	for rel, data := range files {
		path := filepath.Join(gopodRepoRoot(), rel)
		if err := gopodMkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		if old, err := os.ReadFile(path); err == nil && string(old) == data {
			continue
		}
		if err := gopodWriteFileSafe(path, []byte(data)); err != nil {
			return err
		}
	}
	for _, f := range gopodScripturesStale(files) {
		os.RemoveAll(f)
	}
	return nil
}

// gopodSystemScriptures: system-scrolls - the scrolls written again.
func gopodSystemScriptures() string {
	if err := gopodWriteScriptures(); err != nil {
		return "system-scrolls: " + err.Error()
	}
	if err := gopodWriteReadmeCast(); err != nil {
		return "system-scrolls: " + err.Error()
	}
	return gopodSystemText("scriptures.the_gopod_scriptures_are_written")
}

// ## EOF
