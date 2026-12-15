// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_fart_sfx_lock_test.go
package wirepod_ttr

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
)

// LOCKED the fart joke's sound originals (03_fart_joke/fart sfx): never edited - edit a copy.
func TestFartSfxLock(t *testing.T) {
	root := os.Getenv("GOPOD_OVERLAY_CHIPPER")
	if root == "" {
		t.Skip("GOPOD_OVERLAY_CHIPPER not set (the deploy sets it)")
	}
	dir := filepath.Join(root, "..", "..", "runtime", "songs", "03_fart_joke", "fart sfx")
	for name, want := range map[string]string{
		"fart1.wav":                      "c2e563872d0160d4",
		"fart2.wav":                      "dd38485fe34c1fbc",
		"fart3.wav":                      "93e967a28e98a439",
		"Farting_sound_effects.webm.xmp": "47aefd05219a6938",
	} {
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Errorf("LOCKED: %s is missing: %v", name, err)
			continue
		}
		sum := sha256.Sum256(data)
		if got := hex.EncodeToString(sum[:])[:16]; got != want {
			t.Errorf("LOCKED: %s changed - the fart sfx originals are never edited (edit a copy)", name)
		}
	}
}

// ## EOF
