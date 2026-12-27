// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_brain_chain.go
package wirepod_ttr

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/kercre123/wire-pod/chipper/pkg/logger"
)

type gopodBrainRecord struct {
	Seq      int    `json:"seq"`
	At       string `json:"at"`
	Asked    string `json:"asked"`
	To       string `json:"to"`
	Question string `json:"question"`
	Kind     string `json:"kind"`
	Answer   string `json:"answer,omitempty"` // the after-answer note
	Points   string `json:"points,omitempty"` // the value points that answer carried, flat
	Turn     int64  `json:"turn,omitempty"`   // the chat queue's turn it was said in
	Full     string `json:"-"`                // the answer up to last_answer_chars, for "anything to add?"
}

var gopodBrainChain = struct {
	sync.Mutex
	recs []gopodBrainRecord
}{}

// gopodBrainAdd: one answer's record - who answered (his call name), the line, its kind.
var gopodUnknownAsks atomic.Int32

func gopodBrainAdd(to, question, kind string, answer ...string) {
	if kind == "answer" && !gopodIsThanks(question) && (gopodNonsenseLine(question) != "" || len(gopodLookup(question)) == 0) {
		gopodUnknownAsks.Add(1)
	}
	bc := gopodBrobotsSettings.BrainChain
	q := strings.Join(strings.Fields(question), " ")
	if bc.QuestionChars > 0 && len(q) > bc.QuestionChars {
		q = gopodCut(q, bc.QuestionChars)
	}
	gopodBrainChain.Lock()
	rec := gopodBrainRecord{Seq: len(gopodBrainChain.recs) + 1, At: time.Now().Format(time.RFC3339), Asked: bc.Asked, To: to, Question: q, Kind: kind, Turn: gopodTurnNow.Load()}
	if len(answer) > 0 {
		rec.Answer = gopodBrainNote(answer[0])
		rec.Full = gopodBrainNoteTo(answer[0], bc.LastAnswerChars)
		rec.Points = gopodPointCloud(gopodBrobotESN(to))
	}
	gopodBrainChain.recs = append(gopodBrainChain.recs, rec)
	gopodBrainChain.Unlock()
	gopodAskingDone(rec.Turn)
	logger.Println("GOPOD_BRAIN #" + strconv.Itoa(rec.Seq) + " " + rec.Asked + " to " + rec.To + " (" + rec.Kind + "): " + rec.Question + " | note: " + rec.Answer)
	if dir := gopodSessionLogDir(); dir != "" {
		if line, err := json.Marshal(rec); err == nil {
			if f, err := os.OpenFile(filepath.Join(dir, "brain_chain.jsonl"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644); err == nil {
				f.Write(append(line, '\n'))
				f.Close()
			}
		}
	}
}

// gopodBrainFact: the value point given to self for this answer, as its topic card writes it (one
// plain line); "" for none (a persona, or no point).
func gopodBrainFact(self string) string {
	esn := gopodBrobotESN(self)
	if esn == "" {
		return ""
	}
	for _, given := range gopodGivenPoints(esn) {
		f := strings.Fields(given)
		if len(f) != 2 {
			continue
		}
		k, err := strconv.Atoi(strings.SplitN(f[1], "/", 2)[0])
		if err != nil {
			continue
		}
		for _, e := range gopodTopicRegistry() {
			if e.Name != f[0] {
				continue
			}
			content, err := gopodReadTopicFacts(e.File)
			if err != nil {
				break
			}
			if _, points := gopodSplitPoints(string(content)); k >= 1 && k <= len(points) {
				return strings.Join(strings.Fields(gopodPointLine.ReplaceAllString(points[k-1], "")), " ")
			}
		}
	}
	return ""
}

// gopodBrainMemory: the note of this question asked before (asked_before), "" for none.
func gopodBrainMemory(question string) string {
	if gopodIsIntro(question) || gopodIsThanks(question) || gopodExperienceAsked(question) != nil {
		return "" // an experience is answered from the run's own lines, never an earlier answer
	}
	r, ok := gopodBrainAskedBefore(question)
	if !ok || r.Points == "" {
		return ""
	}
	return strings.NewReplacer("{seq}", strconv.Itoa(r.Seq), "{to}", r.To, "{points}", r.Points).Replace(gopodBrobotsSettings.BrainChain.AskedBefore)
}

// gopodPointCloud: the value points given to this Brobot for his answer, flat - each as the
// value points notice's point line ({topic} #{n} of {total}: {words}), comma-joined; "" for none.
func gopodPointCloud(esn string) string {
	if esn == "" {
		return ""
	}
	var cloud []string
	for _, given := range gopodGivenPoints(esn) {
		f := strings.Fields(given)
		if len(f) != 2 {
			continue
		}
		for _, e := range gopodTopicRegistry() {
			if e.Name != f[0] {
				continue
			}
			content, _ := gopodReadTopicFacts(e.File)
			if l := strings.TrimSpace(strings.SplitN(gopodNoticePoint(f[0], content, given), "\n", 2)[0]); l != "" {
				cloud = append(cloud, l)
			}
			break
		}
	}
	return strings.Join(cloud, ", ")
}

// gopodBrainNote: an answer as its note - one line, at most answer_chars.
func gopodBrainNote(answer string) string {
	return gopodBrainNoteTo(answer, gopodBrobotsSettings.BrainChain.AnswerChars)
}

// gopodBrainNoteTo: an answer in one line, at most n characters (0: all of it).
func gopodBrainNoteTo(answer string, n int) string {
	a := strings.Join(strings.Fields(strings.ReplaceAll(gopodDisplayReply(answer), "\u2063", "")), " ")
	if n > 0 && len(a) > n {
		a = gopodCut(a, n)
	}
	return a
}

// gopodBrainAnswerPart: a record's note for its recent-chat line, "" for none.
func gopodBrainAnswerPart(r gopodBrainRecord) string {
	if r.Answer == "" || gopodBrobotsSettings.BrainChain.AnswerPart == "" {
		return ""
	}
	return strings.NewReplacer("{to}", r.To, "{answer}", r.Answer).Replace(gopodBrobotsSettings.BrainChain.AnswerPart)
}

// gopodBrainAskedBefore: the newest noted record whose question is this one - most of the shorter
// one's words (gopodPickWords), two words or more.
func gopodBrainAskedBefore(question string) (gopodBrainRecord, bool) {
	q := gopodPickWords(question)
	if len(q) == 0 {
		return gopodBrainRecord{}, false
	}
	bc := gopodBrobotsSettings.BrainChain
	for _, minutes := range []float64{bc.RecentMinutes, bc.DeepMinutes} {
		if r, ok := gopodBrainAskedIn(q, gopodBrainWithin(gopodBrainSnapshot(), minutes)); ok {
			return r, true
		}
	}
	return gopodBrainRecord{}, false
}

// gopodBrainAskedIn: the newest noted record in recs whose question is q.
func gopodBrainAskedIn(q map[string]bool, recs []gopodBrainRecord) (gopodBrainRecord, bool) {
	for i := len(recs) - 1; i >= 0; i-- {
		r := recs[i]
		if r.Answer == "" || (r.Turn != 0 && r.Turn == gopodTurnNow.Load()) {
			continue
		}
		w := gopodPickWords(r.Question)
		same, fewer := 0, len(w)
		if len(q) < fewer {
			fewer = len(q)
		}
		for k := range q {
			if w[k] {
				same++
			}
		}
		if fewer >= 2 && same*10 >= fewer*7 {
			return r, true
		}
	}
	return gopodBrainRecord{}, false
}

// gopodBrainWithin: the records of the last minutes (0: all of them).
func gopodBrainWithin(recs []gopodBrainRecord, minutes float64) []gopodBrainRecord {
	if minutes <= 0 {
		return recs
	}
	since := time.Now().Add(-time.Duration(minutes * float64(time.Minute)))
	var out []gopodBrainRecord
	for _, r := range recs {
		if at, err := time.Parse(time.RFC3339, r.At); err != nil || !at.Before(since) {
			out = append(out, r)
		}
	}
	return out
}

// gopodBrainReset: a new chain (the thanks ending).
func gopodBrainReset(keepPerformed ...bool) {
	gopodBrainChain.Lock()
	var kept []gopodBrainRecord
	if len(keepPerformed) > 0 && keepPerformed[0] {
		for _, r := range gopodBrainChain.recs {
			if r.Kind == gopodBrainPerformedKind {
				r.Seq = len(kept) + 1
				kept = append(kept, r)
			}
		}
	}
	gopodBrainChain.recs = kept
	gopodBrainChain.Unlock()
	gopodOpenReset()
	gopodSweptReset() // a new session's experience
	gopodUnknownAsks.Store(0)
}

// gopodBrainPerformedKind: a run the Brobots performed (a song).
const gopodBrainPerformedKind = "performed"

// gopodBrainPerformed: a run's record - who performed it (brain_chain.performers) and its name;
// stopped runs say so.
func gopodBrainPerformed(run, reason string) {
	what := run
	if reason == "stopped" {
		what += " (stopped)"
	}
	who := gopodBrobotsSettings.BrainChain.Performers
	if who == "" {
		who = "Doc and Pip"
	}
	gopodBrainAdd(who, what, gopodBrainPerformedKind)
}

func gopodBrainSnapshot() []gopodBrainRecord {
	gopodBrainChain.Lock()
	defer gopodBrainChain.Unlock()
	return append([]gopodBrainRecord(nil), gopodBrainChain.recs...)
}

// gopodBrainFacts: the values every brain template fills from.
func gopodBrainFacts(self, question string) map[string]string {
	bc := gopodBrobotsSettings.BrainChain
	recs := gopodBrainSnapshot()
	var spoken, intro []string
	seenS, seenI := map[string]bool{}, map[string]bool{}
	var performed []string
	for _, r := range recs {
		if r.Kind == gopodBrainPerformedKind {
			performed = append(performed, r.Question)
			continue
		}
		if !seenS[r.To] {
			seenS[r.To] = true
			spoken = append(spoken, r.To)
		}
		if r.Kind == "intro" && !seenI[r.To] {
			seenI[r.To] = true
			intro = append(intro, r.To)
		}
	}
	none := bc.None
	score, _ := gopodCoverageScoreText()
	join := func(l []string) string {
		if len(l) == 0 {
			return none
		}
		return strings.Join(l, ", ")
	}
	// The flow: what comes next, from what the chain shows - an intro's task, then the first to speak,
	// or the recent chat.
	var flow []string
	switch {
	case gopodIsIntro(question):
		if o := strings.TrimSpace(bc.IntroOpener); o != "" && strings.EqualFold(gopodCallName(self), o) && bc.Flow["intro_first"] != "" {
			flow = append(flow, bc.Flow["intro_first"])
		} else {
			flow = append(flow, bc.Flow["intro"])
		}
	case len(recs) == 0:
		flow = append(flow, bc.Flow["first"])
	default:
		flow = append(flow, strings.ReplaceAll(bc.Flow["recent"], "{asked}", bc.Asked))
	}
	self0 := gopodCallName(self)
	if name := strings.TrimSuffix(gopodPersonaProfileField(self, "My name"), "."); name != "" && !strings.EqualFold(name, self0) {
		self0 += " (" + name + ")"
	}
	if short := gopodBrainDescription(self, true); short != "" {
		self0 += ", " + short
	}
	// In the chat: everyone here but the operator, in cast order, each with his profile's job title
	// (brain_chain.cast_item); he is "(me)".
	var described []string
	for _, c := range gopodBrobotsSettings.HereNow.Cast {
		if c.Who == bc.OperatorWho {
			continue
		}
		me := ""
		if gopodCallName(c.Who) == gopodCallName(self) {
			me = bc.CastMe
		}
		described = append(described, strings.TrimSpace(strings.NewReplacer("{name}", gopodCallName(c.Who),
			"{description}", gopodBrainDescription(c.Who, false), "{me}", me).Replace(bc.CastItem)))
	}
	castLine := strings.Join(described, ", ")
	if g := gopodCastGrouped(self); g != "" {
		castLine = g
	}
	reminders := ""
	if v, ok := gopodBrainReminders.Load(self); ok {
		if names := v.([]string); len(names) > 0 {
			reminders = strings.ReplaceAll(bc.RemindersPart, "{reminders}", gopodBrainList(names))
		}
	}
	m := map[string]string{
		"{self}": self0, "{cast}": gopodIntroCast(self), "{cast_described}": castLine, "{reminders_part}": reminders,
		"{spoken}": join(spoken), "{introduced}": join(intro), "{score}": score,
		"{spoken_count}": strconv.Itoa(len(spoken)), "{introduced_count}": strconv.Itoa(len(intro)),
		"{flow}": strings.Join(flow, " "), "{asked}": bc.Asked, "{performed}": join(performed),
		"{relationships}": gopodBrainRelationships(self),
		"{my_name}":       gopodBrainCardPart(self, "My name"), "{my_nickname}": gopodBrainCardPart(self, "My informal name (nickname)"),
		"{my_job_title}":     strings.Replace(strings.TrimPrefix(strings.TrimPrefix(gopodBrainCardPart(self, "My job title"), "a "), "the "), "GOPOD's ", "GOPOD ", 1),
		"{my_task}":          gopodBrainTask(self, question),
		"{my_company}":       gopodPersonaCompany(),
		"{my_answer_to}":     gopodBrainCardSection(self, "Who I answer to", "I answer to "),
		"{my_works_with}":    gopodBrainCardSection(self, "Who works with me", "I work with "),
		"{my_answers_to_me}": gopodBrainCardSection(self, "Who answers to me", ""),
		"{my_history}":       gopodBrainFlat(gopodBrainCardPoints(self, "Our history", "")),
		"{full_self}":        gopodBrainFullSelf(self),
		"{who}":              gopodBrainWho(self),
		"{what}":             gopodBrainWhat(self),
		"{fact}":             "",
		"{memory}":           gopodBrainMemory(question),
		"{time}":             gopodBrainTime(),
		"{day_part}":         gopodDayPart(time.Now().Hour()),
		"{room}":             gopodGemmaRoomLine(),
		"{aura}":             "",
		"{voices}":           gopodAuraVoices(),
	}
	if !gopodIsIntro(question) {
		m["{aura}"] = gopodSessionAura()
	} else {
		m["{voices}"] = "" // an intro's brain is its FACT line alone - it already says who and what
		m["{who}"], m["{what}"] = "", ""
	}
	if gopodIsIntro(question) {
		m["{fact}"] = gopodBrainIntroFact(m)
	} else if e := gopodExperienceFacts(gopodBrobotESN(self), question); len(e) > 0 {
		m["{fact}"] = e[0]
	} else if f := gopodRobotBodyFact(self, question); f != "" {
		m["{fact}"] = f
	} else if f, ok := gopodSelfSectionFact(self, question); ok {
		m["{fact}"] = f
	} else if f, ok := gopodAskedMostFact(question); ok {
		m["{fact}"] = f
	} else {
		m["{fact}"] = gopodBrainFact(self)
		if m["{fact}"] == "" && !gopodHasQuestionFacts(self) {
			// what the session already swept first: drill past it, or answer from it
			fact, _, swept := gopodLookupFactSwept(self, question, gopodSweptRecall())
			m["{fact}"] = fact
			for card, points := range swept {
				gopodSweptAdd(card, points)
			}
		}
	}
	return m
}

// gopodIntroFactAsk: an intro line, for an intro's facts (gopodBrainFacts).
const gopodIntroFactAsk = "Introduce yourself"

// gopodBrainIntroFact: an intro's one FACT line - the intro_fact pieces, filled from his card; a
// piece whose value isn't on it is left out.
func gopodBrainIntroFact(m map[string]string) string {
	var out []string
	for _, piece := range gopodBrobotsSettings.BrainChain.IntroFact {
		keep := true
		for k, v := range m {
			if strings.Contains(piece, k) && strings.TrimSpace(v) == "" {
				keep = false
			}
		}
		if keep {
			out = append(out, strings.NewReplacer(gopodBrainPairs(m)...).Replace(piece))
		}
	}
	return strings.Join(out, " ")
}

func gopodBrainPairs(m map[string]string) []string {
	var kv []string
	for k, v := range m {
		kv = append(kv, k, strings.TrimSuffix(strings.TrimSpace(v), "."))
	}
	return kv
}

// gopodBrainReminders: the reminder topics of each Brobot's answer now (his name -> []string).
var gopodBrainReminders sync.Map

// gopodBrainDescription: who's description - "In short" from his profile when self (and he has
// one); else his line in the crew roster (gopodCrewRoster), else his profile's job title, its last
// full stop off.
func gopodBrainDescription(who string, self bool) string {
	if self {
		if v := strings.TrimSpace(gopodPersonaProfileField(who, "In short")); v != "" {
			return v
		}
	}
	roster := gopodCrewRoster()
	if v := roster[strings.ToLower(gopodCallName(who))]; v != "" {
		return v
	}
	if v := roster[strings.ToLower(who)]; v != "" {
		return v
	}
	return strings.TrimSuffix(strings.TrimSpace(gopodPersonaProfileField(who, "My job title")), ".")
}

// gopodCrewRoster: the crew roster - one topic-cluster in the master format (brain_chain.roster,
// its "## Crew" points "Name: description") - call name (small letters) -> description.
func gopodCrewRoster() map[string]string {
	out := map[string]string{}
	for _, g := range gopodRosterGroups() {
		for i, n := range g.Names {
			out[strings.ToLower(n)] = g.Descs[i]
		}
	}
	return out
}

// gopodRosterGroup: one of the crew roster's groups - its "## " label, then its points "Name:
// description", in order.
type gopodRosterGroup struct {
	Label string
	Names []string
	Descs []string
}

// gopodEmployeesPrefix: a company card section listing employees.
const gopodEmployeesPrefix = "Our employees - "

// gopodRosterGroups: the roster's groups in file order.
func gopodRosterGroups() []gopodRosterGroup {
	path := gopodTopicPath(gopodBrobotsSettings.BrainChain.Roster) // moved, found by its file name
	if path == "" {
		return nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	var out []gopodRosterGroup
	inBody, group := false, false
	for _, line := range strings.Split(string(data), "\n") {
		t := strings.TrimSpace(gopodPersonaFill("", line)) // {Brobot 1.call}: names from their profiles
		if !inBody {
			inBody = t == "---"
			continue
		}
		if strings.HasPrefix(t, "## ") {
			label, isGroup := strings.CutPrefix(strings.TrimSpace(t[3:]), gopodEmployeesPrefix)
			group = isGroup
			if isGroup {
				out = append(out, gopodRosterGroup{Label: strings.TrimSpace(label)})
			}
			continue
		}
		m := gopodProfilePointRE.FindStringSubmatch(t)
		if m == nil || !group || len(out) == 0 || strings.HasSuffix(m[1], "(to come)") {
			continue
		}
		if at := strings.Index(m[1], ":"); at > 0 {
			g := &out[len(out)-1]
			g.Names = append(g.Names, strings.TrimSpace(m[1][:at]))
			g.Descs = append(g.Descs, strings.TrimSuffix(strings.TrimSpace(m[1][at+1:]), "."))
		}
	}
	return out
}

// gopodCastGrouped: In the chat by the roster's groups - "Group: Name [description], Name
// [description].
func gopodCastGrouped(self string) string {
	groups := gopodRosterGroups()
	if len(groups) < 2 {
		return ""
	}
	bc := gopodBrobotsSettings.BrainChain
	here := map[string]string{} // a roster name, small letters -> who
	for _, c := range gopodBrobotsSettings.HereNow.Cast {
		if c.Who == bc.OperatorWho {
			continue
		}
		here[strings.ToLower(c.Who)] = c.Who
		here[strings.ToLower(gopodCallName(c.Who))] = c.Who
	}
	var parts []string
	for _, g := range groups {
		var items []string
		for i, n := range g.Names {
			w, ok := here[strings.ToLower(n)]
			if !ok {
				continue
			}
			name := n
			if hp, ok := gopodBrobotsSettings.HostPersonas[w]; ok && strings.EqualFold(hp.CallName, n) {
				name = gopodCallSaid(hp)
			}
			me := ""
			if self != "" && strings.EqualFold(n, gopodCallName(self)) {
				me = bc.CastMe
			}
			items = append(items, strings.TrimSpace(strings.NewReplacer("{name}", name, "{description}", g.Descs[i], "{me}", me).Replace(bc.CastItem)))
		}
		if len(items) > 0 {
			parts = append(parts, g.Label+": "+strings.Join(items, ", "))
		}
	}
	if names := gopodVisitorsTalking(); len(names) > 0 {
		label := strings.TrimSpace(bc.VisitorsLabel)
		if label == "" {
			label = "Visitors in the chat"
		}
		parts = append(parts, label+": "+strings.Join(names, ", "))
	}
	if len(parts) == 0 {
		return ""
	}
	return strings.Join(parts, ". ") + "."
}

// gopodBrainBubbleLines: what a brain bubble shows, any persona's - brain_chain.bubble_lines, his
// steps in order: the files looked up, his recall lines (WHY, CHATTED ALREADY, TO ADD - the ones his
// brain was given, gopod_brain_recall.go), the facts recalled, the style he answers in. A step with
// nothing in it is left out. given: the value points of a Brobot's answer, as the game shows them;
// none, the facts are his FACT (the prompt's own, gopodBrainText).
func gopodBrainBubbleLines(self, question string, given ...string) []string {
	facts := strings.Join(given, " | ")
	if strings.TrimSpace(facts) == "" {
		facts = gopodBrainFacts(self, question)["{fact}"]
	}
	chatted, toAdd, why := gopodBrainRecallFor(self, question)
	fill := map[string]string{"{sources}": gopodBrainSources(self, question), "{facts}": gopodBrainTopFacts(facts), "{name}": gopodCallName(self),
		"{chatted}": chatted, "{to_add}": toAdd, "{why}": why}
	var out []string
lines:
	for _, l := range gopodBrobotsSettings.BrainChain.BubbleLines {
		for slot, v := range fill {
			if strings.Contains(l, slot) && strings.TrimSpace(v) == "" {
				continue lines
			}
		}
		for slot, v := range fill {
			l = strings.ReplaceAll(l, slot, v)
		}
		if l = strings.TrimSpace(l); l != "" {
			out = append(out, l)
		}
	}
	return out
}

// gopodBrainTopFacts: the first brain_chain.bubble_facts_max facts, in the order the AI gets them
// (it gets them all); "..." when there are more.
func gopodBrainTopFacts(facts string) string {
	all := strings.Split(strings.ReplaceAll(strings.Join(strings.Fields(facts), " "), "] [", " | "), " | ")
	more := ""
	if max := gopodBrobotsSettings.BrainChain.BubbleFactsMax; max > 0 && len(all) > max {
		all, more = all[:max], " ..."
	}
	return strings.TrimSuffix(strings.TrimPrefix(strings.Join(all, " | "), "["), "]") + more
}

// gopodBrainSources: the files this answer's FACT was looked up in - an intro's, his card (and the
// company card for KEYS' company intro); an answer's, the topic card of each value point given
// ("what-gopod-is.md #1").
func gopodBrainSources(self, question string) string {
	own := filepath.Base(gopodPersonaProfileFile(self))
	list := gopodBrainSourcesLooked(self, question)
	if own == "" || own == "." {
		return list
	}
	for _, s := range strings.Split(list, ", ") {
		if strings.TrimSpace(s) == own {
			return list
		}
	}
	if list == "" {
		return own
	}
	return own + ", " + list
}

func gopodBrainSourcesLooked(self, question string) string {
	var out []string
	if gopodIsIntro(question) {
		out = append(out, filepath.Base(gopodPersonaProfileFile(self)))
		if self == gopodBrobotsSettings.SystemBubble.VoicePersona && len(gopodBrobotsSettings.CompanyIntro.Lines) > 0 {
			if f := gopodTopicTreeFind("math-aftermath-news-channel.md"); f != "" {
				out = append([]string{filepath.Base(f)}, out...)
			}
		}
		return strings.Join(out, ", ")
	}
	if gopodAsksSelf(self, question) { // his own card is listed first by gopodBrainSources
		if f := gopodPersonaJobFile(gopodPersonaProfileFile(self)); f != "" {
			return filepath.Base(f)
		}
		return ""
	}
	esn := gopodBrobotESN(self)
	if esn == "" || len(gopodGivenPoints(esn)) == 0 {
		_, looked := gopodLookupFact(self, question)
		return strings.Join(looked, ", ")
	}
	for _, given := range gopodGivenPoints(esn) {
		f := strings.Fields(given)
		if len(f) != 2 {
			continue
		}
		for _, e := range gopodTopicRegistry() {
			if e.Name == f[0] {
				out = append(out, filepath.Base(e.File)+" #"+strings.SplitN(f[1], "/", 2)[0])
			}
		}
	}
	return strings.Join(out, ", ")
}

// gopodWhosHere: the chat's people as PLAYHEAD says them - everyone here by the names they're
// called, then the talking visitors by their approved names.
func gopodWhosHere() []string {
	var names []string
	for _, n := range strings.Split(gopodIntroCast(""), ", ") {
		if n = strings.TrimSpace(n); n != "" {
			names = append(names, n)
		}
	}
	return append(names, gopodVisitorsTalking()...)
}

var gopodWhosHereLast struct {
	sync.Mutex
	line string
}

// gopodWhosHereAnnounce: whos_here_host says who's here, when it's changed since he last said it;
// wait: until it's been heard.
func gopodWhosHereAnnounce(reason string, wait bool) {
	bc := gopodBrobotsSettings.BrainChain
	host, text := strings.TrimSpace(bc.WhosHereHost), strings.TrimSpace(bc.WhosHereText)
	names := gopodWhosHere()
	if host == "" || text == "" || len(names) == 0 {
		return
	}
	line := strings.ReplaceAll(text, "{names}", gopodBrainList(names))
	gopodWhosHereLast.Lock()
	same := line == gopodWhosHereLast.line
	gopodWhosHereLast.line = line
	gopodWhosHereLast.Unlock()
	if same {
		return
	}
	logger.Println("GOPOD_WHOS_HERE (" + reason + ") " + host + ": " + line)
	gopodReporterSayTo(host, "", line, true, wait)
}

// gopodBrainList: "a, b, c, & d".
func gopodBrainList(names []string) string {
	if len(names) < 2 {
		return strings.Join(names, "")
	}
	return strings.Join(names[:len(names)-1], ", ") + ", & " + names[len(names)-1]
}

func gopodBrainFill(tmpl string, facts map[string]string) string {
	for k, v := range facts {
		tmpl = strings.ReplaceAll(tmpl, k, v)
	}
	return strings.TrimSpace(tmpl)
}

// gopodDayPart: the part of the day this hour is in - the greetings' parts (gopodPartOfDay), the
// one source.
func gopodDayPart(hour int) string {
	now := time.Now()
	return gopodPartOfDay(time.Date(now.Year(), now.Month(), now.Day(), hour, 0, 0, 0, now.Location()))
}

// gopodBrainTime: the time now (this machine's clock), in the here-and-now format.
func gopodBrainTime() string {
	return time.Now().Format(gopodBrobotsSettings.HereNow.ClockFormat)
}

// gopodBrainLines: the brain template's lines for self (brain_chain.lines) - the one template every
// brain bubble shows and every prompt gets.
func gopodBrainLines(self, question string, skip ...string) []string {
	facts := gopodBrainFacts(self, question)
	// who he is and who he works with (intro_lines) only in an intro; any other
	// line's brain is its own thinking (lines).
	var out []string
lines:
	for _, l := range gopodBrobotsSettings.BrainChain.Lines {
		for _, s := range skip {
			if strings.Contains(l, s) {
				continue lines
			}
		}
		if slots := gopodBrainSlotRE.FindAllString(l, -1); len(slots) == 1 && strings.TrimSpace(facts[slots[0]]) == "" {
			continue
		}
		if line := strings.TrimSpace(gopodBrainFill(l, facts)); line != "" && !strings.HasSuffix(line, ":") {
			out = append(out, line)
		}
	}
	return out
}

// gopodBrainSlotRE: a slot in a brain line ("{fact}").
var gopodBrainSlotRE = regexp.MustCompile(`\{[a-z_]+\}`)

// gopodBrainAuraSlot: the slot of the session's aura in a brain line.
const gopodBrainAuraSlot = "{aura}"

// gopodBrainAuraLine: the brain's AURA line, filled ("" with none) - where_am_i in the look-up order.
func gopodBrainAuraLine(self, question string) string {
	for _, l := range gopodBrobotsSettings.BrainChain.Lines {
		if strings.Contains(l, gopodBrainAuraSlot) {
			return strings.TrimSpace(gopodBrainFill(l, gopodBrainFacts(self, question)))
		}
	}
	return ""
}

// gopodBrainText: the brain for self's prompt - the header, the brain template's lines (the same as
// his brain bubble, less the AURA line: that's where_am_i), the recent chat, the long-term line.
func gopodBrainText(self, question string) string {
	bc := gopodBrobotsSettings.BrainChain
	if strings.TrimSpace(bc.Header) == "" {
		return ""
	}
	facts := gopodBrainFacts(self, question)
	lines := append([]string{bc.Header}, gopodBrainLines(self, question, gopodBrainAuraSlot)...)
	// shelved memory: only what this ask calls up (the latest too, for a bare follow-up) - a quick
	// scan of the last recent_minutes first; nothing there, the whole session (deep_minutes)
	var called []gopodBrainRecord
	followUp := gopodFollowUpAsk(question) != question
	for pass, minutes := range []float64{bc.RecentMinutes, bc.DeepMinutes} {
		recs := gopodBrainWithin(gopodBrainSnapshot(), minutes)
		if gopodBrainIsWeather(question) {
			recs = gopodBrainWithoutWeather(recs)
		}
		for i, r := range recs {
			if (i == len(recs)-1 && followUp) || gopodRecalled(question, r.Question) {
				called = append(called, r)
			}
		}
		if len(called) > 0 {
			if pass > 0 {
				logger.Println("GOPOD_BRAIN recall " + gopodCallName(self) + ": nothing in the last " + strconv.FormatFloat(bc.RecentMinutes, 'f', -1, 64) + " min - found in the whole session")
			}
			break
		}
	}
	recs := called
	arrange := gopodBrainArrange(self, question, facts, called)
	if len(recs) > 0 {
		lines = append(lines, bc.ShortHeader)
		for _, r := range recs {
			lines = append(lines, strings.NewReplacer("{seq}", strconv.Itoa(r.Seq), "{asked}", r.Asked, "{to}", r.To,
				"{question}", r.Question, "{kind}", r.Kind).Replace(bc.RecordLine)+gopodBrainAnswerPart(r))
		}
	}
	if !gopodIsIntro(question) {
		lines = append(lines, gopodRobotBody(self), gopodRobotBodies())
		now, sense := gopodSongNowLine(), gopodSensesLine()
		if now != "" {
			lines = append(lines, now)
		}
		if sense != "" {
			lines = append(lines, sense)
		}
		if a := arrange(now, sense); a != "" {
			lines = append(lines, a)
		}
		for _, l := range gopodBrainRecallPair(gopodBrainRecall(self, question, called, followUp)) {
			lines = append(lines, l)
		}
		lines = append(lines, gopodOpenLines(question)...) // asked, not answered yet (gopod_open_threads.go)
	}
	lines = append(lines, gopodBrainFill(bc.LongLine, facts))
	text := strings.Join(lines, "\n")
	logger.Println("GOPOD_BRAIN fed " + gopodCallName(self) + ": " + strconv.Itoa(len(recs)) + " short-term, " + strconv.Itoa(len(text)) + " chars")
	return text
}

// gopodBrainLastSaid: for "anything to add?" to a persona, the newest answer in the chat, whole
// (last_answer_chars), in brain_chain.add_line - said with his facts, right before the question.
func gopodBrainLastSaid(question string) string {
	bc := gopodBrobotsSettings.BrainChain
	if !gopodAsksToAdd(question) {
		return ""
	}
	recs := gopodBrainWithin(gopodBrainSnapshot(), bc.RecentMinutes)
	for i := len(recs) - 1; i >= 0; i-- {
		if r := recs[i]; r.Full != "" && r.Kind != gopodBrainPerformedKind {
			return strings.NewReplacer("{to}", r.To, "{answer}", r.Full).Replace(bc.AddLine)
		}
	}
	return ""
}

// gopodBrainIsWeather: a weather question or answer.
func gopodBrainIsWeather(text string) bool {
	lower := strings.ToLower(text)
	if gopodHasWholeWords(lower, "weather") {
		return true
	}
	for _, mark := range []string{"weather_report", "weather_confirm"} {
		if m := strings.ToLower(strings.TrimSpace(gopodBrobotsSettings.AnswerShapes.Marks[mark])); m != "" && strings.Contains(lower, m) {
			return true
		}
	}
	return false
}

// gopodBrainWithoutWeather: the recent chat without its weather - for a weather question the model
// sees only this weather in words (and his brother's take), never an earlier report's numbers.
func gopodBrainWithoutWeather(recs []gopodBrainRecord) []gopodBrainRecord {
	var out []gopodBrainRecord
	for _, r := range recs {
		if !gopodBrainIsWeather(r.Question) && !gopodBrainIsWeather(r.Answer) {
			out = append(out, r)
		}
	}
	return out
}

// gopodSystemBrain: system-brain - the chain as it is now.
func gopodSystemBrain() string {
	recs := gopodBrainSnapshot()
	facts := gopodBrainFacts("", "")
	out := []string{"Brain chain: " + strconv.Itoa(len(recs)) + " records"}
	for _, r := range recs {
		out = append(out, "  #"+strconv.Itoa(r.Seq)+" "+r.Asked+" to "+r.To+" ("+r.Kind+"): "+r.Question)
	}
	out = append(out, gopodBrainFill(gopodBrobotsSettings.BrainChain.LongLine, facts))
	return gopodJoinLines(out)
}

// gopodBrainFullSelf: his full name and job from his profile, then his profile's "In short".
func gopodBrainFullSelf(who string) string {
	if strings.TrimSpace(who) == "" {
		return ""
	}
	first := func(v string) string {
		if at := strings.Index(v, " - "); at > 0 {
			v = v[:at]
		}
		if at := strings.Index(v, ". "); at > 0 {
			v = v[:at]
		}
		return strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(v), "."))
	}
	head, _ := gopodPersonaProfileRead(gopodPersonaProfileFile(who))
	name := first(gopodPersonaProfileField(who, "My name"))
	if name == "" && head != nil {
		name = head["label"]
	}
	if name == "" {
		name = gopodCallName(who)
	}
	job := ""
	if head != nil {
		job = strings.TrimSpace(gopodPersonaFill(who, head["job"]))
	}
	out := "My full name is " + name
	if job != "" {
		out += ", the " + job
	}
	out += "."
	if short := strings.TrimSpace(gopodPersonaProfileField(who, "In short")); short != "" {
		short = strings.ToUpper(short[:1]) + short[1:]
		if !strings.HasSuffix(short, ".") {
			short += "."
		}
		out += " " + short
	}
	return out
}

// gopodBrainCardPart: a Self line of his card, up to its first " - " (the label itself, not its
// story), its full stop off.
func gopodBrainCardPart(who, label string) string {
	v := gopodPersonaProfileField(who, label)
	if at := strings.Index(v, " - "); at > 0 {
		v = v[:at]
	}
	return strings.TrimSuffix(strings.TrimSpace(v), ".")
}

// gopodBrainTask: the task for this line - an intro's (brain_chain.flow.task_intro), else answering
// it (brain_chain.flow.task_answer).
func gopodBrainTask(self, question string) string {
	bc := gopodBrobotsSettings.BrainChain
	f := bc.Flow
	if gopodIsIntro(question) && f["task_intro_opener"] != "" && strings.EqualFold(gopodCallName(self), strings.TrimSpace(bc.IntroOpener)) {
		return f["task_intro_opener"]
	}
	if gopodIsIntro(question) && f["task_intro"] != "" {
		return f["task_intro"]
	}
	return f["task_answer"]
}

// gopodBrainCardSection: his card's section as one line - its points (filled, "(to come)" left out)
// joined, each without the start the label already says ("I answer to "), its last full stop off;
// "" when there's none.
func gopodBrainCardSection(who, section, start string) string {
	var out []string
	for _, p := range gopodPersonaProfileSections(who)[section] {
		p = strings.TrimSpace(gopodPersonaFill(who, p))
		if p == "" || strings.Contains(p, "(to come)") {
			continue
		}
		if start != "" && strings.HasPrefix(strings.ToLower(p), strings.ToLower(start)) {
			p = p[len(start):]
		}
		out = append(out, strings.TrimSuffix(p, "."))
	}
	return strings.Join(out, "; ")
}

// gopodBrainFlat: value points, flat - "[a | b]", the empty ones left out ("" with none).
func gopodBrainFlat(parts ...string) string {
	var kept []string
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			kept = append(kept, p)
		}
	}
	if len(kept) == 0 {
		return ""
	}
	return "[" + strings.Join(kept, " | ") + "]"
}

// gopodBrainCardPoints: his card section's points, flat - each cut at its " - " (the point, not its
// sentence), the start words dropped, "(to come)" left out; joined with ", ".
func gopodBrainCardPoints(who, section, start string) string {
	var out []string
	for _, p := range strings.Split(gopodBrainCardSection(who, section, start), "; ") {
		if at := strings.Index(p, " - "); at > 0 {
			p = p[:at]
		}
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return strings.Join(out, ", ")
}

// gopodBrainWho: who am I - [name | nickname] [the people I work with] [our history], from his card,
// his job card and his folder's README.
func gopodBrainWho(self string) string {
	return strings.TrimSpace(gopodBrainFlat(gopodBrainCardPart(self, "My name"), gopodBrainCardPart(self, "My informal name (nickname)")) +
		" " + gopodBrainFlat(gopodBrainCardPoints(self, "Who works with me", "I work with ")) +
		" " + gopodBrainFlat(gopodBrainCardPoints(self, "Our history", "")))
}

// gopodBrainWhat: what's my job - [job title] [duties] [answers to > answering to me], from his job
// card: the chain of command sets the job, whatever the look-up found.
func gopodBrainWhat(self string) string {
	up := gopodBrainCardPoints(self, "Who I answer to", "I answer to ")
	down := gopodBrainCardPoints(self, "Who answers to me", "")
	chain := ""
	switch {
	case up != "" && down != "":
		chain = "answers to " + up + " > answering to me: " + down
	case up != "":
		chain = "answers to " + up
	case down != "":
		chain = "answering to me: " + down
	}
	return strings.TrimSpace(gopodBrainFlat(gopodBrainCardPart(self, "My job title")) + " " +
		gopodBrainFlat(strings.Split(gopodBrainCardSection(self, "Duties", ""), "; ")...) + " " + gopodBrainFlat(chain))
}

// gopodPersonaCompany: the company every persona works for - the label of the persona file with "##
// Our company" (the schemas aside).
func gopodPersonaCompany() string {
	folder := gopodTopicPath(gopodBrobotsSettings.PersonaProfiles.Folder)
	if held := gopodFoldersHolding("company"); len(held) > 0 {
		folder = held[0] // the company card lives with the company, not the personas
	}
	name := ""
	_ = filepath.WalkDir(folder, func(p string, d os.DirEntry, err error) error {
		if err != nil || name != "" || d.IsDir() || !strings.HasSuffix(p, ".md") || strings.HasSuffix(p, "-schema.md") {
			return nil
		}
		if data, err := os.ReadFile(p); err == nil && strings.Contains(string(data), "\n## Our company\n") {
			head, _ := gopodPersonaProfileReadOne(p)
			name = strings.TrimSpace(head["label"])
		}
		return nil
	})
	return name
}

// gopodQuestionHasFacts: this Brobot's question came with its own facts (value points, help) - his
// brain's look-up stays out.
var gopodQuestionHasFacts sync.Map // esn -> bool

func gopodHasQuestionFacts(self string) bool {
	esn := gopodBrobotESN(self)
	if esn == "" {
		return false
	}
	v, _ := gopodQuestionHasFacts.Load(esn)
	b, _ := v.(bool)
	return b
}

// ## EOF
