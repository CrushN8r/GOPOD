package wirepod_ttr

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var gopodMdLinkRE = regexp.MustCompile(`\]\(([^)#\s]+\.md)(#[^)]*)?\)`)

// TestDropInFolders: every folder in an anchor says on its head card whether it is required or a
// drop-in, and no card outside a drop-in folder links into it, its head card neither - taking it out
// breaks nothing (BROBOT_ASKS.md, the generated card index, lists every card).
func TestDropInFolders(t *testing.T) {
	root := gopodRepoRoot()
	var dropIns []string
	for _, a := range gopodDropInAnchors {
		entries, err := os.ReadDir(filepath.Join(root, a))
		if err != nil {
			t.Fatalf("anchor %s: %v", a, err)
		}
		for _, e := range entries {
			if !e.IsDir() || strings.HasPrefix(e.Name(), "zzz") || strings.HasPrefix(e.Name(), ".") {
				continue
			}
			dir := filepath.Join(root, a, e.Name())
			head := gopodFolderHead(dir)
			if head == "" {
				continue // not a card folder (pictures, sounds)
			}
			data, _ := os.ReadFile(head)
			m := gopodFolderFlagRE.FindSubmatch(data)
			if m == nil {
				t.Errorf("%s has no `- **folder:** required` or `- **folder:** drop-in` line", strings.TrimPrefix(head, root+"/"))
				continue
			}
			if string(m[1]) == "drop-in" {
				dropIns = append(dropIns, dir+string(filepath.Separator))
			}
		}
	}
	if len(dropIns) == 0 {
		return
	}
	filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if n := d.Name(); n == ".git" || n == ".claude" || strings.HasPrefix(n, "zzz") || n == "chipper_backups" || n == "node_modules" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(p, ".md") || filepath.Base(p) == "BROBOT_ASKS.md" { // the generated card index lists every card
			return nil
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return nil
		}
		for _, m := range gopodMdLinkRE.FindAllStringSubmatch(string(data), -1) {
			target := filepath.Clean(filepath.Join(filepath.Dir(p), m[1]))
			for _, in := range dropIns {
				if strings.HasPrefix(target, in) && !strings.HasPrefix(p, in) {
					t.Errorf("%s links into the drop-in %s (%s) - link its anchor's head card instead (the drop-ins are found from the folder)", strings.TrimPrefix(p, root+"/"), strings.TrimPrefix(strings.TrimSuffix(in, "/"), root+"/"), m[1])
				}
			}
		}
		return nil
	})
}
