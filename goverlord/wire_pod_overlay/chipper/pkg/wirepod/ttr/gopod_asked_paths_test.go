// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_asked_paths_test.go
package wirepod_ttr

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func gopodAskedTestFresh(t *testing.T) string {
	dir := t.TempDir()
	t.Setenv("GOPOD_RECORD_SESSION_DIR", dir)
	reset := func() {
		a := &gopodAsked
		a.Lock()
		a.loaded, a.since, a.paths, a.lastAsk, a.lastTurn = "", "", nil, "", 0
		a.Unlock()
	}
	reset()
	turn := gopodTurnNow.Load()
	t.Cleanup(func() { reset(); gopodTurnNow.Store(turn) }) // the next test finds no turn going
	return filepath.Join(dir, "most_asked.json")
}

// Every real question strengthens its topic's path; runs, checks, intros and thanks don't.
func TestAskedPathsCount(t *testing.T) {
	file := gopodAskedTestFresh(t)
	nextTurn := func() { gopodTurnNow.Add(1) }
	book := "How do I book the Brobots?"
	nextTurn()
	gopodAskedNote("Brobot 1", "Brobots, "+book, "answer", "Email us.")
	gopodAskedNote("Brobot 2", "Brobots, "+book, "answer", "Email us, bro.") // the same line, both answer: one ask
	nextTurn()
	gopodAskedNote("Brobot 1", "Brobot 1, how do i book the brobots", "answer", "Email us at the desk, right now.")
	nextTurn()
	gopodAskedNote("CAMEO", "Hey Cameo! What do you do here?", "answer", "Clips.")
	nextTurn()
	gopodAskedNote("CAMEO", "Do you sell purple elephants?", "answer", "No.")
	nextTurn()
	gopodAskedNote("CAMEO", "Introduce yourself", "intro", "Hi.")
	gopodAskedNote("CAMEO", "What do people ask us most?", "answer", "Booking.")
	gopodCommCheckRunning.Store(true)
	gopodAskedNote("CAMEO", book, "answer", "x")
	gopodCommCheckRunning.Store(false)
	gopodSession.Lock()
	gopodSession.run = &gopodRun{Name: "bingo", Kind: "song", Started: time.Now()}
	gopodSession.Unlock()
	gopodAskedNote("CAMEO", book, "answer", "x")
	gopodSession.Lock()
	gopodSession.run = nil
	gopodSession.Unlock()

	top, _ := gopodAskedTop(7)
	if len(top) != 3 || top[0].N != 2 || top[0].NoCard || len(top[0].Asks) != 1 || top[0].Asks[0].N != 2 {
		t.Fatalf("paths: %+v", top)
	}
	noCard, self := false, false
	for _, c := range top {
		noCard = noCard || c.NoCard && len(c.Asks) == 1 && c.Asks[0].Name == "Do you sell purple elephants?"
		self = self || strings.Contains(strings.ToUpper(c.Name), "CAMEO") && !c.NoCard
	}
	if !noCard || !self {
		t.Errorf("no-card %v, about himself %v: %+v", noCard, self, top)
	}
	if info, err := os.Stat(file); err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("the count file: %v %v", info, err)
	}

	// read back after a restart, and the report
	gopodAsked.Lock()
	gopodAsked.loaded, gopodAsked.paths = "", nil
	gopodAsked.Unlock()
	report := gopodSystemVoicesReport("system-voices-report 3d")
	for _, want := range []string{"2x  " + top[0].Name, "2x  " + book, "purple elephants"} {
		if !strings.Contains(report, want) {
			t.Errorf("report without %q:\n%s", want, report)
		}
	}

	// what the room hears: topics, never a question's own words
	fact, ok := gopodAskedMostFact("What do people ask us most?")
	if !ok || !strings.Contains(fact, top[0].Name) || strings.Contains(fact, "elephants") || strings.Contains(fact, book) {
		t.Errorf("KEYNOTE's fact: %v %q", ok, fact)
	}
	if o := gopodAnyOwner("What do people ask us most?"); o != "BUTLER" {
		t.Errorf("the most asked card's owner: %q", o)
	}
}

// A quiet path fades: out of the window first, gone after a year.
func TestAskedPathsFade(t *testing.T) {
	gopodAskedTestFresh(t)
	day := func(ago int) string { return time.Now().AddDate(0, 0, -ago).Format(gopodAskedDay) }
	gopodAsked.Lock()
	gopodAskedLoadLocked(gopodAskedFile())
	for name, ago := range map[string]int{"quiet": 40, "gone": 400} {
		gopodAsked.paths[name] = &gopodAskedPath{Name: name, Days: map[string]int{day(ago): 9}, Questions: map[string]*gopodAskedQuestion{name: {Text: name, Days: map[string]int{day(ago): 9}}}}
	}
	gopodAskedFadeLocked(time.Now())
	left := len(gopodAsked.paths)
	gopodAsked.Unlock()
	if top, _ := gopodAskedTop(30); left != 1 || len(top) != 0 {
		t.Errorf("left %d, in the month %+v", left, top)
	}
	if fact, ok := gopodAskedMostFact("What do people ask us most?"); !ok || fact != strings.TrimSpace(gopodBrobotsSettings.BrainChain.AskedMostNone) || fact == "" {
		t.Errorf("nothing counted: %v %q", ok, fact)
	}
}

// A popular question's answer keeps its voice files.
func TestAskedPopularKeepsVoice(t *testing.T) {
	gopodAskedTestFresh(t)
	min := gopodBrobotsSettings.BrainChain.AskedKeepMin
	if min < 2 {
		t.Fatalf("asked_keep_min %d", min)
	}
	for i := 0; i < min; i++ {
		if len(gopodAskedPopularAnswers()) != 0 {
			t.Fatalf("popular after %d asks", i)
		}
		gopodTurnNow.Add(1)
		gopodAskedNote("CAMEO", "How do I book the Brobots?", "answer", "Easy. Email the desk, with your date! 🎉")
	}
	answers := gopodAskedPopularAnswers()
	if !gopodAskedKeepsVoice(answers, "Email the desk, with your date!") || gopodAskedKeepsVoice(answers, "Email the des") || gopodAskedKeepsVoice(answers, "") {
		t.Errorf("answers %q", answers)
	}
}

// ## EOF
