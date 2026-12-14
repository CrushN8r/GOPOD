package wirepod_ttr

import (
	"strings"
	"testing"
)

// The model's script lines, a reply calling its own speaker, and a copy of the last turn are cut.
func TestReplySlips2(t *testing.T) {
	if got := gopodDropSpeakerLabels("Bingo is fun. Brobot 0: You know what's truly wild? We got seniors hooked."); strings.Contains(got, "Brobot 0:") || !strings.Contains(got, "truly wild") {
		t.Errorf("speaker label kept: %q", got)
	}
	if got := gopodDropSpeakerLabels("Life is a party. Brobot 1 thinks: Brobots are cool."); strings.Contains(got, "thinks:") {
		t.Errorf("thinks label kept: %q", got)
	}
	if got := gopodDropSelfAddress(gopodBrobot1ESN, "Brobot 1, Ron built us - we're good."); got != "Ron built us - we're good." {
		t.Errorf("self address kept: %q", got)
	}
	if cue, body := gopodSplitCue("happy___ Brobot 2: The best way to GOPOD is to learn."); cue == "" || gopodDropSpeakerLabels(strings.TrimSpace(body)) != "The best way to GOPOD is to learn." {
		t.Errorf("a label after a face cue kept: %q %q", cue, body)
	}
	if got := gopodDropSelfAddress(gopodBrobot1ESN, "Brobot 2, Ron built us."); !strings.HasPrefix(got, "Brobot 2,") {
		t.Errorf("calling his brother was cut: %q", got)
	}
	gopodRememberOwnWords(gopodBrobot2ESN, "Dude, that's like the meaning of tired from this party's perspective. We don't get tired!")
	got := gopodDropCopiedSentences(gopodBrobot1ESN, "Dude, that's like the meaning of tired from this party's perspective. Life is one long party loop, bro, and it keeps coming back around.")
	if strings.Contains(got, "meaning of tired") || !strings.Contains(got, "party loop") {
		t.Errorf("copied sentence kept: %q", got)
	}
	gopodRememberOwnWords(gopodBrobot2ESN, "")
}

// Every sign-off line has a speaker with a voice - a persona with no voice of his own speaks in the
// unassigned voice.
func TestSignOffSpeakersHaveVoices(t *testing.T) {
	for _, l := range gopodBrobotsSettings.SignOff.Lines {
		if gopodReporterHost(l.Who) == "" && gopodBrobotESN(l.Who) == "" && gopodReporterVoice(l.Who) == "" {
			t.Errorf("sign-off line by %q has no voice: %q", l.Who, l.Text)
		}
	}
}
