package wirepod_ttr

import (
	"strings"
	"testing"
)

// Every persona reads its facts the Brobots' way: the FACT lines leave the brain block and go
// last, under the question facts header, right before the question.
func TestPersonaFactsLast(t *testing.T) {
	brain, facts := gopodFactsOut("BRAIN - head\nWHO: [me]\nFACT: [bingo nights | Chocolate Bingo]\nRecent chat:")
	if strings.Contains(brain, "FACT:") || !strings.Contains(brain, "WHO: [me]") {
		t.Fatalf("brain kept its FACT line or lost the rest: %q", brain)
	}
	if facts != "[bingo nights | Chocolate Bingo]" {
		t.Fatalf("facts = %q", facts)
	}
	msgs := gopodPersonaMessages("BUTLER", "do you do bingo?")
	last := msgs[len(msgs)-1]["content"]
	if !strings.HasSuffix(strings.TrimSpace(last), "do you do bingo?") {
		t.Fatalf("the question is not last: %q", last)
	}
	for _, m := range msgs[:len(msgs)-1] {
		if strings.Contains(m["content"], "\nFACT:") || strings.HasPrefix(m["content"], "FACT:") {
			t.Fatalf("a FACT line stayed out of the last message: %q", m["content"])
		}
	}
	if h := gopodBrobotsSettings.QuestionFactsHeader; h != "" && strings.Contains(last, "\n\n") && !strings.HasPrefix(last, h) {
		t.Fatalf("facts given but not under %q: %q", h, last)
	}
}
