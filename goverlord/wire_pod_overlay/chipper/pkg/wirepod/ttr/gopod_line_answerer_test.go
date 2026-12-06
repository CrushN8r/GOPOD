// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_line_answerer_test.go
package wirepod_ttr

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The comm check's "Next up, DOC!" (KP1) was answered by Brobot 1 as himself: per-body marks
// (called, dial at 0%) outlived their lines and crossed. A line now carries who it's for, from its
// bubble to its answer, and nothing else decides.
func TestLineOwnsItsAnswerer(t *testing.T) {
	b1 := gopodBrobot1ESN
	if got := gopodLineAddressee(b1, "", "Next up, DOC! Introduce yourself to the group chat."); got != "DOC" {
		t.Errorf("a line naming DOC is for %q, want DOC", got)
	}
	if got := gopodLineAddressee(b1, "", "weather in cleveland ohio usa"); got != "Brobot 1" {
		t.Errorf("a line naming nobody is for %q, want Brobot 1 (the default persona)", got)
	}
	if got := gopodLineAddressee(b1, "Brobot 1", "Hey DOC, weather"); got != "Brobot 1" {
		t.Errorf("a key's persona: %q, want Brobot 1", got)
	}

	// Brobot 1 answering a line to both, as himself; DOC's line comes while it's still going.
	all := gopodAnswerAs(b1, "Brobot 1")
	gopodLineAs.Store(gopodLineKey(b1, "Next up, DOC!"), gopodLineAddressee(b1, "DOC", "Next up, DOC!"))
	doc := gopodAnswerAs(b1, gopodLineTake(b1, "Next up, DOC!"))
	all() // the earlier answer ends first
	if got := gopodAnswerer("Brobot 1"); got != "DOC" {
		t.Errorf("DOC's answer, after another answer on his body ended: %q, want DOC", got)
	}
	if !strings.HasPrefix(gopodNoticeTitle(b1), "DOC") {
		t.Errorf("DOC's brain bubble title: %q", gopodNoticeTitle(b1))
	}
	doc()
	if got := gopodAnswerer("Brobot 1"); got != "Brobot 1" {
		t.Errorf("after DOC's answer: %q, want Brobot 1 - nothing kept", got)
	}
	if _, left := gopodLineAs.Load(gopodLineKey(b1, "Next up, DOC!")); left {
		t.Error("a line's persona left waiting after its answer took it")
	}

	// a line to both: each Brobot as himself, whatever the line names
	b2 := gopodBrobot2ESN
	gopodLineAs.Store(gopodLineKey(b2, "PIP, weather"), gopodLineAddressee(b2, "Brobot 2", "PIP, weather"))
	end := gopodAnswerAs(b2, gopodLineTake(b2, "PIP, weather"))
	if got := gopodAnswerer("Brobot 2"); got != "Brobot 2" {
		t.Errorf("a line to both, Brobot 2's answer: %q, want Brobot 2", got)
	}
	end()
	if got := gopodAnswerer("PIP"); got != "PIP" {
		t.Errorf("a persona's own name: %q", got)
	}
}

// Brobot 2's first weather answer showed no brain bubble: his quick "Got it!" came before his
// notice's lines were in, and setting the lines wiped it. The notice starts at the answer's start;
// setting its lines keeps a "Got it!" already said.
func TestQuickGotItKeepsTheBrainBubble(t *testing.T) {
	esn := gopodBrobot2ESN
	gopodNoticeBegin(esn)
	gopodNotice.Lock()
	gopodNotice.gotIt[esn] = true // "Got it!" said
	gopodNotice.Unlock()
	gopodNoticeSet(esn, "weather in cleveland ohio usa", map[string][]string{"points": {"a point"}})
	gopodNotice.Lock()
	got := gopodNotice.gotIt[esn]
	gopodNotice.Unlock()
	if !got {
		t.Error("setting the notice's lines wiped the \"Got it!\" already said")
	}
	gopodNoticeBegin(esn)
	gopodNotice.Lock()
	defer gopodNotice.Unlock()
	if gopodNotice.gotIt[esn] || gopodNotice.ready[esn] || len(gopodNotice.lines[esn]) > 0 {
		t.Error("a new answer's notice doesn't start empty")
	}
}

// no per-body persona mark comes back: who answers is the line's, never a flag kept on a body.
func TestNoPerBodyPersonaMarks(t *testing.T) {
	root := os.Getenv("GOPOD_OVERLAY_CHIPPER")
	if root == "" {
		t.Skip("GOPOD_OVERLAY_CHIPPER not set")
	}
	files, _ := filepath.Glob(filepath.Join(root, "pkg/wirepod/ttr", "*.go"))
	if len(files) == 0 {
		t.Fatal("no source found under " + root)
	}
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		src, _ := os.ReadFile(f)
		for _, gone := range []string{"gopodPersonaCalled", "gopodDialZero ", "gopodDialZero.", "gopodCallPersonaIn"} {
			if strings.Contains(string(src), gone) {
				t.Errorf("%s has %q - a line's persona goes with the line (gopod_line_answerer.go)", filepath.Base(f), strings.TrimRight(gone, " ."))
			}
		}
	}
}
