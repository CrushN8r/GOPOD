// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_value_points_pick_test.go
package wirepod_ttr

import (
	"os"
	"strings"
	"testing"
)

// LOCKED: a point the question asks about is picked even when it isn't a core point (the card's
// own ask gets the card's own line); with nothing asked, only a core point is pushed.
func TestPickPointAskedNotOnlyCore(t *testing.T) {
	topic, ok := gopodTopicFileByName("police_community_programs")
	if !ok {
		t.Skip("no police community programs card")
	}
	data, err := os.ReadFile(strings.SplitN(topic.Path, "#", 2)[0])
	if err != nil {
		t.Fatal(err)
	}
	_, points := gopodSplitPoints(string(data))
	pop := -1
	for i, p := range points {
		if strings.Contains(p, "POP") {
			pop = i
		}
	}
	if pop < 0 {
		t.Fatal("no POP point")
	}
	if gopodCorePoint("police_community_programs", pop+1) {
		t.Skip("the POP Unit point is core here")
	}
	if got := gopodPickPoint("police_community_programs", points, map[int]bool{}, "Brobot 2, what is the POP Unit?"); got != pop {
		t.Errorf("what is the POP Unit? picked point %d, want %d", got+1, pop+1)
	}
	if got := gopodPickPoint("police_community_programs", points, map[int]bool{}, "Brobot 2, hello there"); got >= 0 && !gopodCorePoint("police_community_programs", got+1) {
		t.Errorf("nothing asked pushed point %d, not a core point", got+1)
	}
}
