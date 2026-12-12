// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_playable.go
package wirepod_ttr

import (
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// The GOPOD repo is one topic-cluster, root to leaf: every .md file is a card (a "# label", head
// lines only - what gopodTopicHeadKV reads - then "---", then its content) and every folder has a
// head card (topic_clusters.head_cards: a README.md, a chapter's chapter.md, a song's story.md). The game format on purpose, top to bottom.

// gopodCardHead: a page GOPOD writes itself starts as a card - its head lines, then "---" (after its
// "# label" line).
func gopodCardHead(words, summary string) string {
	var b strings.Builder
	b.WriteString("\n")
	if w := strings.TrimSpace(words); w != "" {
		b.WriteString("- **words:** " + w + "\n")
	}
	if s := strings.TrimSpace(summary); s != "" {
		b.WriteString("- **summary:** " + s + "\n")
	}
	b.WriteString("\n---\n\n")
	return b.String()
}

// gopodIsHeadCard: the file is a folder's head card (topic_clusters.head_cards) - the folder's
// pamphlet, not one of its cards.
// (gopodHeadCards: set as the settings load, before the chapters are read.)
var gopodHeadCards []string

func gopodIsHeadCard(name string) bool {
	for _, h := range gopodHeadCards {
		if strings.EqualFold(strings.TrimSpace(h), name) {
			return true
		}
	}
	return false
}

// gopodHeadCardName: a folder's pamphlet - the first of topic_clusters.head_cards (README.md).
func gopodHeadCardName() string {
	if len(gopodHeadCards) == 0 {
		return ""
	}
	return strings.TrimSpace(gopodHeadCards[0])
}

// gopodPlayableHeadLine: a head line is marked and keyed - "- **key:** value", "**key:** value",
// "- key: value"; a bold opener ("**Two robots.** ...") is prose.
var gopodPlayableHeadLine = regexp.MustCompile(`^([-*] +)?(\*\*[^*]+:\*\*|\*\*[^*]+\*\*:|[^*#:\s][^*#:]*:)`)

// gopodPlayableCard: the file is a card - its label, head lines only, then "---".
func gopodPlayableCard(path string) bool {
	data, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	lines := strings.Split(string(data), "\n")
	i := 0
	for i < len(lines) && strings.TrimSpace(lines[i]) == "" {
		i++
	}
	if i >= len(lines) || !strings.HasPrefix(lines[i], "# ") {
		return false
	}
	head := false
	for _, l := range lines[i+1:] {
		t := strings.TrimSpace(l)
		switch {
		case t == "---":
			return head
		case t == "":
			continue
		}
		if k, _, ok := gopodTopicHeadKV(t); !ok || !gopodPlayableHeadLine.MatchString(t) || k == "label" {
			return false // prose (or a second label) before "---"
		}
		head = true
	}
	return false
}

// gopodPlayableGaps: the repo's .md files that aren't cards, and its folders with no head card
// (the tracked files, git ls-files).
func gopodPlayableGaps(root string) (cards, folders []string) {
	out, err := gopodAsOperator(exec.Command("git", "-C", root, "ls-files", "--cached", "--others", "--exclude-standard")).Output()
	if err != nil {
		return nil, nil
	}
	inFolder := map[string][]string{}
	for _, f := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if f == "" {
			continue
		}
		dir := filepath.Dir(f)
		inFolder[dir] = append(inFolder[dir], filepath.Base(f))
		if strings.HasSuffix(f, ".md") && !gopodPlayableCard(filepath.Join(root, f)) {
			cards = append(cards, f)
		}
	}
	for dir, names := range inFolder {
		found := false
		for _, n := range names {
			if gopodIsHeadCard(n) && gopodPlayableCard(filepath.Join(root, dir, n)) {
				found = true
				break
			}
		}
		if !found {
			folders = append(folders, dir)
		}
	}
	sort.Strings(cards)
	sort.Strings(folders)
	return cards, folders
}

// gopodCardFormatProblems: the topic-cluster format inside the repo's cards (git ls-files) - each
// card has a summary (what the wide sweep reads), and its say N and ask N lines point at numbered
// points it has (the deep drill). One line per problem: "path: what".
func gopodCardFormatProblems(root string) []string {
	out, err := gopodAsOperator(exec.Command("git", "-C", root, "ls-files", "--cached", "--others", "--exclude-standard", "*.md")).Output()
	if err != nil {
		return nil
	}
	var probs []string
	for _, f := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if f == "" {
			continue
		}
		data, err := os.ReadFile(filepath.Join(root, f))
		if err != nil {
			continue
		}
		head, body, _ := strings.Cut(string(data), "\n---\n")
		summary, lastSay, lastAsk := false, 0, 0
		for _, l := range strings.Split(head, "\n") {
			k, v, ok := gopodTopicHeadKV(strings.TrimSpace(l))
			if !ok {
				continue
			}
			var n int
			switch {
			case k == "summary" && strings.TrimSpace(v) != "":
				summary = true
			case strings.HasPrefix(k, "say ") && gopodAtoi(strings.TrimPrefix(k, "say "), &n) && n > lastSay:
				lastSay = n
			case strings.HasPrefix(k, "ask ") && gopodAtoi(strings.TrimPrefix(k, "ask "), &n) && n > lastAsk:
				lastAsk = n
			}
		}
		_, pts := gopodSplitPoints(body)
		points := len(pts)
		if points == 0 {
			points = 1 // a card with no numbered points is one point (gopodPackPointCounts)
		}
		if !summary {
			probs = append(probs, f+": no summary")
		}
		if lastSay > points {
			probs = append(probs, fmt.Sprintf("%s: say %d, %d points", f, lastSay, points))
		}
		if lastAsk > points {
			probs = append(probs, fmt.Sprintf("%s: ask %d, %d points", f, lastAsk, points))
		}
	}
	sort.Strings(probs)
	return probs
}

func gopodAtoi(s string, n *int) bool {
	v, err := strconv.Atoi(strings.TrimSpace(s))
	*n = v
	return err == nil
}

// gopodFoldersHolding: every folder whose head card says it holds what ("- **holds:** game") - a
// folder says what it is, so the code never names one and a folder shuffle needs no code change.
// Read again after a minute (cards change live).
func gopodFoldersHolding(what string) []string {
	gopodHoldsCache.Lock()
	defer gopodHoldsCache.Unlock()
	if gopodHoldsCache.by == nil || time.Since(gopodHoldsCache.at) > time.Minute {
		by := map[string][]string{}
		head := gopodHeadCardName()
		var heads []string
		_ = filepath.WalkDir(gopodRepoRoot(), func(f string, d fs.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if d.IsDir() && (strings.HasPrefix(d.Name(), ".") || d.Name() == "node_modules") {
				return fs.SkipDir // git, the worktrees, the page's packages: never the playing field
			}
			if !d.IsDir() && head != "" && d.Name() == head {
				heads = append(heads, f)
			}
			return nil
		})
		sort.Strings(heads)
		for _, f := range heads {
			data, err := os.ReadFile(f)
			if err != nil {
				continue
			}
			for _, line := range strings.Split(string(data), "\n") {
				t := strings.TrimSpace(line)
				if t == "---" {
					break
				}
				if k, v, ok := gopodTopicHeadKV(t); ok && k == "holds" {
					for _, h := range strings.Split(v, ",") {
						if h = strings.ToLower(strings.TrimSpace(h)); h != "" {
							by[h] = append(by[h], filepath.Dir(f))
						}
					}
				}
			}
		}
		gopodHoldsCache.by, gopodHoldsCache.at = by, time.Now()
	}
	return gopodHoldsCache.by[strings.ToLower(strings.TrimSpace(what))]
}

var gopodHoldsCache = struct {
	sync.Mutex
	at time.Time
	by map[string][]string
}{}

// gopodInFolderHolding: path sits in (or under) a folder whose head card holds what.
func gopodInFolderHolding(path, what string) bool {
	p := filepath.ToSlash(filepath.Clean(path))
	for _, d := range gopodFoldersHolding(what) {
		if strings.HasPrefix(p, filepath.ToSlash(filepath.Clean(d))+"/") {
			return true
		}
	}
	return false
}

// ## EOF
