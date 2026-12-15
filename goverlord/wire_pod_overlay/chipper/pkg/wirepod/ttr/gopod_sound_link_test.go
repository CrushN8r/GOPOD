// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_sound_link_test.go
package wirepod_ttr

import (
	"os"
	"path/filepath"
	"testing"
)

// TestSoundLinkKeepsSource: a page sound is a link to its one source; an old copy in its place
// goes, and the source is never written.
func TestSoundLinkKeepsSource(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "song", "fart1.wav")
	os.MkdirAll(filepath.Dir(src), 0o755)
	os.WriteFile(src, []byte("original"), 0o644)
	entry := filepath.Join(dir, "page", "fart1.wav")
	os.MkdirAll(filepath.Dir(entry), 0o755)
	os.WriteFile(entry, []byte("old copy"), 0o644)
	for i := 0; i < 2; i++ {
		if err := gopodSoundLink(src, entry); err != nil {
			t.Fatal(err)
		}
	}
	if to, err := os.Readlink(entry); err != nil || to != src {
		t.Errorf("entry should link to the source: %q %v", to, err)
	}
	if data, _ := os.ReadFile(entry); string(data) != "original" {
		t.Errorf("the page reads %q", data)
	}
	if data, _ := os.ReadFile(src); string(data) != "original" {
		t.Errorf("the source changed: %q", data)
	}
}

// ## EOF
