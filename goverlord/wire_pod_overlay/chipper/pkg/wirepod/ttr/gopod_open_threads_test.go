package wirepod_ttr

import (
	"strings"
	"testing"
)

// TestOpenThreads: a question whose turn was stopped before its answer was kept is an OPEN line in
// the brain until a later answer is on the same words; a "which one?" is open until the next answer.
func TestOpenThreads(t *testing.T) {
	bc := gopodBrobotsSettings.BrainChain
	if bc.OpenStopped == "" || bc.OpenWhich == "" || bc.OpenMax == "" {
		t.Fatalf("brain_chain open_* from the card: %q %q %q", bc.OpenStopped, bc.OpenWhich, bc.OpenMax)
	}
	gopodBrainReset()
	defer gopodBrainReset()
	gopodTurnNow.Store(7001)
	defer gopodTurnNow.Store(0)
	gopodAskingStart("Doc", "tell me about the paradise song")
	gopodOpenStopped(7001)
	lines := strings.Join(gopodOpenLines("what about the cubes"), "\n")
	if !strings.Contains(lines, "OPEN: ") || !strings.Contains(lines, "paradise song") || !strings.Contains(lines, "stopped") {
		t.Fatalf("a stopped question isn't open: %q", lines)
	}
	// answered on another turn: an answer on the same words closes it
	gopodTurnNow.Store(7002)
	gopodBrainAdd("Doc", "the paradise song again", "answer", "Paradise is our song.")
	if lines := gopodOpenLines("what about the cubes"); len(lines) != 0 {
		t.Fatalf("answered, still open: %q", lines)
	}
	// a kept answer is never open: its turn was answered before it stopped
	gopodTurnNow.Store(7003)
	gopodAskingStart("Pip", "how warm is the kitchen")
	gopodBrainAdd("Pip", "how warm is the kitchen", "answer", "Warm enough.")
	gopodOpenStopped(7003)
	if lines := gopodOpenLines("anything else"); len(lines) != 0 {
		t.Fatalf("an answered turn stopped after, open: %q", lines)
	}
	// which one? - open until the next answer
	gopodTurnNow.Store(7004)
	gopodOpenWhich("Doc", "tell me about the centre")
	gopodBrainAdd("Doc", "tell me about the centre", "answer", "raw")
	if lines := strings.Join(gopodOpenLines("the jewish one"), "\n"); !strings.Contains(lines, "which one") {
		t.Fatalf("a which-one ask isn't open for its reply: %q", lines)
	}
	gopodTurnNow.Store(7005)
	gopodBrainAdd("Doc", "the jewish one", "answer", "The Jewish Community Centre ...")
	if lines := gopodOpenLines("next"); len(lines) != 0 {
		t.Fatalf("which one answered, still open: %q", lines)
	}
	// the brain shows it
	gopodTurnNow.Store(7006)
	gopodAskingStart("Doc", "what is the bingo game")
	gopodOpenStopped(7006)
	if text := gopodBrainText("Brobot 1", "tell me about the rig"); !strings.Contains(text, "OPEN: ") {
		t.Fatalf("no OPEN line in the brain:\n%s", text)
	}
}
