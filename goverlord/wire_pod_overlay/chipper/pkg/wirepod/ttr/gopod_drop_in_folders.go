package wirepod_ttr

import (
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
)

// Drop-in folders (company/ops_manual/game_rules/drop-in-folders.md): the anchors are the places a
// folder drops in or out, found from what's there; every folder in one says on its head card whether
// it is required or a drop-in.
var gopodDropInAnchors = []string{
	"goverlord/wire_pod_overlay/chipper/gopod_probes/topic_clusters/company/ops_manual/4_go_for_it",
	"goverlord/runtime/songs",
	"docs/alias_play_studio",
}

var gopodFolderFlagRE = regexp.MustCompile(`(?m)^- \*\*folder:\*\* (required|drop-in)\s*$`)

// gopodFolderHead: a folder's head card - a chapter's chapter.md, a song's story.md, else its
// README.md; "" for a folder with none (pictures, sounds).
func gopodFolderHead(dir string) string {
	for _, name := range []string{"chapter.md", "story.md", "README.md"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err == nil {
			return filepath.Join(dir, name)
		}
	}
	return ""
}

// gopodAnchorFolders: each card folder in the anchors (repo-relative, slashes) and its flag ("" when
// its head card has none).
func gopodAnchorFolders(root string) map[string]string {
	out := map[string]string{}
	for _, a := range gopodDropInAnchors {
		entries, err := os.ReadDir(filepath.Join(root, a))
		if err != nil {
			continue
		}
		for _, e := range entries {
			if !e.IsDir() || strings.HasPrefix(e.Name(), "zzz") || strings.HasPrefix(e.Name(), ".") {
				continue
			}
			head := gopodFolderHead(filepath.Join(root, a, e.Name()))
			if head == "" {
				continue
			}
			flag := ""
			if data, err := os.ReadFile(head); err == nil {
				if m := gopodFolderFlagRE.FindSubmatch(data); m != nil {
					flag = string(m[1])
				}
			}
			out[path.Join(a, e.Name())] = flag
		}
	}
	return out
}

// gopodDropInReached: a drop-in's own cards, reached by its anchor finding it - its head card, its
// README.md and its own folders' - for the walk that reaches every folder link by link
// (gopod_source_check.go).
func gopodDropInReached(root string) []string {
	var out []string
	for dir, flag := range gopodAnchorFolders(root) {
		if flag != "drop-in" {
			continue
		}
		if head := gopodFolderHead(filepath.Join(root, dir)); head != "" {
			out = append(out, path.Join(dir, filepath.Base(head)))
		}
		out = append(out, path.Join(dir, "README.md"))
		if entries, err := os.ReadDir(filepath.Join(root, dir)); err == nil { // its own folders: a song's head card is its score, it links none
			for _, e := range entries {
				if e.IsDir() {
					out = append(out, path.Join(dir, e.Name(), "README.md"))
				}
			}
		}
	}
	return out
}
