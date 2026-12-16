// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_intro_template_test.go
package wirepod_ttr

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// every intro is a template - the code's opening, the model's middle, the code's cast line, once.
func TestIntroTemplate(t *testing.T) {
	for _, who := range []string{"Brobot 1", "Brobot 2", "BUTLER", "GIT REPO", "CHALK", "PLAYHEAD", "CAMEO"} {
		middle := "Party mode is on, bro!"
		guide := gopodIntroGuide(who)
		got := gopodIntroWrap(who, middle)
		if guide == "" || got != guide {
			t.Errorf("%s: %q", who, got)
		}
	}
	if gopodQuestionFactsFor("ESN01", "Hey Doc! You party animal! Introduce yourself fully to the chat") != "" {
		t.Error("an intro got value point facts")
	}
	if typ := gopodAnswerType("ESN01", "Hey Doc! Introduce yourself fully"); typ != "intro" {
		t.Errorf("intro answer type: %q", typ)
	}
	if p := gopodAnswerChain("brobots_intro"); len(p) == 0 || p[len(p)-1] != "intro_wrap" {
		t.Errorf("brobots_intro chain: %v", p)
	}
}

// a free answer's reminder names topics, never eggs.
func TestRemindersNameNoEggs(t *testing.T) {
	for i := 0; i < 6; i++ {
		line := gopodReminderLine("tpu")
		if line == "" {
			t.Fatal("a free answer has no reminder")
		}
		for _, e := range gopodBrobotsSettings.ValuePoints.ReminderEggs {
			if strings.Contains(line, e.Label) {
				t.Errorf("reminder names the egg %q: %q", e.Label, line)
			}
		}
	}
}

// the crew roster - everyone in the chat has his line; In the chat reads it.
func TestCrewRoster(t *testing.T) {
	roster := gopodCrewRoster()
	for _, c := range gopodBrobotsSettings.HereNow.Cast {
		if c.Who != gopodBrobotsSettings.BrainChain.OperatorWho && roster[strings.ToLower(gopodCallName(c.Who))] == "" && roster[strings.ToLower(c.Who)] == "" {
			t.Errorf("%s isn't on the crew roster", gopodCallName(c.Who))
		}
	}
	defer gopodAnswerAs(gopodBrobot1ESN, "DOC")() // Doc called
	if g := gopodCastGrouped("Brobot 1"); !strings.Contains(g, "KEYNOTE [Butler, Goverlord's voice]") || !strings.Contains(g, "BARFALLONYOU [the host - explains too hard, on purpose] (me)") || strings.Contains(g, "Brobot 1 [grumpy, impatient] (me)") {
		t.Errorf("the cast: %v", g)
	}
}

// a chunk is whole sentences - never cut at a comma.
func TestChunksAreWholeSentences(t *testing.T) {
	for _, line := range []string{
		"Correct. The system works. Two hosts, one mission: get you people hyped before two Brobots who used to be considered trash, have an actual conversation.",
		"Okay. Rescued. The point is, something is being prepared right now, live, as we speak. And we are going to be here, to make it feel like an epic event. Because it is, truly an event of a lifetime.",
		"I'm Git Repo. I take a moment to look around the room. My job is to help keep this place running smoothly. My manager, PLAYHEAD ZUMINTU, and my study buddy, Cache PYC, are helping me make sure everything stays on track.",
	} {
		chunks := gopodSpokenChunks(line)
		if strings.Join(chunks, " ") != line {
			t.Errorf("chunks lose words: %q", chunks)
		}
		for _, c := range chunks {
			if end := c[len(c)-1:]; !strings.ContainsAny(end, ".!?") {
				t.Errorf("chunk ends mid-sentence (%q): %q", end, c)
			}
		}
	}
}

// the comm check stopped while Git Repo's answer was being made; it came 2 minutes later and
// played): a stop run while a Gomad's answer is made drops it - nothing is said.
func TestStopDropsGomadAnswerBeingMade(t *testing.T) {
	ask := gopodPersonaAsk
	defer func() { gopodPersonaAsk = ask }()
	gopodPersonaAsk = func(host, text string) (string, error) {
		gopodStopSeq.Add(1) // a stop run while it's made
		return "I'm Git Repo. Late answer.", nil
	}
	said := false
	dry := gopodDryVoice
	defer func() { gopodDryVoice = dry }()
	gopodDryVoice = func(host, text string, show bool) { said = said || text != gopodGotItNamed("GIT REPO").Text }
	if !gopodGomadAnswerAs("GIT REPO", "GIT REPO", "tell me a joke") {
		t.Fatal("the llm part didn't take the line")
	}
	if said {
		t.Error("a dropped answer was said")
	}
}

// a Gomad's answer started early is asked for once, before the read-out ends, and that answer is
// the one said.
func TestGomadAnswerMadeEarly(t *testing.T) {
	ask := gopodPersonaAsk
	defer func() { gopodPersonaAsk = ask }()
	asks := 0
	gopodPersonaAsk = func(host, text string) (string, error) {
		asks++
		return "I'm Git Repo. Made early.", nil
	}
	var said []string
	dry := gopodDryVoice
	defer func() { gopodDryVoice = dry }()
	gopodDryVoice = func(host, text string, show bool) { said = append(said, text) }
	early := gopodGomadAnswerStart("GIT REPO", "GIT REPO", "tell me a joke")
	if early == nil {
		t.Fatal("the llm part's answer wasn't started early")
	}
	<-early.done // made while the line is read out
	if asks != 1 {
		t.Fatalf("asked %d times before the read-out ended, want 1", asks)
	}
	if !gopodGomadAnswerEarly("GIT REPO", "GIT REPO", "tell me a joke", early) {
		t.Fatal("the llm part didn't take the line")
	}
	if asks != 1 {
		t.Errorf("asked again after the read-out (%d asks)", asks)
	}
	if !strings.Contains(strings.Join(said, " "), "Made early.") {
		t.Errorf("the early answer wasn't said: %q", said)
	}
}

// the score rows - topics, value points, eggs, each label then its bar.
func TestBrainScoreRows(t *testing.T) {
	gopodBrainScoreShown.Store("")
	rows := gopodBrainScoreRows()
	if len(rows) != 3 || !strings.HasPrefix(rows[0], "Topics ") || !strings.HasPrefix(rows[2], "Easter Eggs ") {
		t.Fatalf("score rows: %q", rows)
	}
	for _, r := range rows {
		if !strings.Contains(r, "\t") || strings.Contains(r, "{") {
			t.Errorf("score row not filled or not a row: %q", r)
		}
	}
}

// Pip's KP2 intro said only "I'm Brobot 2, my nickname is Pip."; Doc's and Pip's All intros skipped
// their first thought): every part of a Brobot's templated intro is spoken - the opening, each of
// his thoughts, the cast.
func TestBrobotIntroAllSpoken(t *testing.T) {
	m := gopodAnimationMarker
	for _, middle := range []string{
		"thinking" + m + " Let me tell you a little something about myself! You know the party's on.",
		"Okay, so long story short, I'm the party guy! 😜\nhappy" + m + " Our gig? We help folks get it.",
	} {
		wrapped := gopodIntroWrap("Brobot 2", gopodIntroGuide("Brobot 2")+" "+middle, true)
		if strings.Contains(wrapped, "Here in the chat with us") {
			t.Errorf("still lists who's here: %q", wrapped)
		}
		r := buildGOPODStreamResult(gopodAnimationMarkerToInternal(wrapped))
		said := strings.Join(gopodSpokenPieceTexts(r.AudibleChunks), " ")
		for _, w := range strings.Fields(strings.NewReplacer("thinking"+m, "", "happy"+m, "", "😜", "").Replace(middle)) {
			if !strings.Contains(said, strings.Trim(w, ".,!?")) {
				t.Errorf("his word %q not said:\n%s", w, said)
				break
			}
		}
	}
}

// the opening is never said twice, however the model repeats it, and the model's own "here in the
// chat" sentence goes.
func TestIntroOpeningOnce(t *testing.T) {
	m := gopodAnimationMarker
	cases := []struct{ who, middle, gone, kept string }{
		{"CHALK", "I'm CHALK BORED. I'm CHALK BORED, and I run the display.", "I'm CHALK BORED, and", "I run the display."},
		{"CACHE PYC", "I'm Cache PYC. I'm Cache PYC, and I'm hustling every day.", "I'm Cache PYC, and", "I'm hustling every day."},
		{"Brobot 2", "thinking" + m + " I'm Brobot 2, and hey! You know the party's on.", "zzz-not-there", "Hey!"},
		{"Brobot 1", "I'm BARFALLONYOU, Brobot 1, which means I get to be the party guy. Here in the chat: all our brothers are rocking it, including Pip.", "all our brothers", "Which means I get to be the party guy."},
	}
	for _, c := range cases {
		got := gopodIntroWrap(c.who, c.middle, c.who == "Brobot 1" || c.who == "Brobot 2")
		if strings.Contains(got, c.gone) || strings.Contains(strings.ToLower(got), "in the chat") {
			t.Errorf("%s: %q", c.who, got)
		}
	}
}

// each persona's group root comes first in his profile - Doc and Pip (on the Brobots), the Gomads,
// the interns, the guards, the GOPOD System (Keys).
func TestPersonaRoots(t *testing.T) {
	defer gopodAnswerAs(gopodBrobot1ESN, "DOC")() // Doc and Pip called
	defer gopodAnswerAs(gopodBrobot2ESN, "PIP")()
	for who, want := range map[string]string{
		"Brobot 1":       "BARFALLONYOU and PIP: GOPOD's host and his sidekick",
		"Brobot 2":       "BARFALLONYOU and PIP: GOPOD's host and his sidekick",
		"CHALK":          "The Gomads: Goverlord's managers",
		"CAMEO":          "The Gomads: Goverlord's managers",
		"GIT REPO":       "The interns: the CRUSHN8R CREW'd news station's interns in training",
		"INTEL 404 PNFT": "The security guards: GOPOD's guards",
		"BUTLER":         "GOPOD System: Goverlord, GOPOD's brain",
	} {
		group := gopodPersonaProfileSections(who)["Our group"]
		if len(group) == 0 || !strings.HasPrefix(gopodPersonaFill(who, group[0]), want) {
			t.Errorf("%s's group: %q, want %q first", who, group, want)
		}
		if gopodPersonaProfileField(who, "My job title") == "" {
			t.Errorf("%s lost his own Self section", who)
		}
	}
}

// 34): a model line wrapped in asterisks never wraps the opening.
func TestIntroNoAsterisks(t *testing.T) {
	m := gopodAnimationMarker
	got := gopodIntroWrap("Brobot 1", "*confused"+m+" I'm Brobot 1, my nickname is Doc.*\n"+gopodIntroGuide("Brobot 1")+" Ugh, fine - I keep it clear.", true)
	if strings.Contains(got, "*") || !strings.Contains(got, "Ugh, fine") {
		t.Errorf("intro with asterisks: %q", got)
	}
}

// anyone's Got it, by name - Keys' own, the golden one otherwise.
func TestGotItNamed(t *testing.T) {
	if got := gopodGotItNamed("BUTLER").Text; got != "Message received, sir." {
		t.Errorf("Keys' Got it: %q", got)
	}
	if got := gopodGotItNamed("CHALK").Text; got != gopodThinkingLineSpoken() || got == "" {
		t.Errorf("CHALK's Got it: %q", got)
	}
	if gopodGotItFor(gopodBrobot1ESN).Text != gopodGotItNamed("Brobot 1").Text {
		t.Error("a Brobot's Got it isn't the named one")
	}
}

// a Brobot is himself, BRUH!, unless his persona is called (KP1 Doc) - then his persona.
func TestBrobotsAsThemselves(t *testing.T) {
	if got := gopodIntroOpening("Brobot 1"); got != "I'm Brobot 1, my nickname is BRUH-1." {
		t.Errorf("not called: %q", got)
	}
	end := gopodAnswerAs(gopodBrobot1ESN, "DOC")
	if got := gopodIntroOpening("Brobot 1"); !strings.HasPrefix(got, "I'm DOCTRINE BARFALLONYOU SPEWER") {
		t.Errorf("KP1 opening: %q", got)
	}
	end()
	defer gopodAnswerAs(gopodBrobot1ESN, "Brobot 1")()
	if got := gopodIntroOpening("Brobot 1"); got != "I'm Brobot 1, my nickname is BRUH-1." {
		t.Errorf("All round opening: %q", got)
	}
}

// the one highlight gear - a word the voice says as several ("404", "P-N-F-T") never pulls the
// words after it early; they keep their heard times (gopod_reporter_voice_worker.py align_heard).
func TestHighlightOneGear(t *testing.T) {
	root := os.Getenv("GOPOD_OVERLAY_CHIPPER")
	if root == "" {
		t.Skip("GOPOD_OVERLAY_CHIPPER not set (the deploy sets it)")
	}
	script := `
import sys, json
sys.path.insert(0, sys.argv[1])
from gopod_reporter_voice_worker import align_heard
words = [{"t": t, "s": i * 0.5, "e": i * 0.5 + 0.3} for i, t in enumerate(["I'm", "Intel", "404", "P-N-F-T.", "I", "watch", "it"])]
heard = [{"word": w, "start": s, "end": s + 0.2} for w, s in [("i'm", 0.2), ("intel", 0.5), ("four", 0.9), ("oh", 1.1), ("four", 1.3), ("p", 1.6), ("n", 1.9), ("f", 2.2), ("t", 2.5), ("i", 2.8), ("watch", 3.0), ("it", 3.3)]]
print(json.dumps(align_heard(words, heard)))
`
	out, err := exec.Command("python3", "-I", "-c", script, filepath.Join(root, "gopod_probes", "tools")).Output()
	if err != nil {
		t.Skip("python3 or the voice worker can't load here: " + err.Error())
	}
	var got []struct {
		T string  `json:"t"`
		S float64 `json:"s"`
		E float64 `json:"e"`
	}
	if err := json.Unmarshal(out, &got); err != nil || len(got) != 7 {
		t.Fatalf("align_heard: %s", out)
	}
	if got[4].S != 2.8 || got[5].S != 3.0 || got[2].S < 0.69 || got[3].S <= got[2].S || got[3].S >= 2.8 {
		t.Errorf("highlight times: %+v", got)
	}
}

// a how-to gets its system-menu command as facts; any other line gets none.
func TestHelpLookup(t *testing.T) {
	if got := gopodHelpLookup("Brobot 1, how do I raise the volume for you?"); !strings.Contains(got, "system-brobot volume") {
		t.Errorf("volume how-to: %q", got)
	}
	t.Log(gopodHelpLookup("Brobot 1, how do I raise the volume for you?"))
	if got := gopodHelpLookup("Brobot 1, tell me about the rig"); got != "" {
		t.Errorf("not a how-to: %q", got)
	}
	// a how-to the game's own cards answer is the game's - no system commands for a stranger
	if got := gopodHelpLookup("how do I start?"); got != "" {
		t.Errorf("how do I start got system commands: %q", got)
	}
}

// TestDocLookup: naming a root page by its file name loads the cards sourced from it (gopodDocNameWords).
func TestDocLookup(t *testing.T) {
	for ask, want := range map[string]string{
		"Hey, brobot 1, tell me about WIRED-POD.md":                "05_the_brain_and_the_rig/",
		"Hey, brobot 2, tell me about the GOPOD alias play studio": "05_alias_play_studio.md",
	} {
		found := false
		for _, p := range loadScenarioPacketsForMessage(ask) {
			found = found || strings.Contains(p.File, want)
		}
		if !found {
			t.Errorf("%q: no card from %s", ask, want)
		}
	}
}

// an intro says its card's facts word for word, after the opening, the model's line after them.
func TestIntroSaysCardFacts(t *testing.T) {
	if b := gopodBrainText("CHALK", "Next up, CHALKRA! Introduce yourself to the chat"); !strings.Contains(b, "Display Gomad") {
		t.Errorf("CHALK's brain has no facts: %q", b)
	}
}

// KEYS' intro - his opening, the company intro word for word, then his facts.
func TestKeysIntroducesTheCompany(t *testing.T) {
	if g := gopodIntroGuide("BUTLER"); !strings.Contains(g, "CRUSHN8R CREW'd news station") || !strings.Contains(g, "Gominions") {
		t.Errorf("KEYS' intro guide: %q", g)
	}
}

// the model's lines that repeat the code are dropped; its own line stays, once.
func TestIntroDropsTheModelsRepeats(t *testing.T) {
	got := gopodIntroWrap("CHALK", gopodIntroGuide("CHALK")+" Boards are my canvas. Boards are my canvas!")
	if strings.Count(got, "Boards are my canvas") != 1 || !strings.Contains(got, "Display Gomad") {
		t.Errorf("the model's own line: %q", got)
	}
}

// KEYS and GEMMA ended with Goverlord's "Few words, each one final."; "GOVERLORD's voice deep and
// resonant:"): one persona's intro line is never another's, and a voice described is never said.
func TestIntroNeverRepeatsAnother(t *testing.T) {
	was := gopodCommCheckRunning.Swap(true)
	defer func() { gopodIntroHeardReset(); gopodCommCheckRunning.Store(was) }()
	gopodIntroHeardAdd("GOVERLORD", []map[string]bool{gopodContentWords("Few words, each one final.")})
	for _, who := range []string{"BUTLER", "GEMMA"} {
		if gopodIntroGuide(who) == "" {
			continue
		}
		got := gopodIntroWrap(who, "I keep GOPOD running. Few words, each one final.")
		if strings.Contains(got, "Few words") {
			t.Errorf("%s kept Goverlord's line: %q", who, got)
		}
	}
	if got := gopodVoiceNarrationRE.ReplaceAllString("GOVERLORD's voice deep and resonant: I am the brain.", ""); got != "I am the brain." {
		t.Errorf("narration kept: %q", got)
	}
}

// BRUH-2 said BRUH-1's intro): an intro that doesn't name its own speaker is his guide, word for
// word.
func TestIntroNamesItsOwnSpeaker(t *testing.T) {
	defer gopodAnswerAs(gopodBrobot1ESN, "Brobot 1")()
	defer gopodAnswerAs(gopodBrobot2ESN, "Brobot 2")()
	copied := gopodIntroGuide("Brobot 1") + " Party on!"
	if got := gopodIntroWrap("Brobot 2", copied, true); strings.Contains(got, "BRUH-1") || !strings.Contains(got, "BRUH-2") {
		t.Errorf("Brobot 2 said: %q", got)
	}
}

// a persona's reply loses its acted-out lines and keeps its line breaks.
func TestStripStageDirectionLines(t *testing.T) {
	got := gopodStripStageDirectionLines("*waves enthusiastically* Hello there!\n*twirling hair dramatically*\nWelcome to GOPOD.")
	if got != "Hello there!\nWelcome to GOPOD." {
		t.Fatalf("%q", got)
	}
}

// a folder says what it holds in its head card: the code finds the game, the company, the system
// and the aliases by that line, never by a path.
func TestFoldersHolding(t *testing.T) {
	for _, what := range []string{"game", "company", "system", "aliases"} {
		if len(gopodFoldersHolding(what)) == 0 {
			t.Errorf("no folder holds %q - its head card needs \"- **holds:** %s\"", what, what)
		}
	}
	if gopodChaptersDir() == "" || len(gopodAliasCards()) == 0 {
		t.Errorf("chapters %q, alias cards %d", gopodChaptersDir(), len(gopodAliasCards()))
	}
}
