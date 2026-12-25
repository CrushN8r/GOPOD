// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_card_memory_test.go
package wirepod_ttr

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// The card memory never hides a change: an edit (even same-size, right away) is read, a kept card
// comes from memory once it has settled, and the folders' change signal moves on every write.
func TestCardMemoryPicksUpChanges(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "card.md")
	os.WriteFile(p, []byte("one"), 0o644)
	if b, _ := gopodCardRead(p); string(b) != "one" {
		t.Fatalf("first read %q", b)
	}
	os.WriteFile(p, []byte("two"), 0o644) // same size, at once
	if b, _ := gopodCardRead(p); string(b) != "two" {
		t.Fatalf("a quick same-size edit was missed: %q", b)
	}
	old := time.Now().Add(-time.Hour)
	os.Chtimes(p, old, old)
	gopodCardRead(p)
	os.Remove(p)
	if _, err := gopodCardRead(p); err == nil {
		t.Fatal("a removed card still read")
	}
	a, ok := gopodCardPulse(dir)
	if !ok {
		t.Skip("no change signal on this machine")
	}
	os.WriteFile(filepath.Join(dir, "new.md"), []byte("x"), 0o644)
	if b, _ := gopodCardPulse(dir); b == a {
		t.Fatal("a new card didn't move the change signal")
	}
	os.MkdirAll(filepath.Join(dir, "sub"), 0o755)
	c, _ := gopodCardPulse(dir)
	os.WriteFile(filepath.Join(dir, "sub", "deep.md"), []byte("y"), 0o644)
	if d, _ := gopodCardPulse(dir); d == c {
		t.Fatal("a card in a new folder didn't move the change signal")
	}
}
