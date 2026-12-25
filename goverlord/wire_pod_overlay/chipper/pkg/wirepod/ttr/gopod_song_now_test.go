// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_song_now_test.go
package wirepod_ttr

import (
	"strings"
	"testing"
	"time"
)

// A song's step reaches every persona's brain (brain_chain.song_now_line, from the brain card);
// nothing with no song playing.
func TestSongNowLine(t *testing.T) {
	if strings.TrimSpace(gopodBrobotsSettings.BrainChain.SongNowLine) == "" {
		t.Fatal("brain_chain.song_now_line didn't load from goverlord-brain.md")
	}
	gopodSession.Lock()
	saved := gopodSession.run
	gopodSession.run = nil
	gopodSession.Unlock()
	defer func() { gopodSession.Lock(); gopodSession.run = saved; gopodSession.Unlock() }()
	if got := gopodSongNowLine(); got != "" {
		t.Fatalf("no song playing, got %q", got)
	}
	gopodSession.Lock()
	gopodSession.run = &gopodRun{Name: "Wave Call", Kind: "song", Started: time.Now()}
	gopodSession.Unlock()
	GopodRunStep("WAVE", "host_nod_0003", "Brobot 1")
	got := gopodSongNowLine()
	for _, want := range []string{"Wave Call", "WAVE", "host_nod_0003", "Brobot 1"} {
		if !strings.Contains(got, want) {
			t.Errorf("song now line %q lacks %q", got, want)
		}
	}
}
