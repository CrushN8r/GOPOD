// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_experience_lines_test.go
package wirepod_ttr

import (
	"strings"
	"testing"
	"time"
)

// "how was your bingo experience?" gets the last Bingo run's own lines from the chat history, word
// for word - the balls and the jokes - and nothing from before or after the run.
func TestExperienceRunLines(t *testing.T) {
	gopodChatFeed.Lock()
	saved := gopodChatFeed.events
	gopodChatFeed.Unlock()
	defer func() {
		gopodChatFeed.Lock()
		gopodChatFeed.events = saved
		gopodChatFeed.Unlock()
	}()
	b := &gopodBrobotsSettings.Bingo
	start := time.Now().Add(-10 * time.Minute)
	at := func(s int) int64 { return start.Add(time.Duration(s) * time.Second).UnixMilli() }
	gopodChatFeed.Lock()
	gopodChatFeed.events = []gopodChatFeedEvent{
		{Who: "Brobot 1", Text: "Before the run.", TimeMS: at(0)},
		{Who: "Brobot 1", Text: "The " + b.RunMarker + " was never played - outside any run.", TimeMS: at(20)},
		{Who: "Goverlord", Text: "generating:lit:/x.wav|We here, are " + b.RunMarker + " Ready", TimeMS: at(100), Run: "Bingo Test Live"},
		{Who: gopodBrobotsSettings.BingoBall.Role, Text: "B-1", TimeMS: at(105), Run: "Bingo Test Live"},
		{Who: "Brobot 2", Text: "B-1?" + gopodBrobotsSettings.ScriptedSplit.SegmentMarker + "That's true! I be, the one!", TimeMS: at(106), Run: "Bingo Test Live"},
		{Who: "Operator", Text: "system-start bingo-test", TimeMS: at(107)},
		{Who: "Brobot 1", Text: "Long after the run.", TimeMS: at(100 + 10*int(b.RunGapSeconds+5))},
	}
	gopodChatFeed.Unlock()
	if gopodBrobotsSettings.BingoBall.Role == "" {
		t.Skip("no bingo ball role in the settings")
	}
	got := strings.Join(gopodExperienceRunLines(b), "\n")
	for _, want := range []string{gopodBrobotsSettings.BingoBall.Role + ": B-1", "Brobot 2: B-1? That's true! I be, the one!"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
	for _, not := range []string{"Before the run", "never played", "Long after", "system-start bingo-test", ".wav"} {
		if strings.Contains(got, not) {
			t.Errorf("%q should be left out:\n%s", not, got)
		}
	}
}
