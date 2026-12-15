// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_repo_files.go
package wirepod_ttr

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// gopodRepoFilesList: the repo's own file list, written by a package build that has no git (the
// Docker core: build_core.sh), one path a line, relative to the repo root.
const gopodRepoFilesList = ".gopod_files"

// gopodRepoListed: the repo's files, relative to root - git ls-files with args; with no git there
// (a packaged core), the package's own list (gopodRepoFilesList), "*.md" kept to the cards.
func gopodRepoListed(root string, args ...string) ([]string, error) {
	out, err := gopodAsOperator(exec.Command("git", append([]string{"-C", root, "ls-files"}, args...)...)).Output()
	if err != nil {
		data, ferr := os.ReadFile(filepath.Join(root, gopodRepoFilesList))
		if ferr != nil {
			return nil, err
		}
		out, err = data, nil
	}
	mdOnly := len(args) > 0 && args[len(args)-1] == "*.md"
	var files []string
	for _, f := range strings.FieldsFunc(string(out), func(r rune) bool { return r == '\n' || r == 0 }) {
		if f = strings.TrimSpace(f); f != "" && (!mdOnly || strings.HasSuffix(f, ".md")) {
			files = append(files, f)
		}
	}
	return files, nil
}

// ## EOF
