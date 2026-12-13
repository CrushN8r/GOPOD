package wirepod_ttr

import "testing"

// Arrange (thinking process 3): the flat line is the card's own sentence, cut at a sentence end; a
// label or a list is never said - the model gets those as facts.
func TestArrangeFlatLine(t *testing.T) {
	for _, c := range []struct{ fact, want string }{
		{"Master CrushN8r owns GOPOD and steers it. Goverlord runs the company. Its topics: a, b.", "Master CrushN8r owns GOPOD and steers it. Goverlord runs the company."},
		{"Ron's nightlife days: bars, clubs, packed rooms, lights and cameras", ""},
		{"Brobot Bingo Live Hosting: Chocolate Bingo too! , Merch too!", ""},
		{"bingo | seniors' nights | merch", ""},
		{"We host bingo nights for seniors and kids. Which one?.", "We host bingo nights for seniors and kids. Which one?"},
	} {
		if got := gopodArrange(c.fact); got != c.want {
			t.Errorf("gopodArrange(%q) = %q, want %q", c.fact, got, c.want)
		}
	}
	if gopodBrobotsSettings.Arrange.MaxChars <= 0 || gopodBrobotsSettings.Arrange.Note == "" {
		t.Fatal("the arrange card lines are missing (brobot-answers.md, Arrange)")
	}
}
