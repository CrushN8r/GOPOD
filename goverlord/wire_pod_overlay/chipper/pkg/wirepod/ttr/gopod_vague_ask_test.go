package wirepod_ttr

import "testing"

// TestCardAsksAreNeverVague: every card's own ask (ask N, read from the folders) goes to a card -
// never answered with "which one?" (vague_asks).
func TestCardAsksAreNeverVague(t *testing.T) {
	n := 0
	for _, q := range gopodBrobotsSettings.GameQuestions {
		n++
		if line := gopodVagueAsk(q.Ask); line != "" {
			t.Errorf("%s's ask %q came out vague: %s", q.To, q.Ask, line)
		}
	}
	if n == 0 {
		t.Fatal("no card asks read")
	}
}
