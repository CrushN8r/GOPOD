// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_voice_profiles_test.go
package wirepod_ttr

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestVoiceProfilesUseTakeOverReport(t *testing.T) {
	root := t.TempDir()
	t.Setenv(gopodChipperRootEnvVar, root)
	t.Setenv("GOPOD_SESSION_DIR", "")
	dir := filepath.Join(root, "webroot", "audio")
	os.MkdirAll(dir, 0o755)
	old := *gopodBrobotsSettings
	defer func() { *gopodBrobotsSettings = old }()
	gopodBrobotsSettings.ReporterVoices.AudioFolder = "audio"
	p := &gopodVoiceProfiles
	p.Lock()
	saved := *p
	p.loaded, p.files, p.since = true, map[string]*gopodVoiceProfile{}, "2026-10-26T00:00:00Z"
	p.Unlock()
	defer func() { p.Lock(); p.loaded, p.files, p.since = saved.loaded, saved.files, saved.since; p.Unlock() }()
	if gopodReporterAudioDir() != dir || !strings.HasPrefix(gopodArchiveDir(), root) {
		t.Skip("the audio or archive folder can't be pointed at a test folder here")
	}
	first, second := "op_mic_00000000000000aa.wav", "op_mic_00000000000000bb.wav"
	os.WriteFile(filepath.Join(dir, first), []byte("RIFF"), 0o644)
	os.WriteFile(filepath.Join(dir, second), []byte("RIFF"), 0o644)
	gopodVoiceProfileMade(first, "mic", "CHALK", "", "Are we all in agreement")
	gopodVoiceUsed(first)
	gopodVoiceUsed(first)
	gopodVoiceProfileMade(second, "mic", "CHALK", "", "are we all in  agreement")
	gopodVoiceProfileTakeOver(second, "are we all in  agreement")
	p.Lock()
	prof, gone := p.files[second], p.files[first] == nil
	p.Unlock()
	if prof == nil || !gone || prof.Uses != 2 || prof.Regenerations != 1 || prof.LastUsed == "" {
		t.Fatalf("take over: %+v, old gone %v", prof, gone)
	}
	if _, err := os.Stat(filepath.Join(dir, first)); err == nil {
		t.Error("the older recording wasn't archived")
	}
	report := gopodSystemVoicesReport("system-voices-report 3d")
	if !strings.Contains(report, "past 3d") || !strings.Contains(report, "2x  are we all in  agreement") {
		t.Errorf("report:\n%s", report)
	}
	if !strings.Contains(gopodSystemVoicesReport("system-voices-report decade"), "[3d | week | month | year]") {
		t.Error("an unknown window should show the choices")
	}
}

// A live voice stays only while played more than once in the last live_keep_days days; scripted
// and system voices (keep days 0) stay for good.
func TestVoicesLiveKeptOnlyWhileInUse(t *testing.T) {
	root := t.TempDir()
	t.Setenv(gopodChipperRootEnvVar, root)
	t.Setenv("GOPOD_SESSION_DIR", "")
	dir := filepath.Join(root, "webroot", "audio")
	os.MkdirAll(dir, 0o755)
	old := *gopodBrobotsSettings
	defer func() { *gopodBrobotsSettings = old }()
	rv := &gopodBrobotsSettings.ReporterVoices
	rv.AudioFolder, rv.SystemVoice, rv.OperatorVoice = "audio", "", ""
	rv.OperatorKeepDays, rv.ScriptedKeepDays, rv.LiveKeepDays, rv.LiveMinPlays = 0, 0, 3, 2
	p := &gopodVoiceProfiles
	p.Lock()
	savedLoaded, savedFiles, savedSince := p.loaded, p.files, p.since
	p.loaded, p.files, p.since = true, map[string]*gopodVoiceProfile{}, "2026-10-26T00:00:00Z"
	p.Unlock()
	defer func() { p.Lock(); p.loaded, p.files, p.since = savedLoaded, savedFiles, savedSince; p.Unlock() }()
	if gopodReporterAudioDir() != dir {
		t.Skip("the audio folder can't be pointed at a test folder here")
	}
	day := func(ago int) string { return time.Now().AddDate(0, 0, -ago).Format("2006-01-02") }
	cases := []struct {
		name, kind string
		days       map[string]int
		kept       bool
	}{
		{"af_heart_00000000000000a1.wav", "live", map[string]int{day(0): 2}, true},
		{"af_heart_00000000000000a2.wav", "live", map[string]int{day(1): 1, day(2): 1}, true},
		{"af_heart_00000000000000a3.wav", "live", map[string]int{day(0): 1}, false},
		{"af_heart_00000000000000a4.wav", "live", map[string]int{day(6): 9}, false},
		{"af_heart_00000000000000a5.wav", "scripted", nil, true},
		{"bm_george_00000000000000a6.wav", "system", nil, true},
	}
	for _, c := range cases {
		os.WriteFile(filepath.Join(dir, c.name), []byte("RIFF"), 0o644)
		p.Lock()
		p.files[c.name] = &gopodVoiceProfile{Kind: c.kind, UsedDays: c.days}
		p.Unlock()
	}
	gopodVoicesArchive()
	for _, c := range cases {
		_, err := os.Stat(filepath.Join(dir, c.name))
		if (err == nil) != c.kept {
			t.Errorf("%s (%s, %v): kept=%v, want %v", c.name, c.kind, c.days, err == nil, c.kept)
		}
	}
}
