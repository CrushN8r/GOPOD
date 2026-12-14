// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_voice_map_test.go
package wirepod_ttr

import (
	"testing"
)

// the All key needs no voice; the rest - the Brobots too (their page voice, when their robots can't
// speak) - have a host and its voice; the Operator last.
func TestVoiceMapRows(t *testing.T) {
	if len(gopodBrobotsSettings.NumpadMaps[gopodNumpadLayout()]) <= 2 {
		t.Fatal("no numpad_map in the settings (clusters/system/numpad-mapper.md)")
	}
	rows := gopodVoiceRows()
	if len(rows) != 11 || rows[10].Key != "Operator" {
		t.Fatalf("want KP0-KP9 then Operator, got %d rows", len(rows))
	}
	for i, r := range rows[:10] {
		bodied := i == 0
		if r.Bodied != bodied {
			t.Errorf("%s bodied=%v, want %v", r.Key, r.Bodied, bodied)
		}
		if !bodied && (r.Host == "" || r.Voice == "") {
			t.Errorf("%s (%s): host %q voice %q", r.Key, r.Persona, r.Host, r.Voice)
		}
	}
	if _, err := GopodVoiceMapSet("KP0", "af_sky"); err == nil {
		t.Error("KP0 is All: no voice to set")
	}
	if _, err := GopodVoiceMapSet("KP7", "no_such_voice"); err == nil {
		t.Error("an unknown voice was taken")
	}
}
