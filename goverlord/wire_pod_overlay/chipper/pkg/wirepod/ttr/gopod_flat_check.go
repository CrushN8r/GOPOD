package wirepod_ttr

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

// gopodFlatCheck: test part 1 - no personas, no LLM, every ask to KEYS, the flat look-up only.
// Each card's own first ask (its "ask 1" line) must find that card and carry its headline (its
// "summary" line), with no instruction words in the flat line; gibberish must go to the repo's
// front door (README.md). The asks run as one session, so the brain chain grows as it would live.
// Also counts the card format problems (the topic cluster format). rows: one per ask, fails first.
type gopodFlatCheckResult struct {
	Pass, Total, Format int
	FormatProblems      []string
	Ms, SlowestMs       int64
	SlowestAsk          string
	Rows                []string
}

var gopodFlatCheckAskRE = regexp.MustCompile(`(?m)^- \*\*ask 1:\*\* (.+)$`)
var gopodFlatCheckSummaryRE = regexp.MustCompile(`(?m)^- \*\*summary:\*\* (.+)$`)
var gopodFlatCheckAddrRE = regexp.MustCompile(`^([A-Z][A-Za-z0-9' ]{0,24}), `)
var gopodFlatCheckAIRE = regexp.MustCompile(`(?i)riff on|summary ask|you've already covered|use these facts|answer in|answer both|name who does it|reveal these|in your own words`)
var gopodFlatCheckWordRE = regexp.MustCompile(`[a-z0-9']+`)

func gopodFlatCheck(withBrain bool) gopodFlatCheckResult {
	var r gopodFlatCheckResult
	var fails, oks []string
	start := time.Now()
	defer gopodFlatCheckFresh()() // a fresh session: nothing covered yet; the live one is put back after
	if withBrain {
		gopodBrainReset()
		defer gopodBrainReset()
	}
	check := func(q, want, wantFacts string) {
		t0 := time.Now()
		fact, got := gopodLookupCardsGot("KEYS", q)
		brain := ""
		if withBrain {
			brain = gopodBrainText("KEYS", q)
		}
		took := time.Since(t0)
		if took.Milliseconds() >= r.SlowestMs {
			r.SlowestMs, r.SlowestAsk = took.Milliseconds(), q
		}
		if withBrain {
			gopodBrainAdd(gopodCallName("KEYS"), q, "answer", fact)
		}
		hit := false
		for _, g := range got {
			hit = hit || strings.EqualFold(g, want)
		}
		have := map[string]bool{}
		for _, w := range gopodFlatCheckWordRE.FindAllString(strings.ToLower(fact), -1) {
			have[w] = true
		}
		n, in := 0, 0 // the headline is carried when most of its words are in the flat line
		for _, w := range gopodFlatCheckWordRE.FindAllString(strings.ToLower(wantFacts), -1) {
			if len(w) > 3 {
				n++
				if have[w] {
					in++
				}
			}
		}
		carries := n == 0 || in*10 >= n*6
		ai := gopodFlatCheckAIRE.FindString(fact)
		ok := hit && carries && ai == "" && strings.TrimSpace(fact) != ""
		var why []string
		if !hit {
			why = append(why, "card not found")
		}
		if !carries {
			why = append(why, "flat line missing the card's headline (summary)")
		}
		if ai != "" {
			why = append(why, "AI words in flat line: "+ai)
		}
		if strings.TrimSpace(fact) == "" {
			why = append(why, "empty flat line")
		}
		mark := "PASS"
		if !ok {
			mark = "FAIL (" + strings.Join(why, "; ") + ")"
		}
		row := fmt.Sprintf("%s | %s  (want %s, %d ms)\n  cards: %s\n  flat: %s", mark, q, want, took.Milliseconds(), strings.Join(got, ", "), strings.ReplaceAll(fact, "\n", " / "))
		if brain != "" {
			row += "\n  brain bubble:\n    " + strings.ReplaceAll(brain, "\n", "\n    ")
		}
		if ok {
			r.Pass++
			oks = append(oks, row)
		} else {
			fails = append(fails, row)
		}
		r.Total++
	}
	check("drgsrgsgsrt", "README.md", "")
	keys := filepath.Clean(gopodPersonaProfileFile("KEYS"))
	var paths []string
	for _, c := range gopodLookupCards() {
		paths = append(paths, c.Path)
	}
	sort.Strings(paths)
	for _, p := range paths {
		if filepath.Clean(p) == keys {
			continue
		}
		b, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		m := gopodFlatCheckAskRE.FindStringSubmatch(string(b))
		if m == nil {
			continue
		}
		s := ""
		if sm := gopodFlatCheckSummaryRE.FindStringSubmatch(string(b)); sm != nil {
			s = sm[1]
		}
		check(gopodFlatCheckAddrRE.ReplaceAllString(strings.TrimSpace(m[1]), ""), filepath.Base(p), s)
	}
	r.FormatProblems = gopodCardFormatProblems(gopodRepoRoot())
	r.Format = len(r.FormatProblems)
	r.Ms = time.Since(start).Milliseconds()
	r.Rows = append(fails, oks...)
	return r
}

// gopodFlatCheckFresh: sets the session's covered points and last ask aside (what's covered changes
// which cards an ask picks), so the check starts as a new session; the returned func puts them back.
func gopodFlatCheckFresh() func() {
	gopodCoverage.Lock()
	revealed, reminded, scored, said := gopodCoverage.revealed, gopodCoverage.reminded, gopodCoverage.scored, gopodCoverageSaid
	gopodCoverage.revealed, gopodCoverage.reminded, gopodCoverage.scored = map[string]int{}, map[string]bool{}, false
	gopodCoverageSaid = map[string]map[int]bool{}
	gopodCoverage.Unlock()
	gopodLastAsk.Lock()
	lastText, lastAt := gopodLastAsk.text, gopodLastAsk.at
	gopodLastAsk.text = ""
	gopodLastAsk.Unlock()
	return func() {
		gopodCoverage.Lock()
		gopodCoverage.revealed, gopodCoverage.reminded, gopodCoverage.scored = revealed, reminded, scored
		gopodCoverageSaid = said
		gopodCoverage.Unlock()
		gopodLastAsk.Lock()
		gopodLastAsk.text, gopodLastAsk.at = lastText, lastAt
		gopodLastAsk.Unlock()
	}
}

// gopodFlatCheckLine: the one-line result, and whether all passed with no format problems.
func gopodFlatCheckLine(r gopodFlatCheckResult) (bool, string) {
	line := fmt.Sprintf("%d of %d asks pass · card format: %d problems · %d asks in %d ms (slowest %d ms: %s)", r.Pass, r.Total, r.Format, r.Total, r.Ms, r.SlowestMs, r.SlowestAsk)
	var bad []string
	for _, row := range r.Rows {
		if strings.HasPrefix(row, "FAIL") {
			bad = append(bad, strings.SplitN(row, "\n", 2)[0])
		}
	}
	if len(bad) > 0 {
		line += "\n  " + strings.Join(bad, "\n  ")
	}
	return r.Pass == r.Total && r.Format == 0, line
}

// gopodLookupCardsGot: the cards a look-up took, by file name, in order.
func gopodLookupCardsGot(who, question string) (string, []string) {
	fact, sources := gopodLookupFact(who, question)
	var names []string
	for _, s := range sources {
		names = append(names, filepath.Base(strings.SplitN(s, "#", 2)[0]))
	}
	return fact, names
}

// ## EOF
