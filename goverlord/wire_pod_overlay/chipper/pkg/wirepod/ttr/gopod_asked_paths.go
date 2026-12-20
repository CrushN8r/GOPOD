// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_asked_paths.go
package wirepod_ttr

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/kercre123/wire-pod/chipper/pkg/logger"
)

// The most asked questions: every real question makes its topic's path stronger (one more ask on
// its day), a quiet path fades as its days leave the window. Private: the file is in the sessions
// folder, never in the repo. It only counts - no answer changes by it.
type gopodAskedQuestion struct {
	Text   string         `json:"text"`
	Days   map[string]int `json:"days"`
	Answer string         `json:"answer,omitempty"` // the newest, so its voice files stay (gopodAskedKeepsVoice)
}

type gopodAskedPath struct {
	Name      string                         `json:"name"`
	NoCard    bool                           `json:"no_card,omitempty"` // asked, and no card answers it
	Days      map[string]int                 `json:"days"`
	Questions map[string]*gopodAskedQuestion `json:"questions"`
}

var gopodAsked = struct {
	sync.Mutex
	loaded   string // the file read
	since    string
	paths    map[string]*gopodAskedPath
	lastTurn int64
	lastAsk  string
	lastAt   time.Time
}{}

const gopodAskedDay = "2006-01-02"

// gopodAskedFile: "" in a test without a sessions folder of its own.
func gopodAskedFile() string {
	if testing.Testing() && os.Getenv("GOPOD_RECORD_SESSION_DIR") == "" {
		return ""
	}
	root, _, _ := gopodRecordRoot()
	if root == "" {
		return ""
	}
	return filepath.Join(root, "most_asked.json")
}

func gopodAskedLoadLocked(file string) {
	a := &gopodAsked
	if a.loaded == file {
		return
	}
	a.loaded, a.since, a.paths = file, time.Now().Format(gopodAskedDay), map[string]*gopodAskedPath{}
	var disk struct {
		Since string                     `json:"counting_since"`
		Paths map[string]*gopodAskedPath `json:"paths"`
	}
	data, err := os.ReadFile(file)
	if err != nil {
		return
	}
	if err := json.Unmarshal(data, &disk); err != nil {
		os.Rename(file, file+".unread") // kept aside, never written over
		logger.Println("GOPOD_ASKED " + filepath.Base(file) + " can't be read, kept as .unread: " + err.Error())
		return
	}
	a.since = disk.Since
	for key, p := range disk.Paths {
		if p == nil {
			continue
		}
		if p.Questions == nil {
			p.Questions = map[string]*gopodAskedQuestion{}
		}
		for norm, q := range p.Questions {
			if q == nil {
				delete(p.Questions, norm)
			}
		}
		a.paths[key] = p
	}
}

// gopodAskedBare: the question without the name it opens with ("Hey Chammy! ...").
func gopodAskedBare(question string) string {
	q := strings.Join(strings.Fields(question), " ")
	if at := strings.IndexAny(q, "!,:"); at > 0 && strings.TrimSpace(q[at+1:]) != "" {
		lead := q[:at]
		if len(strings.Fields(lead)) <= 5 && (gopodFirstNamed(lead) != "" || gopodAnyNamed(lead) != "" || strings.HasSuffix(strings.ToLower(lead), "brobots")) {
			return strings.TrimSpace(q[at+1:])
		}
	}
	return q
}

func gopodAskedNorm(text string) string {
	return strings.Join(strings.Fields(gopodLookupWordRE.ReplaceAllString(strings.ToLower(text), " ")), " ")
}

// gopodAskedCounts: a real question - not a run's, a check's, an intro, a thanks, or nonsense.
func gopodAskedCounts(question, kind string) bool {
	return kind == "answer" && strings.TrimSpace(question) != "" && !gopodRunActive() && !gopodCommCheckRunning.Load() &&
		!gopodCommCheckSelf.Load() && !gopodRunCheckSilent() && !gopodIsIntro(question) && !gopodIsThanks(question) &&
		gopodNonsenseLine(question) == "" && !gopodAsksMostAsked(question)
}

// gopodAskedNote: one answered question - its topic's path gets one more ask. A line both Brobots
// answer is one ask.
func gopodAskedNote(to, question, kind, answer string) {
	file := gopodAskedFile()
	if file == "" || !gopodAskedCounts(question, kind) {
		return
	}
	ask := gopodAskedBare(question)
	norm := gopodAskedNorm(ask)
	if norm == "" {
		return
	}
	key, name, noCard := "", gopodSystemText("asked_report.no_card"), true
	if gopodAsksSelf(to, question) {
		key, name, noCard = "self "+strings.ToLower(gopodCallName(to)), gopodSystemText("asked_report.self", "who", gopodCallName(to)), false
	} else if cards := gopodLookup(ask); len(cards) > 0 {
		key, name, noCard = filepath.Base(cards[0].Path), strings.TrimSuffix(filepath.Base(cards[0].Path), ".md"), false
		if len(cards[0].Headings) > 0 {
			name = cards[0].Headings[0]
		}
	}
	now, turn := time.Now(), gopodTurnNow.Load()
	day := now.Format(gopodAskedDay)
	a := &gopodAsked
	a.Lock()
	defer a.Unlock()
	gopodAskedLoadLocked(file)
	if a.lastAsk == norm && a.lastTurn == turn && now.Sub(a.lastAt) < 2*time.Minute {
		return
	}
	a.lastAsk, a.lastTurn, a.lastAt = norm, turn, now
	p := a.paths[key]
	if p == nil {
		p = &gopodAskedPath{Questions: map[string]*gopodAskedQuestion{}}
		a.paths[key] = p
	}
	q := p.Questions[norm]
	if q == nil {
		q = &gopodAskedQuestion{Text: ask}
		p.Questions[norm] = q
	}
	if p.Days == nil {
		p.Days = map[string]int{}
	}
	if q.Days == nil {
		q.Days = map[string]int{}
	}
	p.Name, p.NoCard, q.Answer = name, noCard, answer
	p.Days[day]++
	q.Days[day]++
	gopodAskedFadeLocked(now)
	gopodAskedSaveLocked(file)
	logger.Println("GOPOD_ASKED " + name + ": " + strconv.Itoa(gopodAskedSum(p.Days, "")))
}

// gopodAskedFadeLocked: days older than a year, and what has none left, are gone.
func gopodAskedFadeLocked(now time.Time) {
	from := now.AddDate(-1, 0, 0).Format(gopodAskedDay)
	drop := func(days map[string]int) {
		for d := range days {
			if d < from {
				delete(days, d)
			}
		}
	}
	for key, p := range gopodAsked.paths {
		drop(p.Days)
		for norm, q := range p.Questions {
			if drop(q.Days); len(q.Days) == 0 {
				delete(p.Questions, norm)
			}
		}
		if len(p.Days) == 0 {
			delete(gopodAsked.paths, key)
		}
	}
}

func gopodAskedSaveLocked(file string) {
	data, err := json.MarshalIndent(map[string]any{"counting_since": gopodAsked.since, "paths": gopodAsked.paths}, "", " ")
	if err != nil {
		return
	}
	tmp := file + ".tmp"
	if err = gopodWriteFile(tmp, data, 0o600); err == nil {
		err = os.Rename(tmp, file)
	}
	if err != nil {
		logger.Println("GOPOD_ASKED not saved: " + err.Error())
	}
}

func gopodAskedSum(days map[string]int, from string) int {
	n := 0
	for d, c := range days {
		if d >= from {
			n += c
		}
	}
	return n
}

type gopodAskedCount struct {
	Name   string
	N      int
	NoCard bool
	Asks   []gopodAskedCount // its questions, the most asked first
}

// gopodAskedTop: the paths asked in the last days days, the strongest first.
func gopodAskedTop(days int) (top []gopodAskedCount, since string) {
	file := gopodAskedFile()
	if file == "" {
		return nil, ""
	}
	from := time.Now().AddDate(0, 0, -days+1).Format(gopodAskedDay)
	a := &gopodAsked
	a.Lock()
	defer a.Unlock()
	gopodAskedLoadLocked(file)
	order := func(l []gopodAskedCount) {
		sort.Slice(l, func(i, j int) bool {
			if l[i].N != l[j].N {
				return l[i].N > l[j].N
			}
			return l[i].Name < l[j].Name
		})
	}
	for _, p := range a.paths {
		c := gopodAskedCount{Name: p.Name, N: gopodAskedSum(p.Days, from), NoCard: p.NoCard}
		if c.N == 0 {
			continue
		}
		for _, q := range p.Questions {
			if n := gopodAskedSum(q.Days, from); n > 0 {
				c.Asks = append(c.Asks, gopodAskedCount{Name: q.Text, N: n})
			}
		}
		order(c.Asks)
		top = append(top, c)
	}
	order(top)
	return top, a.since
}

// gopodAskedReport: the report's questions part - the most asked topics with their questions, then
// the questions no card answers.
func gopodAskedReport(days int, label string) string {
	bc := gopodBrobotsSettings.BrainChain
	top, since := gopodAskedTop(days)
	if len(top) == 0 {
		return gopodSystemText("asked_report.none", "period", label)
	}
	out := []string{gopodSystemText("asked_report.head", "period", label, "since", since)}
	asks := func(c gopodAskedCount) {
		for i, q := range c.Asks {
			if i == bc.AskedQuestions {
				break
			}
			out = append(out, "    "+gopodSystemText("asked_report.line", "n", strconv.Itoa(q.N), "what", q.Name))
		}
	}
	shown := 0
	for _, c := range top {
		if c.NoCard || shown == bc.AskedTop {
			continue
		}
		shown++
		out = append(out, "  "+gopodSystemText("asked_report.line", "n", strconv.Itoa(c.N), "what", c.Name))
		asks(c)
	}
	for _, c := range top {
		if c.NoCard {
			out = append(out, "  "+gopodSystemText("asked_report.line", "n", strconv.Itoa(c.N), "what", c.Name))
			asks(c)
		}
	}
	return strings.Join(out, "\n")
}

// gopodAsksMostAsked: the line asks for the most asked questions - brain_chain.asked_most_card is
// the card it picks.
func gopodAsksMostAsked(question string) bool {
	card := strings.TrimSpace(gopodBrobotsSettings.BrainChain.AskedMostCard)
	if card == "" {
		return false
	}
	cards := gopodLookup(question)
	return len(cards) > 0 && filepath.Base(cards[0].Path) == card
}

// gopodAskedMostFact: the live FACT for "what do people ask us most?" - the topics only, never a
// question's own words: those can be personal, and the room hears the answer.
func gopodAskedMostFact(question string) (string, bool) {
	if !gopodAsksMostAsked(question) {
		return "", false
	}
	bc := gopodBrobotsSettings.BrainChain
	top, _ := gopodAskedTop(bc.AskedMostDays)
	var names []string
	for _, c := range top {
		if !c.NoCard && len(names) < bc.AskedTop {
			names = append(names, c.Name)
		}
	}
	if len(names) == 0 {
		return strings.TrimSpace(bc.AskedMostNone), true
	}
	return strings.NewReplacer("{days}", strconv.Itoa(bc.AskedMostDays), "{topics}", strings.Join(names, " | ")).Replace(bc.AskedMostLine), true
}

// gopodAskedPopularAnswers: the newest answers of the questions asked asked_keep_min times or more
// in asked_most_days - their voice files stay.
func gopodAskedPopularAnswers() []string {
	bc := gopodBrobotsSettings.BrainChain
	file := gopodAskedFile()
	if file == "" || bc.AskedKeepMin <= 0 {
		return nil
	}
	from := time.Now().AddDate(0, 0, -bc.AskedMostDays+1).Format(gopodAskedDay)
	a := &gopodAsked
	a.Lock()
	defer a.Unlock()
	gopodAskedLoadLocked(file)
	var out []string
	for _, p := range a.paths {
		for _, q := range p.Questions {
			if q.Answer != "" && gopodAskedSum(q.Days, from) >= bc.AskedKeepMin {
				out = append(out, " "+gopodAskedNorm(q.Answer)+" ")
			}
		}
	}
	return out
}

// gopodAskedKeepsVoice: a voice file's words are in a popular question's answer.
func gopodAskedKeepsVoice(answers []string, text string) bool {
	words := gopodAskedNorm(text)
	if words == "" {
		return false
	}
	for _, a := range answers {
		if strings.Contains(a, " "+words+" ") {
			return true
		}
	}
	return false
}

// ## EOF
