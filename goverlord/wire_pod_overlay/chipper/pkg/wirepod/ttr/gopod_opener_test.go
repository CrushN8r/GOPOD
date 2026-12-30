package wirepod_ttr

import (
	"strings"
	"testing"
	"time"
)

// The revenge cycle: a song opens with its Brobot's take on the other song only when that one
// played last - the Bingo test after the Fart Joke opens with Brobot 1, the Fart Joke after the
// Bingo test with Brobot 2; first of the session, or again right after itself, it opens as always.
func TestOpenerPlaysOffTheSongBefore(t *testing.T) {
	ask := gopodOllamaAsk
	say := gopodOpenerSayLine
	defer func() {
		gopodOllamaAsk, gopodOpenerSayLine = ask, say
		gopodExperiencePlayedAt.Delete("bingo")
		gopodExperiencePlayedAt.Delete("fart_joke")
	}()
	var prompts []string
	gopodOllamaAsk = func(prompt string, _ int, _ float64) string {
		prompts = append(prompts, prompt)
		return "\"Payback time, bro.\""
	}
	var said []string
	gopodOpenerSayLine = func(who, line string) { said = append(said, who+": "+line) }
	find := func(name string) *gopodExperience {
		for _, e := range gopodExperienceList() {
			if e.Name == name {
				return e
			}
		}
		t.Fatalf("no %s experience", name)
		return nil
	}
	bingo, fart := find("bingo"), find("fart_joke")
	if bingo.Opener["fart_joke"] != "Brobot 1" || fart.Opener["bingo"] != "Brobot 2" {
		t.Fatalf("openers from the cards: bingo %v, fart joke %v", bingo.Opener, fart.Opener)
	}
	if gopodExperienceBySession("Bingo Test Live") != bingo || gopodExperienceBySession("Fart Joke Live") != fart {
		t.Fatal("the runs' session names don't find their experiences")
	}
	gopodExperiencePlayedAt.Delete("bingo")
	gopodExperiencePlayedAt.Delete("fart_joke")

	gopodOpenerSay(bingo) // first of the session: no opener
	if len(said) != 0 {
		t.Fatalf("first song opened with %q", said)
	}
	gopodExperiencePlayedAt.Store("fart_joke", time.Now())
	gopodOpenerSay(bingo) // the Fart Joke played last: Brobot 1's revenge
	if len(said) != 1 || said[0] != "Brobot 1: Payback time, bro." {
		t.Fatalf("bingo after the fart joke: %q", said)
	}
	if !strings.Contains(prompts[len(prompts)-1], "Brobot 1.") || !strings.Contains(prompts[len(prompts)-1], fart.PostAttitude["Brobot 1"]) {
		t.Errorf("Brobot 1's prompt lacks his fart joke attitude: %q", prompts[len(prompts)-1])
	}
	gopodExperiencePlayedAt.Store("bingo", time.Now())
	gopodOpenerSay(bingo) // again, right after itself: no opener
	if len(said) != 1 {
		t.Fatalf("bingo after bingo opened with %q", said[1:])
	}
	gopodOpenerSay(fart) // the Bingo test played last: Brobot 2's revenge
	if len(said) != 2 || !strings.HasPrefix(said[1], "Brobot 2: ") {
		t.Fatalf("fart joke after bingo: %q", said)
	}
}
