// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_reporter_voices_test.go
package wirepod_ttr

import (
	"strings"
	"testing"
)

// Every voice and speed has its own files.
func TestReporterFilesNamedByVoiceAndSpeed(t *testing.T) {
	saved := gopodBrobotsSettings.ReporterVoices
	defer func() { gopodBrobotsSettings.ReporterVoices = saved }()
	gopodBrobotsSettings.ReporterVoices.Hosts = map[string]string{"Brobot 3": "af_heart", "Brobot 4": "am_michael"}
	gopodBrobotsSettings.ReporterVoices.Speed = 1.03
	_, oldPage := gopodReporterPaths("Brobot 3", "Bro, can you hear me?")
	gopodBrobotsSettings.ReporterVoices.Speed = 0.98
	_, page3 := gopodReporterPaths("Brobot 3", "Bro, can you hear me?")
	_, page4 := gopodReporterPaths("Brobot 4", "Bro, can you hear me?")
	if !strings.Contains(page3, "/af_heart_s098_") || !strings.Contains(page4, "/am_michael_s098_") {
		t.Fatalf("names %q %q, want the voice and speed in them", page3, page4)
	}
	if page3 == oldPage || strings.Contains(oldPage, "_s") {
		t.Fatalf("speed 0.98 %q must differ from 1.03 %q, and 1.03 keeps the old name", page3, oldPage)
	}
}

// A template's fixed end is its own voice piece: only the filled-in start is made new each time.
func TestTemplateFixedEndIsItsOwnPiece(t *testing.T) {
	full := "Security sweep {n}: {brobot} at {volts} volts, resting full on his charger - a full Brobot reads about 3.6 volts there and stops charging. Clear to proceed."
	line := strings.NewReplacer("{n}", "2", "{brobot}", "Brobot 2", "{volts}", "4.08").Replace(gopodTemplatePieces(full))
	got := gopodSpokenChunks(line)
	if len(got) != 2 || got[0] != "Security sweep 2: Brobot 2 at 4.08 volts," ||
		got[1] != "resting full on his charger - a full Brobot reads about 3.6 volts there and stops charging. Clear to proceed." {
		t.Errorf("pieces: %q", got)
	}
	for _, same := range []string{"No fill-in here, at all.", "Ends on a fill-in {x}", "{a} then {b}, and more {c}."} {
		if gopodTemplatePieces(same) != same {
			t.Errorf("changed with nothing fixed to split off: %q -> %q", same, gopodTemplatePieces(same))
		}
	}
	if got := gopodTemplatePieces("Security sweep {n}: {brobot} not detected. Run on hold."); got != "Security sweep {n}: {brobot} not detected."+gopodSameLineMark+"Run on hold." {
		t.Errorf("missing line: %q", got)
	}
}

// ## EOF
