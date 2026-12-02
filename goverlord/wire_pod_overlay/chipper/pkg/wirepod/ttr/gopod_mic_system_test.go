// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_mic_system_test.go
package wirepod_ttr

import "testing"

// The USB mic first; without it the system's own mic; without either the numpad works dry.
func TestMicUSBThenSystemThenDry(t *testing.T) {
	was, wasMissing, wasSystem := gopodSystemMic, gopodMicMissing.Load(), gopodMicSystem.Load()
	defer func() {
		gopodSystemMic = was
		gopodMicMissing.Store(wasMissing)
		gopodMicSystem.Store(wasSystem)
	}()
	for _, c := range []struct{ usb, system, found, useSystem bool }{
		{true, true, true, false}, {true, false, true, false}, {false, true, true, true}, {false, false, false, false},
	} {
		gopodSystemMic = func() bool { return c.system }
		if got := gopodMicFound(c.usb); got != c.found || gopodMicSystem.Load() != c.useSystem || gopodMicMissing.Load() != !c.found {
			t.Errorf("usb %v system %v: found %v, system used %v, missing %v", c.usb, c.system, got, gopodMicSystem.Load(), gopodMicMissing.Load())
		}
	}
	if gopodBrobotsSettings.NumpadPTT.MicSystemText == "" {
		t.Error("no mic_system_text on KEYNOTE's card")
	}
}
