package wirepod_ttr

import (
	"net"
	"os"
	"path/filepath"
	"testing"
)

// TestScoutsFoundAndNot: a guard's Scout address comes from local_config; answering on its robot
// port he's found (his voice to his Scout, the page's copy silent), not answering he isn't (his
// voice on the page as always).
func TestScoutsFoundAndNot(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:"+gopodScoutPort)
	if err != nil {
		t.Skip("robot port busy here: " + err.Error())
	}
	defer ln.Close()
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			c.Close()
		}
	}()
	dir := t.TempDir()
	cfg := filepath.Join(dir, "local_config.sh")
	os.WriteFile(cfg, []byte("# local\nGOPOD_SCOUT_PNFH_HOST=\"127.0.0.1\"   # PNFH\nexport GOPOD_SCOUT_PNFT_HOST=127.0.0.2\n"), 0o644)
	old := gopodBrobotsSettings.Scouts
	defer func() { gopodBrobotsSettings.Scouts = old; gopodScouts.up = map[string]string{} }()
	gopodBrobotsSettings.Scouts.LocalConfig = cfg
	gopodBrobotsSettings.Scouts.Hosts = map[string]string{"Scout 1": "GOPOD_SCOUT_PNFH_HOST", "Scout 2": "GOPOD_SCOUT_PNFT_HOST"}

	if got := gopodScoutAddrs(); got["INTEL 404 PNFH"] != "127.0.0.1" || got["INTEL 404 PNFT"] != "127.0.0.2" {
		t.Fatalf("addresses from local_config: %v", got)
	}
	gopodScoutCheck()
	if g, addr := gopodScoutFor("Intel 404 PNFH"); g != "INTEL 404 PNFH" || addr != "127.0.0.1" {
		t.Fatalf("PNFH (KP5's name) should be found: %q %q", g, addr)
	}
	if g, _ := gopodScoutFor("Intel 404 PNFT"); g != "" {
		t.Fatalf("PNFT's Scout isn't answering - his voice stays on the page, got %q", g)
	}
	if g, _ := gopodScoutFor("Brobot 1"); g != "" {
		t.Fatalf("only guards have Scouts, got %q", g)
	}
	if got := gopodScoutMuted("/gopod_reporter_audio/x.wav#vol=0.5"); got != "/gopod_reporter_audio/x.wav#vol=0" {
		t.Fatalf("muted page copy: %q", got)
	}
	if got := gopodScoutFile("/gopod_reporter_audio/x.wav#vol=0"); got != filepath.Join(gopodReporterAudioDir(), "x.wav") {
		t.Fatalf("voice file: %q", got)
	}
	// let go for its phone mode: not checked, not spoken on, no warning; captured, found again
	defer delete(gopodScoutLetGo.m, "Scout 1")
	if gopodScoutHold("Scout 1", true) {
		t.Fatal("a released Scout isn't held")
	}
	if g, _ := gopodScoutFor("Intel 404 PNFH"); g != "" {
		t.Fatalf("released Scout 1 still spoken on: %q", g)
	}
	gopodScoutAlerts()
	gopodScoutAlerts()
	if gopodScouts.gone["INTEL 404 PNFH"] {
		t.Fatal("a released Scout gets a not-detected warning")
	}
	if !gopodScoutHold("Scout 1", false) {
		t.Fatal("captured Scout 1 should be found again")
	}
}

// TestScoutsSettings: the settings name both Scouts' Scouts, their tool is in the repo, and no
// address is in the settings (local_config only).
func TestScoutsSettings(t *testing.T) {
	sc := gopodBrobotsSettings.Scouts
	if sc.Hosts["Scout 1"] == "" || sc.Hosts["Scout 2"] == "" {
		t.Fatalf("scouts.hosts should name both Scouts: %v", sc.Hosts)
	}
	for _, v := range sc.Hosts {
		if net.ParseIP(v) != nil {
			t.Fatalf("an address in the settings - it belongs in local_config: %q", v)
		}
	}
	if _, err := os.Stat(filepath.Join(gopodChipperRoot(), sc.Tool)); err != nil {
		t.Fatalf("scouts.tool: %v", err)
	}
}
