package wirepod_ttr

import (
	"strings"
	"testing"
)

// A line of only emoji is dropped, never the whole answer (no fallback line).
func TestEmojiOnlyLineIsDropped(t *testing.T) {
	sr := buildGOPODStreamResult("\U0001F914\nYou're the one asking this!\nLet the party commence!")
	if sr.Fallback {
		t.Fatalf("an emoji-only line made the fallback: %q", sr.FilteredPacket)
	}
	sr = buildGOPODStreamResult(". \U0001F440\nWhatcha pondering?? Maybe I think about it myself...")
	if sr.Fallback {
		t.Fatalf("a dot-and-emoji line made the fallback: %q", sr.FilteredPacket)
	}
}

// The model's talk about its own instructions is cut from the answer.
func TestInstructionTalkIsCut(t *testing.T) {
	got := gopodTightenReply("happy___ Secrets are important. Please remember these points: keep in mind the system is recording, and keep your responses short.", "can you keep a secret?", "")
	if strings.Contains(strings.ToLower(got), "recording") || strings.Contains(strings.ToLower(got), "responses short") {
		t.Errorf("instruction talk kept: %q", got)
	}
}

// After a weather ask, a bare follow-up digs into the weather, not the ask before it.
func TestFollowUpAfterWeather(t *testing.T) {
	gopodRememberAsk("what's the bingo game?")
	gopodRememberAsk("Brobot 1, tell me about the weather and the time")
	if got := gopodFollowUpAsk("ok but what's the deep part of that?"); !strings.Contains(got, "weather") || strings.Contains(got, "bingo") {
		t.Errorf("follow-up after weather = %q", got)
	}
}
