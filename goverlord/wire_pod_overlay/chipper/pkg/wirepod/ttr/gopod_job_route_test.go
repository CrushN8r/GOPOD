package wirepod_ttr

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestJobRouteThreeStrikes: CAMEO asked about the weather - the GOPOD rep's job - once names the
// rep, twice the rep and README.md, a third time hands the line to the rep, whose look-up is
// README.md's welcome.
func TestJobRouteThreeStrikes(t *testing.T) {
	bc := &gopodBrobotsSettings.BrainChain
	if bc.RouteRep == "" || bc.RouteOther == "" || bc.RouteAgain == "" || bc.RouteWelcome == "" {
		t.Fatal("brain_chain.route_* lines are needed (Goverlord's card)")
	}
	bc.RouteHandoff = "" // said on the third strike - not in a test
	gopodJobRouteReset()
	defer gopodJobRouteReset()
	q := "what's the weather like today?"
	if owner := gopodAnyOwner(q); owner != "Brobot 1" {
		t.Fatalf("the weather's owner = %q, want Brobot 1 (weather.md's owner line)", owner)
	}
	if who := gopodJobRoute("CAMEO", q); who != "CAMEO" {
		t.Fatalf("strike 1: %q answers, want CAMEO", who)
	}
	if n := gopodJobRouteNote("CAMEO"); !strings.Contains(n, "Brobot 1") || !strings.Contains(n, "Not my job") {
		t.Fatalf("strike 1 ROUTE line: %q", n)
	}
	gopodJobRoute("CAMEO", q)
	if n := gopodJobRouteNote("CAMEO"); !strings.Contains(n, "README.md") {
		t.Fatalf("strike 2 ROUTE line: %q", n)
	}
	if who := gopodJobRoute("CAMEO", q); who != "Brobot 1" {
		t.Fatalf("strike 3: %q answers, want Brobot 1", who)
	}
	fact, sources := gopodLookupFact("Brobot 1", q)
	if len(sources) == 0 || !strings.EqualFold(sources[0], "README.md") || !strings.Contains(fact, "welcome") {
		t.Fatalf("strike 3's look-up: %v / %q - want README.md's welcome", sources, fact)
	}
	if who := gopodJobRoute("CAMEO", "how do I contact you?"); who != "CAMEO" || gopodJobRouteNote("CAMEO") != "" {
		t.Fatalf("contact info to CAMEO: %q answers, ROUTE %q", who, gopodJobRouteNote("CAMEO"))
	}
	gopodJobRoute("PLAYHEAD", "Tell me about your interns")
	if n := gopodJobRouteNote("PLAYHEAD"); n != "" {
		t.Fatalf("PLAYHEAD on his interns got a ROUTE line: %q", n)
	}
	// a stranger's game question to a non-rep: the game's cards are the GOPOD reps' job
	gopodJobRoute("CHALK", "how do I start?")
	if n := gopodJobRouteNote("CHALK"); !strings.Contains(n, bc.RouteRep) || !strings.Contains(n, "Not my job") {
		t.Fatalf("CHALK on how to start, ROUTE line: %q", n)
	}
	// a game card beside a rule card is still the reps' job
	gopodJobRoute("PLAYHEAD", "tell me about bingo")
	if n := gopodJobRouteNote("PLAYHEAD"); !strings.Contains(n, "Not my job") {
		t.Fatalf("PLAYHEAD on bingo, ROUTE line: %q", n)
	}
}

// TestContactLine: a contact or booking ask gets the contact line, a keeping-up ask the keep-up
// line, word for word, from any persona - after his own line, once.
func TestContactLine(t *testing.T) {
	gy := gopodBrobotsSettings.GopodYourselfQr
	line := gy.ContactLine
	if line == "" || gopodContactAddress(line) == "" || gy.KeepUpLine == "" {
		t.Fatal("gopod_yourself_qr.contact_line with an email and keep_up_line are needed (gopod_yourself_qr.md)")
	}
	for _, q := range []string{"how do I contact you?", "who do I talk to about booking GOPOD?", "can I hire the Brobots?"} {
		if got := gopodYourselfStitch(q, "Sure thing!"); !strings.HasPrefix(got, "Sure thing!") || !strings.HasSuffix(got, line) {
			t.Fatalf("%q: %q", q, got)
		}
	}
	if got := gopodYourselfStitch("how do I contact you?", "Mail "+gopodContactAddress(line)+" anytime."); strings.Contains(got, line) {
		t.Fatalf("contact line said twice: %q", got)
	}
	for _, q := range []string{"Brobot 2, how do I keep up with you guys?", "how do I subscribe?"} {
		if got := gopodYourselfStitch(q, "Oh yeah!"); !strings.HasPrefix(got, "Oh yeah!") || !strings.HasSuffix(got, gy.KeepUpLine) {
			t.Fatalf("%q: %q", q, got)
		}
	}
	if got := gopodYourselfStitch("what's the weather?", "Sunny."); got != "Sunny." {
		t.Fatalf("weather got a golden line: %q", got)
	}
}

// the chain of command is the company's folder tree: KEYS (the gomad folder) is over every persona
// in gomads/, and whoever is over the owner answers the line himself.
func TestChainBelowFromTree(t *testing.T) {
	keys := gopodBrobotsSettings.SystemBubble.VoicePersona
	below := gopodChainBelow(keys)
	for who := range gopodBrobotsSettings.HostPersonas {
		if who != keys && who != gopodGoverlordHost && !below[who] {
			t.Errorf("%s isn't under %s", who, keys)
		}
	}
	if below[gopodGoverlordHost] || gopodChainBelow("CHALK")[keys] {
		t.Error("the chain runs down, never up")
	}
	for _, g := range []string{"INTEL 404 PNFH", "INTEL 404 PNFT"} {
		if who := gopodAnyNamed(g); gopodChainBelow("GEMMA")[who] {
			t.Errorf("%s answers to KEYS, not GEMMA", g)
		}
	}
	if who := gopodJobRoute(keys, "tell me about bingo"); who != keys || gopodJobRouteNote(keys) != "" {
		t.Errorf("%s hands off: %s %q", keys, who, gopodJobRouteNote(keys))
	}
}

// the company folders and the job cards agree: whoever is assigned a folder answers, on his job
// card, to someone assigned the nearest folder above it.
func TestFoldersAgreeWithJobCards(t *testing.T) {
	assigned := map[string][]string{} // folder -> its personas
	root := filepath.Join(gopodTopicRoot(), "company")
	filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || !d.IsDir() {
			return nil
		}
		if strings.HasPrefix(d.Name(), "_") {
			return fs.SkipDir
		}
		data, _ := os.ReadFile(filepath.Join(path, "README.md"))
		for _, line := range strings.Split(string(data), "\n") {
			if strings.TrimSpace(line) == "---" {
				break
			}
			if k, v, ok := gopodTopicHeadKV(strings.TrimSpace(line)); ok && k == "assigned to" {
				for _, n := range strings.Split(v, ",") {
					if p := gopodAnyNamed(n); p != "" {
						assigned[path] = append(assigned[path], p)
					}
				}
			}
		}
		return nil
	})
	checked := 0
	for dir, people := range assigned {
		var bosses []string
		for up := filepath.Dir(dir); strings.HasPrefix(up, root) && bosses == nil; up = filepath.Dir(up) {
			bosses = assigned[up]
		}
		if bosses == nil {
			continue
		}
		for _, p := range people {
			ok := false
			for _, b := range bosses {
				ok = ok || gopodChainBelow(b)[p]
			}
			if !ok {
				t.Errorf("%s sits in %s, under %v, but his job card doesn't answer to them", p, dir, bosses)
			}
			checked++
		}
	}
	if checked < 10 {
		t.Errorf("only %d folder assignments checked", checked)
	}
}

// a question about the one asked is answered from his own cards; a part still "(to come)" is the
// nothing-found line; a question not about him is the look-up's.
func TestSelfSectionFact(t *testing.T) {
	nothing := gopodBrobotsSettings.BrainChain.NothingFoundLine
	if f, ok := gopodSelfSectionFact("CHALK", "what is your history?"); !ok || !strings.Contains(f, "News Anchors") {
		t.Errorf("CHALK's history: %v %q", ok, f)
	}
	if f, ok := gopodSelfSectionFact("DOC", "who answers to you?"); !ok || f != nothing || nothing == "" {
		t.Errorf("DOC's (to come): %v %q", ok, f)
	}
	if _, ok := gopodSelfSectionFact("CHALK", "what is GOPOD?"); ok {
		t.Error("what is GOPOD? isn't about CHALK")
	}
}

// asked about himself - his name, his job - a persona answers from his own cards: no "Not my job", no
// Brobot's card; the Brobots keep theirs.
func TestAskedAboutSelf(t *testing.T) {
	if strings.TrimSpace(gopodBrobotsSettings.BrainChain.SelfAsks) == "" {
		t.Fatal("brain_chain.self_asks is needed (Goverlord's card)")
	}
	gopodJobRouteReset()
	defer gopodJobRouteReset()
	for who := range gopodBrobotsSettings.HostPersonas {
		if gopodIsBrobotBody(who) || gopodPersonaProfileFile(who) == "" {
			continue
		}
		for _, q := range []string{"What do you do here?", "what's your job?", "what is your name?"} {
			if to := gopodJobRoute(who, q); to != who || gopodJobRouteNote(who) != "" {
				t.Errorf("%s, %q: %s answers, ROUTE %q", who, q, to, gopodJobRouteNote(who))
			}
			title := strings.TrimSpace(gopodBrainCardPart(who, "My job title"))
			f, ok := gopodSelfSectionFact(who, q)
			if !ok || title == "" || !strings.Contains(f, title) || strings.Contains(f, "two brother") || strings.Contains(f, "{") {
				t.Errorf("%s, %q: fact %v %q, job title %q", who, q, ok, f, title)
			}
			if src := gopodBrainSources(who, q); !strings.Contains(src, "-job.md") || strings.Contains(src, "who_we_are") {
				t.Errorf("%s, %q: looked up %q", who, q, src)
			}
		}
	}
	if gopodAsksSelf("Brobot 1", "What do you do here?") || gopodAsksSelf("CAMEO", "tell me about bingo") {
		t.Error("the Brobots' own card, and a topic, aren't self asks")
	}
}

// where we are and the mood - his brain bubble's WHERE line - reach a persona's LLM too, once.
func TestAuraReachesPersona(t *testing.T) {
	aura := gopodBrainAuraLine("CAMEO", "What do you do here?")
	if !strings.Contains(aura, "live at GOPOD") {
		t.Fatalf("CAMEO's WHERE line: %q", aura)
	}
	all := ""
	for _, m := range gopodPersonaMessages("CAMEO", "What do you do here?") {
		all += m["content"] + "\n"
	}
	if n := strings.Count(all, "WHERE: "); n != 1 {
		t.Errorf("WHERE said %d times to CAMEO's LLM, want once", n)
	}
}

// "anything to add?" to a persona: the last answer in the chat is there to add to, whole, with his
// own job - never the Brobots' card; a topic named with it keeps its own card.
func TestAnythingToAdd(t *testing.T) {
	gopodBrainReset()
	defer gopodBrainReset()
	said := "I'm Git Repo, a Cozmo intern here at GOPOD. We build and demo our own software, live, in the room, for anyone who walks in and asks us a question. My job is the hardware: I watch the USB ports."
	gopodBrainAdd("CHALK", "what's on the board?", "answer", "The QR code is up.")
	gopodBrainAdd("GIT REPO", "tell me about your company", "answer", said)
	for _, q := range []string{"hey Chammy! Anything to add?", "Cameo, what do you think?"} {
		if who := gopodJobRoute("CAMEO", q); who != "CAMEO" || gopodJobRouteNote("CAMEO") != "" {
			t.Errorf("%q: %s answers, ROUTE %q", q, who, gopodJobRouteNote("CAMEO"))
		}
		brain := gopodBrainText("CAMEO", q)
		if !strings.Contains(brain, "I watch the USB ports") || strings.Contains(brain, "The QR code is up") {
			t.Errorf("%q: the last answer, and only it: %s", q, brain)
		}
		if strings.Contains(brain, "brothers") || !strings.Contains(brain, "FACT: ") || !strings.Contains(brain, "captions") {
			t.Errorf("%q: his own job, not the brothers card: %s", q, brain)
		}
	}
	if gopodAsksSelf("CAMEO", "what do you think about chocolate bingo?") {
		t.Error("a topic in the line keeps its own card")
	}
	if gopodAsksSelf("Brobot 1", "anything to add?") {
		t.Error("the Brobots keep the brothers card")
	}
}
