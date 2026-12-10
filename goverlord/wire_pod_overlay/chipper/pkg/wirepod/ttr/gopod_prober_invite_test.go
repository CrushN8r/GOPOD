// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_prober_invite_test.go
package wirepod_ttr

import (
	"os"
	"testing"
)

// TestReminderInvitesVary: a reminder's "Try asking" invite is shuffled, never the same twice
// running, and lands on its topic - the card's own asks, read each session.
func TestReminderInvitesVary(t *testing.T) {
	if _, err := os.Stat(gopodChaptersDir()); err != nil {
		t.Skip("no chapters here")
	}
	gopodCoverage.Lock()
	kept := gopodCoverageSaid
	gopodCoverageSaid = map[string]map[int]bool{} // a fresh game: every point still to say
	gopodCoverage.Unlock()
	defer func() {
		gopodCoverage.Lock()
		gopodCoverageSaid = kept
		gopodCoverage.Unlock()
	}()
	chapters, _, _ := gopodReadChaptersFolder()
	topics := 0
	for _, c := range chapters {
		for _, tp := range c.Topics {
			for _, esn := range []string{gopodBrobot1ESN, gopodBrobot2ESN} {
				who := gopodBrobotName(esn)
				prev := ""
				for i := 0; i < 3; i++ {
					q := gopodProberFor(tp.Name, esn)
					if q == "" {
						break
					}
					topics++
					if l := loadScenarioPacketsForMessage(q); len(l) == 0 || l[0].Name != tp.Name {
						t.Errorf("%s invite %q doesn't land on %s", who, q, tp.Name)
					}
					asks := map[string]bool{}
					for _, g := range gopodBrobotsSettings.GameQuestions {
						if g.Topic == tp.Name {
							asks[g.Ask] = true
						}
					}
					if q == prev && len(asks) > 1 {
						t.Errorf("%s: %q twice running", tp.Name, q)
					}
					prev = q
				}
			}
		}
	}
	if topics == 0 {
		t.Fatal("no invites made")
	}
	t.Logf("invites %d", topics)
}

// ## EOF
