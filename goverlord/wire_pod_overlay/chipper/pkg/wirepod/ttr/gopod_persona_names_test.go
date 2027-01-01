package wirepod_ttr

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// a persona card and its labels: the card is the name's one home
type gopodNamesCard struct {
	path, key, id, name, nickname string
}

// gopodNamesCards: every persona card with a numpad key, its name (title) and nickname.
func gopodNamesCards() []gopodNamesCard {
	root := filepath.Join(gopodChipperRoot(), "gopod_probes", "topic_clusters", "personas")
	byFile := map[string]string{}
	for _, who := range gopodPersonaProfileHosts(gopodBrobotsSettings) {
		if f := gopodPersonaProfileFile(who); f != "" {
			byFile[filepath.Clean(f)] = who
		}
	}
	var out []gopodNamesCard
	filepath.Walk(root, func(p string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || !strings.HasSuffix(p, ".md") {
			return nil
		}
		data, _ := os.ReadFile(p)
		c := gopodNamesCard{path: filepath.Clean(p), id: byFile[filepath.Clean(p)]}
		c.name = gopodNameFromFile(p) // the file is the name
		for _, line := range strings.Split(string(data), "\n") {
			switch {
			case strings.HasPrefix(line, "- key: "):
				c.key = strings.TrimSpace(line[7:])
			case strings.HasPrefix(line, "- nickname: "):
				c.nickname = strings.TrimSpace(line[12:])
			}
		}
		if c.key != "" && c.name != "" {
			out = append(out, c)
		}
		return nil
	})
	sort.Slice(out, func(i, j int) bool { return out[i].key < out[j].key })
	return out
}

// gopodNamesFiles: the repo's text files a name could be copied into - not archives, locks, tests,
// generated pages or private local notes, and not what git leaves out (session recordings, run logs).
func gopodNamesFiles() map[string]string {
	out := map[string]string{}
	root := gopodRepoRoot()
	left := map[string]bool{} // what git leaves out here: the folder's own files, not the repo's
	if list, err := exec.Command("git", "-C", root, "ls-files", "--others", "--ignored", "--exclude-standard", "--directory").Output(); err == nil {
		for _, l := range strings.Split(string(list), "\n") {
			if l = strings.TrimSuffix(strings.TrimSpace(l), "/"); l != "" {
				left[filepath.Join(root, l)] = true
			}
		}
	}
	filepath.Walk(root, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if left[p] {
			if info.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		base := info.Name()
		if info.IsDir() {
			if base == ".git" || base == ".claude" || base == "node_modules" || base == "chipper_backups" || base == "locks" || strings.HasPrefix(base, "zzz") {
				return filepath.SkipDir
			}
			return nil
		}
		switch filepath.Ext(base) {
		case ".md", ".json", ".go", ".py", ".sh", ".js", ".html", ".txt", ".css":
		default:
			return nil
		}
		if strings.HasSuffix(base, "_test.go") || strings.HasSuffix(base, ".local.md") || base == "BROBOT_ASKS.md" {
			return nil
		}
		if data, err := os.ReadFile(p); err == nil {
			out[filepath.Clean(p)] = string(data)
		}
		return nil
	})
	return out
}

// gopodNameCopies: for each persona card, the files outside it that write its name, and its nickname.
// "Brobot 1" / "Brobot 2" are the call name in every question, not a copy.
func gopodNameCopies() (cards []gopodNamesCard, names, nicknames map[string][]string) {
	cards = gopodNamesCards()
	files := gopodNamesFiles()
	names, nicknames = map[string][]string{}, map[string][]string{}
	// a name in any case or with a hyphen for a space ("git repo", "intel-404-pnfh"); a nickname as
	// written, or in the old all-caps form ("Chammy", "CHAMMY") - not the everyday word ("switch")
	word := func(w string) string { return `(^|[^A-Za-z0-9])` + w + `($|[^A-Za-z0-9])` }
	for p, text := range files {
		files[p] = gopodPersonaPointerRE.ReplaceAllString(text, " ") // a pointer isn't a copy
	}
	for _, c := range cards {
		nameRE := regexp.MustCompile(`(?i)` + word(strings.Join(strings.FieldsFunc(regexp.QuoteMeta(c.name), func(r rune) bool { return r == ' ' || r == '-' }), `[ -]`)))
		if !strings.ContainsAny(c.name, " -") { // one word ("Goverlord"): as written or all caps, not the folder "goverlord/"
			nameRE = regexp.MustCompile(word(`(?:` + regexp.QuoteMeta(c.name) + `|` + regexp.QuoteMeta(strings.ToUpper(c.name)) + `)`))
		}
		nickRE := regexp.MustCompile(word(`(?:` + regexp.QuoteMeta(c.nickname) + `|` + regexp.QuoteMeta(strings.ToUpper(c.nickname)) + `)`))
		for p, text := range files {
			if p == c.path {
				continue
			}
			if !strings.HasPrefix(c.name, "Brobot ") && nameRE.MatchString(text) {
				names[c.key] = append(names[c.key], p)
			}
			if c.nickname != "" && !strings.EqualFold(c.nickname, c.name) && nickRE.MatchString(text) {
				nicknames[c.key] = append(nicknames[c.key], p)
			}
		}
		sort.Strings(names[c.key])
		sort.Strings(nicknames[c.key])
	}
	return cards, names, nicknames
}

// TestPersonaNamesOneHome: a persona's name and nickname live on its card (game_rules/persona-names.md);
// everywhere else points at it ({KP9 CAMEO}). The copies left may only come down
// (locks/persona_names_soft_lock.json); GOPOD_RELOCK=1 sets the new count. GOPOD_NAMES_OUT=<file>
// writes where each copy is.
func TestPersonaNamesOneHome(t *testing.T) {
	cards, names, nicknames := gopodNameCopies()
	if len(cards) < 10 {
		t.Fatalf("only %d persona cards with a key found", len(cards))
	}
	n, k := 0, 0
	var report []string
	rel := func(ps []string) string {
		var r []string
		for _, p := range ps {
			x, _ := filepath.Rel(gopodRepoRoot(), p)
			r = append(r, x)
		}
		return strings.Join(r, "\n    ")
	}
	for _, c := range cards {
		n += len(names[c.key])
		k += len(nicknames[c.key])
		t.Logf("PERSONA_NAMES %s %s: name %q in %d files, nickname %q in %d", c.key, c.id, c.name, len(names[c.key]), c.nickname, len(nicknames[c.key]))
		report = append(report, fmt.Sprintf("## %s %s - %s (%s)\n\nname in:\n    %s\n\nnickname in:\n    %s\n", c.key, c.id, c.name, c.nickname, rel(names[c.key]), rel(nicknames[c.key])))
	}
	if out := os.Getenv("GOPOD_NAMES_OUT"); out != "" {
		os.WriteFile(out, []byte(strings.Join(report, "\n")), 0o644)
	}
	path := filepath.Join(gopodChipperRoot(), "gopod_probes", "locks", "persona_names_soft_lock.json")
	if os.Getenv("GOPOD_RELOCK") == "1" {
		data, _ := json.MarshalIndent(map[string]int{"names": n, "nicknames": k}, "", "  ")
		if err := os.WriteFile(path, append(data, '\n'), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	var lock struct{ Names, Nicknames int }
	data, err := os.ReadFile(path)
	if err != nil || json.Unmarshal(data, &lock) != nil {
		t.Fatalf("no persona names lock (%v) - GOPOD_RELOCK=1 makes it", err)
	}
	if n > lock.Names || k > lock.Nicknames {
		t.Errorf("SOFT-LOCKED: persona names copied outside their cards: names in %d files (lock %d), nicknames in %d (lock %d) - point at the persona instead ({KP9 CAMEO}, {KP9 CAMEO.nickname}); GOPOD_NAMES_OUT=<file> lists where", n, lock.Names, k, lock.Nicknames)
	}
}

// TestPersonaPointersResolve: every pointer in the repo names a real persona on its own key.
func TestPersonaPointersResolve(t *testing.T) {
	hps := gopodBrobotsSettings.HostPersonas
	for p, text := range gopodNamesFiles() {
		for _, m := range gopodPersonaPointerRE.FindAllStringSubmatch(text, -1) {
			if _, ok := hps[m[2]]; !ok || !gopodPersonaPointerKeyOK(m[1], m[2]) {
				t.Errorf("%s: %s - no persona %s on %s", p, m[0], m[2], m[1])
			}
		}
	}
}

// TestPersonaPointerFill: {KP9 CAMEO} is her name, .nickname her nickname; a wrong key stays as written.
func TestPersonaPointerFill(t *testing.T) {
	hps := gopodBrobotsSettings.HostPersonas
	c, ok := hps["CAMEO"]
	if !ok {
		t.Skip("no CAMEO persona")
	}
	if got := gopodNameVarsFill("I'm {KP9 CAMEO}, {KP9 CAMEO.nickname} to friends.", hps); got != "I'm "+c.Name+", "+c.Nickname+" to friends." {
		t.Errorf("pointer fill: %q", got)
	}
	if g, ok := hps["GIT REPO"]; ok {
		if got := gopodNameVarsFill("{KP3 GIT REPO.nickname}", hps); got != g.Nickname {
			t.Errorf("a short ID with a space: %q", got)
		}
	}
	if got := gopodNameVarsFill("{KP1 CAMEO}", hps); got != "{KP1 CAMEO}" {
		t.Errorf("a pointer on the wrong key stays as written, got %q", got)
	}
}
