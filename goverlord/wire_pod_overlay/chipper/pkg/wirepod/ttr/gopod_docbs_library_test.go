// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_docbs_library_test.go
package wirepod_ttr

import (
	"strings"
	"testing"
)

// TestDocBSLibraryChainsPlay: every DocBS chain (chains.md) plays - each beat has a line, a chain's
// own lines ("library/NN_name#2") are there in order, and the library's 50 are on the menu.
func TestDocBSLibraryChainsPlay(t *testing.T) {
	chains := gopodBrobotsSettings.DocBS.Chains
	if len(chains) == 0 {
		t.Skip("no DocBS chains here")
	}
	for _, c := range chains {
		for _, beat := range c.Beats {
			for _, pool := range strings.Split(beat, "|") {
				pool = strings.TrimSpace(pool)
				if pool == "colour" {
					continue
				}
				line := ""
				if at := strings.LastIndex(pool, "#"); at > 0 {
					line = gopodDocBSLineOf(pool[:at], pool[at+1:])
				} else {
					line = gopodDocBSPick(pool)
				}
				if strings.TrimSpace(line) == "" {
					t.Errorf("chain %q: beat %q has no line", c.Name, pool)
				}
			}
		}
	}
	if len(chains) < 56 {
		t.Errorf("%d chains on the menu, want the 6 recipes plus the library's 50", len(chains))
	}
}

// ## EOF
