package wirepod_ttr

import (
	"strings"
	"testing"
	"time"
)

func gopodTestBrainRecs(recs ...gopodBrainRecord) {
	gopodBrainChain.Lock()
	for i := range recs {
		recs[i].Seq = i + 1
		if recs[i].Kind == "" {
			recs[i].Kind = "answer"
		}
	}
	gopodBrainChain.recs = recs
	gopodBrainChain.Unlock()
}

// TestArrange: Arrange orders the thoughts for this point in the chat; CHATTED ALREADY says the
// newest recalled line another persona said, to add to it, not say it again; an unrelated line
// stays out.
func TestArrange(t *testing.T) {
	bc := gopodBrobotsSettings.BrainChain
	if bc.ArrangeLine == "" || bc.ChattedYes == "" || bc.ArrangeChat == "" {
		t.Fatalf("brain_chain arrange settings from the cards: %q %q %q", bc.ArrangeLine, bc.ChattedYes, bc.ArrangeChat)
	}
	gopodBrainReset()
	defer gopodBrainReset()
	gopodTestBrainRecs(
		gopodBrainRecord{To: "Brobot 2", Question: "what is the paradise song", Full: "Paradise is our song."},
		gopodBrainRecord{To: "Brobot 1", Question: "how warm is the kitchen", Full: "Warm enough."},
		gopodBrainRecord{To: "Brobot 2", Question: "tell me about the cubes", Full: "The cubes light up blue."},
	)
	text := gopodBrainText("Brobot 1", "more about the paradise song")
	for _, want := range []string{"#1 ", `just said: "Paradise is our song."`, "don't say it again"} {
		if !strings.Contains(text, want) {
			t.Fatalf("brain is missing %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "#2 ") || strings.Contains(text, "cubes") {
		t.Fatalf("an unrelated line leaked into the brain:\n%s", text)
	}
	// the recalled answer is his own: nothing to "not repeat"
	if text := gopodBrainText("Brobot 2", "more about the paradise song"); strings.Contains(text, "don't say it again") || !strings.Contains(text, bc.ChattedNo) {
		t.Fatalf("his own answer given back as 'just said', or no CHATTED ALREADY: no:\n%s", text)
	}
	// TO ADD: chatted, no point left - a riff; a point given - that point, in full
	if !strings.Contains(text, bc.ToAddRiff) {
		t.Fatalf("chatted with no point - want %q:\n%s", bc.ToAddRiff, text)
	}
	if topic, n, total, ok := gopodGivenParts("holocaust_education 2/3"); !ok || n != "2" || total != "3" || topic == "" {
		t.Fatalf("a given point's parts: %q %q %q %v", topic, n, total, ok)
	}
	// WHY: a line called up, not asked before word for word - a topic or just chatting
	if !strings.Contains(text, "WHY: ") {
		t.Fatalf("no WHY line:\n%s", text)
	}
	// the bubble shows the same two lines his brain got, for this question only
	b := strings.Join(gopodBrainBubbleLines("Brobot 1", "more about the paradise song"), "\n")
	if !strings.Contains(b, "CHATTED ALREADY: yes") || !strings.Contains(b, bc.ToAddRiff) || !strings.Contains(b, "WHY: ") {
		t.Fatalf("bubble without the recall lines:\n%s", b)
	}
	if b := strings.Join(gopodBrainBubbleLines("Brobot 1", "something else"), "\n"); strings.Contains(b, "CHATTED ALREADY") {
		t.Fatalf("another question's recall lines in the bubble:\n%s", b)
	}
	// the order: the recalled lines, the most words in common first
	recalled := []gopodBrainRecord{{Seq: 1, Question: "the paradise song"}, {Seq: 4, Question: "paradise"}}
	line := gopodBrainArrange("Brobot 1", "the paradise song", map[string]string{"{fact}": "a fact"}, recalled)("", "")
	if want := bc.ArrangeFact + bc.ArrangeThen + "#1" + bc.ArrangeThen + "#4"; !strings.Contains(line, want) {
		t.Fatalf("arrange %q, want the order %q", line, want)
	}
	if line := gopodBrainArrange("Brobot 1", "hi", map[string]string{"{fact}": "a fact"}, nil)("", ""); line != "" {
		t.Fatalf("one thought, nothing said - no arrange line, got %q", line)
	}
}

// TestChimePick: the brother chimes in when the answer names him or the ask calls up a line he
// answered; not on his own answer, not on an unrelated ask.
func TestChimePick(t *testing.T) {
	recs := []gopodBrainRecord{
		{Seq: 1, To: "Brobot 2", Question: "tell me about the cubes", Full: "They light up.", Kind: "answer"},
		{Seq: 2, To: "Brobot 1", Question: "what's new", Full: "Brobot 2 has news on that.", Kind: "answer"},
	}
	if !gopodChimePick("Brobot 2", "what's new", recs) {
		t.Fatal("the answer names him - he should chime in")
	}
	recs[1].Full = "Nothing much."
	if !gopodChimePick("Brobot 2", "the cubes again, how bright", recs) {
		t.Fatal("the ask calls up his cubes answer - he should chime in")
	}
	if gopodChimePick("Brobot 2", "how is the weather", recs) {
		t.Fatal("unrelated ask, not named - he stays quiet")
	}
	if gopodChimePick("Brobot 1", "the cubes again", recs) {
		t.Fatal("the newest answer is his own - no chime")
	}
}

// TestBrainRecallWholeSession: the brain scans the last recent_minutes first; nothing there, the
// whole session (deep_minutes) - a line from 40 minutes ago comes back, a newer unrelated one doesn't.
func TestBrainRecallWholeSession(t *testing.T) {
	bc := gopodBrobotsSettings.BrainChain
	if bc.DeepMinutes < 120 || bc.RecentMinutes >= bc.DeepMinutes {
		t.Fatalf("recent %v min, then the whole session %v min", bc.RecentMinutes, bc.DeepMinutes)
	}
	gopodBrainReset()
	defer gopodBrainReset()
	old := time.Now().Add(-40 * time.Minute).Format(time.RFC3339)
	gopodTestBrainRecs(
		gopodBrainRecord{To: "Brobot 2", Question: "what is the paradise song", Full: "Paradise is our song.", At: old},
		gopodBrainRecord{To: "Brobot 1", Question: "how warm is the kitchen", Full: "Warm enough.", At: time.Now().Format(time.RFC3339)},
	)
	text := gopodBrainText("Brobot 1", "more about the paradise song")
	if !strings.Contains(text, "Paradise is our song.") || strings.Contains(text, "kitchen") {
		t.Fatalf("the whole session's line not recalled, or an unrelated one leaked:\n%s", text)
	}
}
