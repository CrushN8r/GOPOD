// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_audio_levels_test.go
package wirepod_ttr

import "testing"

// the meter's loudness is read (live voices and mic recordings are levelled as they're made).
func TestAudioLevels(t *testing.T) {
	m := gopodLoudnessIRE.FindAllSubmatch([]byte("Integrated loudness:\n    I:         -18.6 LUFS\n"), -1)
	if len(m) != 1 || string(m[0][1]) != "-18.6" {
		t.Fatalf("loudness: %q", m)
	}
}

// ## EOF
