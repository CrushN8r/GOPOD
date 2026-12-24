package wirepod_ttr

import (
	"os"
	"path/filepath"
	"testing"
)

// TestMain points the files the chat page reads (its feed, the record-session and warm-up state,
// the speaking line) at a throwaway folder, so a test run never writes into the live page.
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "gopod_ttr_test_")
	if err != nil {
		panic(err)
	}
	gopodChatFeedPath = filepath.Join(dir, "gopod_chat_feed.json")
	gopodRecordStatePath = filepath.Join(dir, "gopod_record_session.json")
	gopodLLMWarmupStatePath = filepath.Join(dir, "gopod_llm_warmup.json")
	gopodSpeakingNowPath = filepath.Join(dir, "gopod_speaking_now.json")
	gopodPrivateESNsPath = filepath.Join(dir, "gopod_esns.json")
	os.WriteFile(gopodPrivateESNsPath, []byte(`{"ESN01": "own00001", "ESN02": "own00002"}`), 0o644)
	usb, usbErr := gopodUSBDevicesErr()
	gopodSettingsForTest = func(s *gopodBrobotsSettingsFile) { gopodTestSettings(s, usb, usbErr) }
	gopodTestSettings(gopodBrobotsSettings, usb, usbErr)
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

// gopodTestSettings: what every test runs with, after a reload too.
func gopodTestSettings(s *gopodBrobotsSettingsFile, list []gopodUSBDevice, err error) {
	s.LineQueue.On = false
	s.BatteryWatch.Enabled = false // no real robot checks beside the tests
	// The rig's own mic and numpad aren't on every machine: without them, any USB device here stands
	// in, so the opener tests check the opener and not the desk.
	if err == nil && len(list) > 0 {
		np := &s.NumpadPTT
		for _, ids := range []*[]string{&np.MicUSBIDs, &np.NumpadUSBIDs} {
			if found, err := gopodUSBAnyOf(*ids); err == nil && !found {
				*ids = []string{list[0].ID}
			}
		}
	}
}
