// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_clean_persona_test.go
package wirepod_ttr

import (
	"strings"
	"testing"
)

// the name a line calls a persona by is not what it asks about, however many words lead it.
func TestDropCallNameLeadWords(t *testing.T) {
	want := "who really runs the show around here"
	for who, lead := range map[string]string{"DOC": "so hey ", "PIP": "hey "} {
		in := lead + strings.ToLower(gopodBrobotsSettings.HostPersonas[who].Nickname) + " " + want // the name from the card
		if got := gopodDropCallName(who, in); got != want {
			t.Errorf("%q -> %q, want %q", in, got, want)
		}
	}
}

// a persona on a body answers as its own clean persona: none of the Brobots' shared persona, lingo or
// example lines in their prompt.
func TestDocAndPipPromptHasNoBrobots(t *testing.T) {
	for who, esn := range map[string]string{"DOC": gopodBrobot1ESN, "PIP": gopodBrobot2ESN} {
		end := gopodAnswerAs(esn, who)
		prompt := CreateAIReq("who really runs the show around here", esn, false, true).Messages[0].Content
		end()
		for _, b := range gopodBrobotsSettings.BrobotsPrompt.Blocks {
			if block := strings.TrimSpace(strings.Join(b, "\n")); len(block) > 20 && strings.Contains(prompt, block) {
				t.Errorf("%s's prompt has the Brobots' block %q", who, gopodCut(block, 60))
			}
		}
		for brobot, ex := range gopodBrobotsSettings.ReplyExamples {
			if strings.TrimSpace(ex) != "" && strings.Contains(prompt, ex) {
				t.Errorf("%s's prompt has %s's reply examples", who, brobot)
			}
		}
	}
}

// ## EOF
