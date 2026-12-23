package wirepod_ttr

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestBlocksPageNamesOnce: the blocks page's scripts share one page - a name made at the top of two
// of them stops the second one, and the page comes up empty.
func TestBlocksPageNamesOnce(t *testing.T) {
	dir := filepath.Join(gopodChipperRoot(), "webroot", "gopod_blocks")
	page, err := os.ReadFile(filepath.Join(dir, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	top := regexp.MustCompile(`(?m)^(?:const|let|class|function)\s+([A-Za-z_$][A-Za-z0-9_$]*)`)
	seen := map[string]string{}
	for _, m := range regexp.MustCompile(`<script src="([^"/]+\.js)"`).FindAllStringSubmatch(string(page), -1) {
		src, err := os.ReadFile(filepath.Join(dir, m[1]))
		if err != nil {
			continue // made when asked (repo.js, personas.js)
		}
		for _, n := range top.FindAllStringSubmatch(string(src), -1) {
			if other, ok := seen[n[1]]; ok && other != m[1] {
				t.Errorf("%s is made in both %s and %s", n[1], other, m[1])
			}
			seen[n[1]] = m[1]
		}
	}
	if len(seen) == 0 || !strings.Contains(string(page), "page.js") {
		t.Fatal("no page scripts read")
	}
}
