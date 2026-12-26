// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_topic_asks.go
package wirepod_ttr

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"unicode"
)

var gopodLastTopics = struct {
	sync.Mutex
	names []string
}{}

// gopodTopicAskKind: "detail" (a detail word), "summary" (a summary word, or a bare topic of up to
// bare_max_words words - "Mobile gear?"), else "point" - a pointed question gets the value point it
// asks about, as before.
func gopodTopicAskKind(question string) string {
	ta := gopodBrobotsSettings.TopicAsks
	lower := strings.ToLower(question)
	if gopodIsGameQuestion(lower) { // the game's pointed questions stay as they were
		return "point"
	}
	for _, w := range ta.DetailWords {
		if w = strings.ToLower(strings.TrimSpace(w)); w != "" && gopodHasWholeWords(lower, w) {
			return "detail"
		}
	}
	for _, w := range ta.SummaryWords {
		if w = strings.ToLower(strings.TrimSpace(w)); w != "" && gopodHasWholeWords(lower, w) {
			return "summary"
		}
	}
	if words := strings.Fields(gopodAddressStrip(lower)); len(words) > 0 && len(words) <= ta.BareMaxWords {
		return "summary"
	}
	if ta.TheTopic && !gopodHasAnyWord(lower, ta.PointWords) { // "what is the rig's power?" stays pointed
		for _, p := range gopodTopicRegistry() {
			for _, w := range p.Triggers {
				if w = strings.ToLower(strings.TrimSpace(w)); w != "" && gopodHasWholeWords(lower, "the "+w) {
					return "summary"
				}
			}
		}
	}
	return "point"
}

// gopodIsGameQuestion: the question is one of the game's own asks (a card's ask N), whoever it is
// said to - its words only, so punctuation and case don't matter.
func gopodIsGameQuestion(lower string) bool {
	return gopodGameQuestionTopic(lower) != ""
}

// gopodGameQuestionTopic: the card a game question (a card's own ask N) belongs to; "" for any other
// question.
func gopodGameQuestionTopic(lower string) string {
	words := func(s string) string {
		return strings.Join(strings.FieldsFunc(gopodAddressStrip(strings.ToLower(s)), func(r rune) bool {
			return !unicode.IsLetter(r) && !unicode.IsDigit(r)
		}), " ")
	}
	q := words(lower)
	if q == "" {
		return ""
	}
	for _, g := range gopodBrobotsSettings.GameQuestions {
		if words(g.Ask) == q {
			return g.Topic
		}
	}
	return ""
}

// gopodHasAnyWord: one of words is a whole word in lower.
func gopodHasAnyWord(lower string, words []string) bool {
	for _, w := range words {
		if w = strings.ToLower(strings.TrimSpace(w)); w != "" && gopodHasWholeWords(lower, w) {
			return true
		}
	}
	return false
}

// gopodSummaryGiven: the points a summary ask scored for each Brobot - counted, never said word for
// word (he riffs on the summary instead).
var gopodSummaryGiven = struct {
	sync.Mutex
	points map[string]map[string]bool
}{points: map[string]map[string]bool{}}

func gopodSummaryGivenSet(esn string, points []string) {
	gopodSummaryGiven.Lock()
	defer gopodSummaryGiven.Unlock()
	m := map[string]bool{}
	for _, p := range points {
		m[p] = true
	}
	gopodSummaryGiven.points[esn] = m
}

func gopodSummaryGivenHas(esn, point string) bool {
	gopodSummaryGiven.Lock()
	defer gopodSummaryGiven.Unlock()
	return gopodSummaryGiven.points[esn][point]
}

// gopodAddressStrip: a question without a leading "Brobot 1," / "Brobot 2,".
func gopodAddressStrip(lower string) string {
	lower = strings.TrimSpace(lower)
	for _, b := range []string{"brobot 1", "brobot 2", "brobots"} {
		if strings.HasPrefix(lower, b) {
			return strings.TrimLeft(strings.TrimPrefix(lower, b), " ,:-")
		}
	}
	return lower
}

// gopodTopicFileByName: a topic's file (its summary and source), read now.
func gopodTopicFileByName(name string) (gopodTopicFile, bool) {
	chapters, always, _ := gopodReadChaptersFolder()
	for _, t := range always {
		if t.Name == name {
			return t, true
		}
	}
	for _, c := range chapters {
		for _, t := range c.Topics {
			if t.Name == name {
				return t, true
			}
		}
	}
	return gopodTopicFile{}, false
}

// gopodTopicPackets: the topics a question loads; a detail ask that loads none is about the last
// topics asked.
func gopodTopicPackets(question string) []loadedScenarioPacket {
	packets := loadScenarioPacketsForMessage(question)
	gopodLastTopics.Lock()
	defer gopodLastTopics.Unlock()
	if len(packets) == 0 && gopodTopicAskKind(question) == "detail" {
		for _, name := range gopodLastTopics.names {
			if t, ok := gopodTopicFileByName(name); ok {
				if content, err := gopodReadTopicFacts(t.Path); err == nil {
					packets = append(packets, loadedScenarioPacket{Name: t.Name, File: t.Path, Content: content})
				}
			}
		}
		return packets
	}
	if len(packets) > 0 {
		gopodLastTopics.names = nil
		for _, p := range packets {
			gopodLastTopics.names = append(gopodLastTopics.names, p.Name)
		}
	}
	return packets
}

// gopodTopicSummary: for a summary ask, the topic's summary - its notice line and the facts the
// Brobot riffs on.
func gopodTopicSummary(name, question string) (notice, facts string, ok bool) {
	if gopodTopicAskKind(question) != "summary" {
		return "", "", false
	}
	t, found := gopodTopicFileByName(name)
	if !found || strings.TrimSpace(t.Summary) == "" {
		return "", "", false
	}
	label := strings.TrimSpace(t.Label)
	if label == "" {
		label = name
	}
	ta := gopodBrobotsSettings.TopicAsks
	values := map[string]string{"topic": label, "summary": t.Summary}
	return gopodNoticeFill(ta.SummaryNotice, values), gopodNoticeFill(ta.SummaryFacts, values), true
}

// gopodTopicSourceProblems: topics whose source: file is missing from the repo, or changed after
// the topic was (the game no longer matches the repo).
func gopodTopicSourceProblems() []string {
	repo := gopodRepoRoot()
	chapters, always, _ := gopodReadChaptersFolder()
	all := append([]gopodTopicFile{}, always...)
	for _, c := range chapters {
		all = append(all, c.Topics...)
	}
	var out []string
	for _, t := range all {
		for _, src := range t.Sources {
			info, err := os.Stat(filepath.Join(repo, src))
			if err != nil {
				out = append(out, t.Name+": its source "+src+" isn't in the repo")
				continue
			}
			if ti, err := os.Stat(t.Path); err == nil && info.ModTime().After(ti.ModTime()) {
				out = append(out, t.Name+": "+src+" changed after the topic - check it still matches")
			}
		}
	}
	return out
}

// gopodAsksPage: BROBOT_ASKS.md at the repo root, made from the chapters' topics - the three kinds
// of ask, then each topic's ask, its summary and the repo file it tells.
func gopodAsksPage() string {
	chapters, _, _ := gopodReadChaptersFolder()
	ta := gopodBrobotsSettings.TopicAsks
	asked := map[string][]string{}
	for _, q := range gopodBrobotsSettings.GameQuestions {
		asked[q.Topic] = append(asked[q.Topic], "\""+gopodAskWithoutAddress(q.Ask)+"\"")
	}
	quote := func(words []string, n int) string {
		var out []string
		for i, w := range words {
			if i == n {
				break
			}
			out = append(out, "\""+w+"\"")
		}
		return strings.Join(out, ", ")
	}
	var b strings.Builder
	b.WriteString("# Brobot Asks\n")
	b.WriteString(gopodCardHead(ta.PageWords, strings.Join(ta.PageSummary, " | ")))
	b.WriteString("The basic asks Brobot 1 and Brobot 2 know how to answer - type them in the chat, or hold a numpad key and say them. ")
	b.WriteString("This page is made from the game's own topics - the cards in the ops manual's chapters - so it changes when they do.\n\n")
	b.WriteString("## Three ways to ask\n\n")
	b.WriteString("| Ask | Example | You get |\n|---|---|---|\n")
	b.WriteString("| A topic on its own, or " + quote(ta.SummaryWords, 1) + " a topic | \"Mobile gear?\" · \"Tell me about the rig\" | The summary, riffed on - it shows in the Brobot's notice bubble. |\n")
	b.WriteString("| " + quote(ta.DetailWords, 3) + " | \"Tell me all about the rig\" · \"Tell me more\" | The details, one value point at a time. \"Tell me more\" stays on the last topic. |\n")
	b.WriteString("| A pointed question | \"What's in the upper crate?\" | The one value point it asks about. |\n\n")
	b.WriteString("Every answer scores in the game: topics, value points and easter eggs, shown in the notice bubble.\n\n")
	b.WriteString("## The topics\n")
	for _, c := range chapters {
		var rows []string
		for _, t := range c.Topics {
			if strings.TrimSpace(t.Summary) == "" || gopodClientFolder(t.Path) {
				continue // nothing to show, or a client's own: played, never on a public page
			}
			ask := strings.TrimSpace(t.Ask)
			if ask == "" {
				ask = "Tell me about " + t.Label
			}
			var docs []string
			for _, src := range t.Sources {
				docs = append(docs, "["+filepath.Base(src)+"]("+src+")")
			}
			rows = append(rows, "| \""+ask+"\" | "+strings.ReplaceAll(t.Summary, " | ", " · ")+" | "+strings.Join(asked[t.Name], " · ")+" | "+strings.Join(docs, " ")+" |")
		}
		if len(rows) == 0 {
			continue
		}
		b.WriteString("\n### " + c.Title + "\n\n| Ask | What you get | Also ask | More in |\n|---|---|---|---|\n")
		b.WriteString(strings.Join(rows, "\n") + "\n")
	}
	b.WriteString("\n---\n\nGOPOD — [README](README.md) · [the tour](TOUR.md) · [mobile gear](MOBILE_GEAR.md) · [WIRED-POD](WIRED-POD.md)\n")
	return b.String()
}

// gopodTourPage: TOUR.md at the repo root - the reminder ride, made from the chapters' topics: after an
// answer, a Brobot's reminder takes the room to the next stop, chapter by chapter, in this order.
func gopodTourPage() string {
	chapters, _, _ := gopodReadChaptersFolder()
	ta := gopodBrobotsSettings.TopicAsks
	// a reminder's opener, as both reminder lines start ("Hey, that reminds me... "): said once above, not on every stop
	vp := gopodBrobotsSettings.ValuePoints
	opener := ""
	for i := 0; i < len(vp.ReminderChaptersText) && i < len(vp.ReminderTopicsText) && vp.ReminderChaptersText[i] == vp.ReminderTopicsText[i]; i++ {
		opener = vp.ReminderChaptersText[:i+1]
	}
	if i := strings.LastIndex(opener, " "); i > 0 {
		opener = opener[:i+1]
	}
	var b strings.Builder
	b.WriteString("# The GOPOD tour\n")
	b.WriteString(gopodCardHead(ta.TourWords, strings.Join(ta.TourSummary, " | ")))
	b.WriteString("The whole of GOPOD, one ride. After a Brobot answers, his reminder (\"" + strings.TrimSpace(opener) + "\") takes the room to the next stop, ")
	b.WriteString("chapter by chapter, in this order - ask about any stop to jump there. ")
	b.WriteString("This page is made from the chapters' cards, so it changes when they do.\n")
	n := 0
	for _, c := range chapters {
		var rows []string
		for _, t := range c.Topics {
			if gopodClientFolder(t.Path) {
				continue // a client's own: played, never on a public page
			}
			card := strings.SplitN(t.Path, "#", 2)[0]
			if rel, err := filepath.Rel(gopodRepoRoot(), card); err == nil {
				card = filepath.ToSlash(rel)
			}
			line := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(t.Reminder), strings.TrimSpace(opener)))
			if line == "" {
				line = strings.ReplaceAll(strings.TrimSpace(t.Summary), " | ", " · ")
			}
			rows = append(rows, fmt.Sprintf("%d. [%s](%s) - %s", len(rows)+1, t.Label, card, line))
		}
		if len(rows) == 0 {
			continue
		}
		n++
		b.WriteString(fmt.Sprintf("\n## %d. %s\n\n", n, c.Title))
		b.WriteString(strings.Join(rows, "\n") + "\n")
	}
	b.WriteString("\n---\n\nGOPOD — [README](README.md) · [asks](BROBOT_ASKS.md) · [the studio](ALIAS-PLAY-STUDIO.md)\n")
	return b.String()
}

// gopodClientFolder: path is in a client's private folder ("18_client_..."): in the game on this
// machine, gitignored, never on a page that goes to GitHub.
func gopodClientFolder(path string) bool {
	for _, d := range strings.Split(filepath.ToSlash(filepath.Dir(path)), "/") {
		if strings.HasPrefix(gopodTopicNumberPrefix.ReplaceAllString(d, ""), "client_") {
			return true
		}
	}
	return false
}

// gopodAskWithoutAddress: a game question without its "Brobot 2, " - the ask itself.
func gopodAskWithoutAddress(q string) string {
	q = strings.TrimSpace(q)
	for _, b := range []string{"Brobot 1, ", "Brobot 2, ", "Brobots, "} {
		if strings.HasPrefix(q, b) {
			q = strings.TrimPrefix(q, b)
			if q != "" {
				q = strings.ToUpper(q[:1]) + q[1:]
			}
		}
	}
	return q
}

// gopodTopicTouched: a value point of the topic has been given this session.
func gopodTopicTouched(name string) bool {
	gopodCoverage.Lock()
	defer gopodCoverage.Unlock()
	return gopodCoverage.revealed[name] > 0
}

// gopodTopicPrePost: the topic's note for this answer - pre or post.
func gopodTopicPrePost(name string, covered bool) string {
	t, ok := gopodTopicFileByName(name)
	if !ok {
		return ""
	}
	label := strings.TrimSpace(t.Label)
	if label == "" {
		label = name
	}
	ta := gopodBrobotsSettings.TopicAsks
	note := t.Pre
	if note == "" {
		note = ta.PreDefault
	}
	if covered {
		note = t.Post
		if note == "" {
			note = ta.PostDefault
		}
	}
	return strings.TrimSpace(strings.ReplaceAll(note, "{topic}", label))
}

// gopodTopicClosing: a covered topic's closing remark for a question about it.
func gopodTopicClosing(question string) string {
	for _, p := range loadScenarioPacketsForMessage(question) {
		if t, ok := gopodTopicFileByName(p.Name); ok && strings.TrimSpace(t.Closing) != "" && gopodTopicTouched(p.Name) {
			return strings.TrimSpace(t.Closing)
		}
	}
	return ""
}

// gopodRepoRoot: the GOPOD repo, three folders above the overlay's chipper.
func gopodRepoRoot() string {
	return filepath.Clean(filepath.Join(gopodChipperRoot(), "..", "..", ".."))
}

// ## EOF
