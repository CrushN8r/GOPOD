// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_repo_files_test.go
package wirepod_ttr

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestRepoListedWithoutGit: a packaged core has no git - the repo's files come from the package's
// own list (.gopod_files), "*.md" kept to the cards; with neither, nothing.
func TestRepoListedWithoutGit(t *testing.T) {
	dir := t.TempDir()
	if _, err := gopodRepoListed(dir); err == nil {
		t.Error("no git and no list: want an error")
	}
	os.WriteFile(filepath.Join(dir, gopodRepoFilesList), []byte("README.md\ngoverlord/a.md\ngoverlord/b.json\n"), 0o644)
	all, err := gopodRepoListed(dir)
	if err != nil || strings.Join(all, ",") != "README.md,goverlord/a.md,goverlord/b.json" {
		t.Errorf("the package's list: %v %v", all, err)
	}
	md, _ := gopodRepoListed(dir, "--cached", "--others", "--exclude-standard", "*.md")
	if strings.Join(md, ",") != "README.md,goverlord/a.md" {
		t.Errorf("the cards only: %v", md)
	}
}

// ## EOF
