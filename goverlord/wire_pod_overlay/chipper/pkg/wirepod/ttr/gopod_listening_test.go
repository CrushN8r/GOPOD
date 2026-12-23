package wirepod_ttr

import "testing"

// TestListeningFromSettings: the robots listen as long as the settings say - 0.3 s of speech, then
// 0.6 s of quiet ends it.
func TestListeningFromSettings(t *testing.T) {
	if s, e := gopodListeningFrames(); s != 30 || e != 60 {
		t.Errorf("listening frames: %d speech, %d quiet - want 30 and 60", s, e)
	}
}
