// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_lookup.go
package wirepod_ttr

import (
	"github.com/kercre123/wire-pod/chipper/pkg/logger"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode"
)

type gopodLookupCard struct {
	Path     string
	Words    []string
	Lines    []string
	Owner    string   // its "- **owner:**" head line - whose job its topic is (gopod_any_persona.go)
	By       []string // its "- **looked up by:**" head line - the only ones who look it up; none: everyone
	Body     []string // every point and paragraph line, for the depth a question asks (gopodLookupFact)
	SeeAlso  []string
	Headings []string
	Names    []string // its nickname and "people call me" names - a name counts whole, whatever its length
}

var gopodLookupCache = struct {
	sync.Mutex
	at    time.Time
	cards []gopodLookupCard
}{}

var gopodLookupWordRE = regexp.MustCompile(`[^a-z0-9]+`)

// gopodLookupCards: the pool's cards (read again after a minute).
func gopodLookupCards() []gopodLookupCard {
	gopodLookupCache.Lock()
	defer gopodLookupCache.Unlock()
	if gopodLookupCache.cards != nil && time.Since(gopodLookupCache.at) < time.Minute {
		return gopodLookupCache.cards
	}
	var cards []gopodLookupCard
	tracked := gopodLookupTracked()
	add := func(path string) {
		base := filepath.Base(path)
		if !strings.HasSuffix(base, ".md") || strings.HasPrefix(base, "z") || strings.HasSuffix(base, ".local.md") || strings.HasSuffix(base, "-schema.md") || !tracked[filepath.Clean(path)] {
			return
		}
		if c, ok := gopodLookupRead(path); ok {
			cards = append(cards, c)
		}
	}
	for _, f := range gopodBrobotsSettings.BrainChain.LookupFiles {
		f = strings.TrimSpace(f)
		if f == "" {
			continue
		}
		path := filepath.Join(gopodRepoRoot(), f)
		info, err := os.Stat(path)
		if err != nil {
			continue
		}
		if !info.IsDir() {
			add(path)
			continue
		}
		_ = filepath.WalkDir(path, func(p string, d fs.DirEntry, err error) error {
			// a "_" folder is a template - except _always, the cards always in play
			if err == nil && d.IsDir() && ((strings.HasPrefix(d.Name(), "_") && d.Name() != "_always") || d.Name() == "locks") {
				return fs.SkipDir
			}
			if err == nil && !d.IsDir() {
				add(p)
			}
			return nil
		})
	}
	gopodLookupCache.cards, gopodLookupCache.at = cards, time.Now()
	return cards
}

// gopodLookupTracked: the repo's tracked files (gopodRepoListed), by full path.
func gopodLookupTracked() map[string]bool {
	root := gopodRepoRoot()
	files, err := gopodRepoListed(root)
	tracked := map[string]bool{}
	if err != nil {
		logger.Println("GOPOD_LOOKUP no tracked-file list, no cards: " + err.Error())
		return tracked
	}
	// a topic card just dropped in counts before it's committed; a private one (gitignored) never does
	if rel, err := filepath.Rel(root, gopodTopicRoot()); err == nil {
		if fresh, err := gopodRepoListed(root, "--others", "--exclude-standard", "--", rel); err == nil {
			files = append(files, fresh...)
		}
	}
	for _, f := range files {
		tracked[filepath.Clean(filepath.Join(root, f))] = true
	}
	return tracked
}

// gopodLookupRead: a card - its words, then its first lines (a topic cluster's first section's
// points; a page's first paragraph).
func gopodLookupRead(path string) (gopodLookupCard, bool) {
	data, err := gopodCardFileRead(path)
	if err != nil {
		return gopodLookupCard{}, false
	}
	c := gopodLookupCard{Path: path}
	inBody, sections := false, 0
	// A topic cluster opens "# title" then its head lines ("- **words:** ..."); anything else is a
	// page (its "---" is a rule, not a head's end).
	var heads []string
	for _, l := range strings.Split(string(data), "\n") {
		if t := strings.TrimSpace(l); t != "" && !gopodIsSectionHead(t) {
			heads = append(heads, t)
			if len(heads) == 2 {
				break
			}
		}
	}
	cluster := len(heads) == 2 && strings.HasPrefix(heads[0], "# ") && (strings.HasPrefix(heads[1], "- **") || (strings.HasPrefix(heads[1], "- ") && strings.Contains(heads[1], ":")))
	var para []string
	summary := false
	for _, line := range strings.Split(string(data), "\n") {
		t := strings.TrimSpace(line)
		if h := strings.TrimSpace(strings.TrimLeft(t, "#")); strings.HasPrefix(t, "#") && h != "" && len(c.Headings) < 40 {
			c.Headings = append(c.Headings, strings.TrimSpace(gopodLookupKeyRE.ReplaceAllString(strings.NewReplacer("**", "", "`", "").Replace(h), "")))
		}
		if !inBody {
			if k, _, ok := gopodTopicHeadKV(t); ok && k == "summary" && cluster {
				summary = true
			}
			if k, v, ok := gopodTopicHeadKV(t); ok && k == "summary" && cluster && strings.TrimSpace(v) != "" {
				c.Lines = []string{strings.TrimSpace(v)}
			}
			if cluster && strings.HasPrefix(t, "# ") {
				c.Body = append(c.Body, strings.TrimPrefix(t, "# "))
			}
			if k, v, ok := gopodTopicHeadKV(t); ok && cluster && k != "words" && k != "reminder" && k != "ask" && !strings.HasPrefix(k, "ask ") && k != "about" && k != "owner" && k != "looked up by" && k != "see also" && strings.TrimSpace(v) != "" {
				c.Body = append(c.Body, strings.TrimSpace(v))
			}
			if k, v, ok := gopodTopicHeadKV(t); ok && k == "see also" && cluster {
				for _, part := range strings.Split(v, ",") {
					name := strings.TrimSpace(strings.SplitN(strings.TrimSpace(part), " ", 2)[0])
					name = strings.TrimSuffix(strings.Trim(name, "()`"), ".md")
					if name = filepath.Base(name); name != "" && name != "." {
						c.SeeAlso = append(c.SeeAlso, name+".md")
					}
				}
			}
			if k, v, ok := gopodTopicHeadKV(t); ok && k == "owner" && cluster {
				c.Owner = strings.TrimSpace(v)
			}
			if k, v, ok := gopodTopicHeadKV(t); ok && k == "looked up by" && cluster {
				for _, who := range strings.Split(v, ",") {
					if who = strings.TrimSpace(who); who != "" {
						c.By = append(c.By, who)
					}
				}
			}
			if k, v, ok := gopodTopicHeadKV(t); ok && k == "key" && strings.TrimSpace(v) != "" && cluster {
				// a persona card: its file is its name, a name that counts whole
				if n := strings.ToLower(gopodNameFromFile(c.Path)); n != "" {
					c.Words = append(c.Words, n)
					c.Names = append(c.Names, n)
				}
			}
			if k, v, ok := gopodTopicHeadKV(t); ok && (k == "people call me" || k == "people call us" || k == "nickname") && cluster {
				v = strings.ReplaceAll(v, " or ", ", ")
				for _, w := range strings.Split(v, ",") {
					if w = strings.TrimSpace(strings.ToLower(w)); w != "" {
						c.Words = append(c.Words, w)
						c.Names = append(c.Names, w)
					}
				}
			}
			if k, v, ok := gopodTopicHeadKV(t); ok && k == "words" && cluster {
				for _, w := range strings.Split(v, ",") {
					if w = strings.TrimSpace(strings.ToLower(w)); w != "" {
						c.Words = append(c.Words, w)
					}
				}
			}
			if t == "---" && cluster {
				inBody = true
			}
			if !cluster && t != "" && !strings.HasPrefix(t, "#") && !strings.HasPrefix(t, "|") && !strings.HasPrefix(t, "<") && !strings.HasPrefix(t, "!") && t != "---" {
				c.Body = append(c.Body, strings.TrimLeft(t, "-*> "))
			}
			if t != "" && !strings.HasPrefix(t, "#") && !strings.HasPrefix(t, "-") && !strings.HasPrefix(t, ">") && !strings.HasPrefix(t, "|") && !strings.HasPrefix(t, "<") && !strings.HasPrefix(t, "!") {
				para = append(para, t)
			} else if len(para) > 0 && c.Lines == nil {
				c.Lines = []string{strings.Join(para, " ")}
			}
			continue
		}
		if strings.HasPrefix(t, "## ") {
			sections++
			continue
		}
		if m := gopodProfilePointRE.FindStringSubmatch(t); m != nil {
			c.Body = append(c.Body, m[1])
		} else if t != "" && !strings.HasPrefix(t, "#") && !strings.HasPrefix(t, "|") && !strings.HasPrefix(t, "<") && !strings.HasPrefix(t, "!") && t != "---" {
			c.Body = append(c.Body, strings.TrimLeft(t, "-*> "))
		}
		if m := gopodProfilePointRE.FindStringSubmatch(t); m != nil && sections <= 1 && !summary {
			c.Lines = append(c.Lines, m[1])
		}
	}
	if !cluster || len(c.Words) == 0 { // a card with no words: line is found by its name, like a page
		name := strings.TrimSuffix(filepath.Base(path), ".md")
		if gopodIsHeadCard(filepath.Base(path)) {
			name = filepath.Base(filepath.Dir(path))
		}
		c.Words = append([]string{strings.TrimSpace(gopodLookupWordRE.ReplaceAllString(strings.ToLower(name), " "))}, c.Words...)
	}
	if !cluster {
		if len(c.Lines) == 0 && len(para) > 0 {
			c.Lines = []string{strings.Join(para, " ")}
		}
	}
	return c, len(c.Words) > 0
}

// gopodLookupPhraseReal: a phrase with a real word of its own - three letters or more, not a
// lookup_skip or little word ("what robot are you": "are"; "brobot 1": none). Only then do its
// lookup_skip words count.
func gopodLookupPhraseReal(toks []string, skip map[string]bool) bool {
	if len(toks) < 2 {
		return false
	}
	for _, t := range toks {
		if len(t) >= 3 && !skip[t] && !gopodLookupLittle[t] {
			return true
		}
	}
	return false
}

// gopodLookupNumber: a token that's all digits ("0", "404").
func gopodLookupNumber(t string) bool {
	if t == "" {
		return false
	}
	for _, r := range t {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// gopodWithoutDetailWords: the question without the game's detail words (topic_asks.detail_words) -
// "tell me more" asks for depth on the last topic, it picks no card of its own.
// gopodLastAsk: the chat's last ask with words of its own - a bare follow-up ("keep going", "tell me
// more", "the deep part of that") digs into it instead of starting over at the front door.
var gopodLastAsk struct {
	sync.Mutex
	text string
	at   time.Time
}

// gopodRememberAsk: an ask with its own topic words becomes the one a follow-up digs into.
func gopodRememberAsk(question string) {
	if len(gopodLookupMeaningful(gopodWithoutDetailWords(question))) == 0 {
		return
	}
	gopodLastAsk.Lock()
	gopodLastAsk.text, gopodLastAsk.at = question, time.Now()
	gopodLastAsk.Unlock()
}

// gopodFollowUpAsk: a bare follow-up (only detail words, no topic of its own) asks again about the
// last ask, one level deeper (its detail words stay); anything else is itself.
func gopodFollowUpAsk(question string) string {
	stripped := gopodWithoutDetailWords(question)
	if len(gopodLookupMeaningful(stripped)) > 0 || stripped == strings.Join(gopodLookupTokens(question), " ") {
		return question
	}
	gopodLastAsk.Lock()
	defer gopodLastAsk.Unlock()
	if gopodLastAsk.text == "" || time.Since(gopodLastAsk.at) > time.Duration(gopodBrobotsSettings.SharedChat.MaxMinutes)*time.Minute {
		return question
	}
	return gopodLastAsk.text + " " + question
}

func gopodWithoutDetailWords(question string) string {
	// the question's own words come back, not their stems: whoever reads it stems them once
	words := strings.Fields(gopodLookupWordRE.ReplaceAllString(strings.ToLower(question), " "))
	stems := make([]string, len(words))
	for i, w := range words {
		stems[i] = gopodLookupStem(w)
	}
	drop := make([]bool, len(words))
	for _, w := range gopodBrobotsSettings.TopicAsks.DetailWords {
		toks := gopodLookupTokens(w)
		if len(toks) == 0 {
			continue
		}
		for i := 0; i+len(toks) <= len(stems); i++ {
			same := true
			for k, t := range toks {
				if drop[i+k] || stems[i+k] != t {
					same = false
					break
				}
			}
			if same {
				for k := range toks {
					drop[i+k] = true
				}
			}
		}
	}
	var out []string
	for i, w := range words {
		if !drop[i] {
			out = append(out, w)
		}
	}
	return strings.Join(out, " ")
}

// gopodLookupStem: a word with its ending off ("booking" -> "book", "gigs" -> "gig").
func gopodLookupStem(w string) string {
	// boss, bus, this: an s after s, u or i is the word's own, not a plural
	if strings.HasSuffix(w, "ss") || strings.HasSuffix(w, "us") || strings.HasSuffix(w, "is") {
		return w
	}
	for _, end := range []string{"ing", "es", "ed", "s"} {
		if len(w) > len(end)+2 && strings.HasSuffix(w, end) {
			return strings.TrimSuffix(w, end)
		}
	}
	return w
}

var gopodLookupLittle = map[string]bool{"the": true, "and": true, "for": true, "you": true, "your": true, "our": true, "with": true, "who": true, "what": true, "how": true}

// gopodLookupTokens: text's words, stemmed.
func gopodLookupTokens(text string) []string {
	var out []string
	for _, w := range strings.Fields(gopodLookupWordRE.ReplaceAllString(strings.ToLower(text), " ")) {
		out = append(out, gopodLookupStem(w))
	}
	return out
}

// gopodLookup: the cards a question asks about - a card's phrase counts when its words come in the
// question in a row (endings aside), by its meaningful letters (not the little words, not
// lookup_skip's common ones); up to lookup_max cards, the best, and any as near it.
func gopodLookup(question string) []gopodLookupCard { return gopodLookupPick(question, false) }

// gopodLookupWide: the brain bubble's cards - up to lookup_max, every match, not only the near-best,
// so each topic in a question brings its own card.
func gopodLookupWide(question string) []gopodLookupCard { return gopodLookupPick(question, true) }

func gopodLookupPick(question string, wide bool) []gopodLookupCard {
	return gopodLookupChoose(gopodLookupRank(question), wide)
}

// gopodLookupRank: every card the question picks, best first, with its score.
func gopodLookupRank(question string) []gopodLookupHit {
	// the question's own words, uncut: a name counts whole only when it's said as is ("keys", not "key")
	raw := " " + strings.Join(strings.Fields(gopodLookupWordRE.ReplaceAllString(strings.ToLower(gopodFollowUpAsk(question)), " ")), " ") + " "
	asked := strings.Join(strings.Fields(gopodLookupWordRE.ReplaceAllString(gopodAddressStrip(strings.ToLower(gopodFollowUpAsk(question))), " ")), " ") // the question as asked, no address
	askedToks := " " + strings.Join(gopodLookupTokens(asked), " ") + " "                                                                                // the same, endings cut like a card's words
	question = gopodWithoutDetailWords(gopodFollowUpAsk(question))
	q := " " + strings.Join(gopodLookupTokens(question), " ") + " "
	skip := map[string]bool{}
	for _, w := range gopodBrobotsSettings.BrainChain.LookupSkip {
		skip[gopodLookupStem(strings.ToLower(strings.TrimSpace(w)))] = true
	}
	type hit = gopodLookupHit
	var hits []hit
	for _, c := range gopodLookupCards() {
		best := 0
		names := map[string]bool{}
		for _, n := range c.Names {
			names[n] = true
		}
		for _, w := range c.Words {
			toks := gopodLookupTokens(w)
			asWhole := strings.TrimSpace(asked) == strings.Join(strings.Fields(gopodLookupWordRE.ReplaceAllString(strings.ToLower(w), " ")), " ")
			if len(toks) == 0 || !asWhole && !strings.Contains(q, " "+strings.Join(toks, " ")+" ") {
				continue
			}
			numbered := false
			for _, t := range toks {
				numbered = numbered || gopodLookupNumber(t)
			}
			if numbered && !asWhole && !strings.Contains(askedToks, " "+strings.Join(toks, " ")+" ") {
				continue // a numbered name counts when the question names it, not when it's only who's asked ("Brobot 1, ...")
			}
			skipName := false
			for _, t := range toks {
				skipName = skipName || skip[t] || gopodLookupLittle[t]
			}
			if names[w] && !skipName && strings.Contains(raw, " "+strings.Join(strings.Fields(gopodLookupWordRE.ReplaceAllString(w, " ")), " ")+" ") {
				// a persona's own name is who the question is about: it counts whole
				if score := len(w) + 4; score > best {
					best = score
				}
				continue
			}
			score := 0
			phrase := gopodLookupPhraseReal(toks, skip) || numbered && !names[w] // a number makes a name of a common word ("brobot 0"); a persona's own name goes by the rule above
			// the whole question is this phrase ("what's gopod"): it counts, skip words and all
			whole := len(toks) > 1 && strings.TrimSpace(q) == strings.Join(toks, " ") || asWhole
			for _, t := range toks {
				// lookup_skip words don't pick a card on their own; in a phrase with a real word they count
				if len(t) >= 3 && (!skip[t] || phrase || whole) && !gopodLookupLittle[t] {
					score += len(t)
				}
			}
			if score >= 4 && score > best {
				best = score
			}
		}
		if best > 0 {
			hits = append(hits, hit{c, best})
		}
	}
	at := map[string]int{}
	for i, h := range hits {
		at[filepath.Clean(h.card.Path)] = i
	}
	byPath := map[string]gopodLookupCard{}
	for _, c := range gopodLookupCards() {
		byPath[filepath.Clean(c.Path)] = c
	}
	bump := func(path string, score int) {
		c, ok := byPath[filepath.Clean(path)]
		if !ok || score <= 0 {
			return
		}
		if i, seen := at[filepath.Clean(path)]; seen {
			if score > hits[i].score {
				hits[i].score = score
			}
			return
		}
		at[filepath.Clean(path)] = len(hits)
		hits = append(hits, hit{c, score})
	}
	for _, v := range gopodLookupVocab() {
		if !strings.Contains(q, " "+strings.Join(v.tokens, " ")+" ") {
			continue
		}
		score := 0
		phrase := gopodLookupPhraseReal(v.tokens, skip)
		for _, t := range v.tokens {
			if (!skip[t] || phrase) && !gopodLookupLittle[t] {
				score += len(t)
			}
		}
		if score >= 3 {
			bump(v.path, score)
		}
	}
	meaningful := map[string]bool{}
	if len(hits) == 0 {
		meaningful = gopodLookupMeaningful(question)
	}
	for _, c := range gopodLookupCards() {
		score := 0
		heads := " " + strings.Join(gopodLookupTokens(strings.TrimSuffix(filepath.Base(c.Path), ".md")+" "+strings.Join(c.Headings, " ")), " ") + " "
		for w := range meaningful {
			if strings.Contains(heads, " "+w+" ") {
				score += len(w)
			}
		}
		bump(c.Path, score)
	}
	if len(hits) == 0 {
		words := gopodLookupMeaningful(question)
		for _, c := range gopodLookupCards() {
			seen := map[string]bool{}
			for _, l := range c.Body {
				for _, w := range gopodLookupTokens(l) {
					if words[w] {
						seen[w] = true
					}
				}
			}
			if len(seen) >= 2 {
				score := 0
				for w := range seen {
					score += len(w)
				}
				hits = append(hits, hit{c, score})
			}
		}
	}
	// a tie goes to the card over its folder's pamphlet (a head card): the pamphlet is the hub; and
	// to any card over the welcome card (brain_chain.lookup_default: it welcomes, a card answers)
	pamphlet := func(p string) bool {
		return gopodIsHeadCard(filepath.Base(p)) && filepath.Dir(p) != gopodRepoRoot()
	}
	welcomeCard := filepath.Clean(filepath.Join(gopodRepoRoot(), strings.TrimSpace(gopodBrobotsSettings.BrainChain.LookupDefault)))
	atTop := func(p string) bool { return filepath.Clean(p) == welcomeCard }
	depth := gopodLookupDepth(question)
	if w := gopodBrobotsSettings.BrainChain.LookupDepthWeight; w > 0 {
		for i := range hits {
			hits[i].score += int(math.Round(w * depth[filepath.Clean(hits[i].card.Path)]))
		}
	}
	sort.SliceStable(hits, func(i, j int) bool {
		if hits[i].score != hits[j].score {
			return hits[i].score > hits[j].score
		}
		// a tie goes to the card whose whole text says most of the question's rarer words (gopodLookupDepth)
		if di, dj := depth[filepath.Clean(hits[i].card.Path)], depth[filepath.Clean(hits[j].card.Path)]; di != dj {
			return di > dj
		}
		if atTop(hits[i].card.Path) != atTop(hits[j].card.Path) {
			return !atTop(hits[i].card.Path)
		}
		return !pamphlet(hits[i].card.Path) && pamphlet(hits[j].card.Path)
	})
	return hits
}

// gopodLookupChoose: of the ranked picks, the cards an answer reads - up to lookup_max; a narrow look-up
// stops at lookup_decide_max, or at the first card more than 2 behind the best.
func gopodLookupChoose(hits []gopodLookupHit, wide bool) []gopodLookupCard {
	most := gopodBrobotsSettings.BrainChain.LookupMax
	var out []gopodLookupCard
	for _, h := range hits {
		if most > 0 && len(out) >= most || !wide && (len(out) >= gopodBrobotsSettings.BrainChain.LookupDecideMax || h.score < hits[0].score-2) {
			break
		}
		out = append(out, h.card)
	}
	return out
}

// gopodLookupHit: a card the look-up picked, with its score (its best phrase, plus its depth).
type gopodLookupHit struct {
	card  gopodLookupCard
	score int
}

// gopodLookupFor: self looks this card up - it names no one ("looked up by"), or names self.
func gopodLookupFor(c gopodLookupCard, self string) bool {
	if len(c.By) == 0 {
		return true
	}
	for _, who := range c.By {
		if strings.EqualFold(who, self) || (gopodAnyNamed(who) != "" && gopodAnyNamed(who) == gopodAnyNamed(self)) {
			return true
		}
	}
	return false
}

// gopodLookupFact: what the brain's FACT says from the cards - each card's first lines, then its
// other lines that say the question's words, no line twice, at most brain_chain.lookup_chars a
// card; and their names, for LOOKED UP.
func gopodLookupFact(self, question string) (fact string, sources []string) {
	fact, sources, _ = gopodLookupFactSwept(self, question, nil)
	return fact, sources
}

// gopodLookupFactSwept: gopodLookupFact, drilling past what the session already swept - recalled
// is card -> the points already given (gopodSweptRecall; nil: none). A card's points already given
// are left out, so it gives its next ones; with none new, it gives the ones already given (the
// brain has enough to answer). sweptBy: card -> the points this look-up gave.
func gopodLookupFactSwept(self, question string, recalled map[string][]string) (fact string, sources []string, sweptBy map[string][]string) {
	question = gopodFollowUpAsk(question)
	sweptBy = map[string][]string{}
	chars := gopodBrobotsSettings.BrainChain.LookupChars
	skipCard := map[string]bool{}
	if self != "" {
		if f := gopodPersonaProfileFile(self); f != "" {
			skipCard[filepath.Clean(f)] = true
		}
	}
	if f := gopodTopicTreeFind("math-aftermath-news-channel.md"); f != "" {
		skipCard[filepath.Clean(f)] = true
	}
	words := gopodLookupMeaningful(question)
	var facts []string
	said := map[string]bool{}
	for _, points := range recalled {
		for _, p := range points {
			said[strings.ToLower(p)] = true
		}
	}
	byName := map[string]gopodLookupCard{}
	for _, c := range gopodLookupCards() {
		byName[strings.ToLower(filepath.Base(c.Path))] = c
	}
	listed := map[string]bool{}
	// clean: a card line as a fact, whole - "" for a menu, a tree drawing, a setting, a label alone.
	clean := func(l string, headline bool) string {
		l = strings.TrimSpace(strings.NewReplacer("**", "", "`", "").Replace(l))
		if gopodLookupMenuLine(l) { // a line of links to other pages is a menu, not a fact
			return ""
		}
		l = gopodLookupLinkRE.ReplaceAllString(l, "$1") // a link reads as its text
		if strings.ContainsAny(l, "├└│") {              // a folder-tree drawing is not a fact
			return ""
		}
		l = strings.TrimRight(l, ". ")
		if v, ok := strings.CutPrefix(l, "My job title:"); ok {
			l = strings.TrimLeft(strings.TrimSpace(v), "- ")
		}
		lead := ""
		if headline {
			lead = " " // the headline: its "word:" start is a point, not a settings line
		}
		if l == "" || gopodLookupEmptyLabelRE.MatchString(l) || gopodLookupNameLabelRE.MatchString(l) || gopodLookupMachineRE.MatchString(lead+l) || gopodLookupAskLabelRE.MatchString(l) {
			return ""
		}
		return strings.TrimSpace(gopodLookupLabelRE.ReplaceAllString(l, ""))
	}
	drill := gopodBrobotsSettings.BrainChain.LookupDrillLines
	top := true // the best card is drilled into; the others give their summary
	take := func(c gopodLookupCard, chars int, swept bool) {
		name := filepath.Clean(c.Path)
		if listed[name] || !gopodLookupFor(c, self) {
			return
		}
		listed[name] = true
		sources = append(sources, gopodLookupName(c.Path))
		if skipCard[name] || chars < 0 { // listed only: the link budget is spent
			return
		}
		base := filepath.Base(c.Path)
		var lines []string // whole lines, each said once in the whole look-up
		add := func(l string, headline bool) bool {
			if l = clean(l, headline); l == "" || said[strings.ToLower(l)] {
				return false
			}
			if !headline { // a line that only says again what's already given (notes repeating the summary)
				given, fresh := strings.ToLower(strings.Join(lines, " ")), false
				for _, p := range gopodFlatPoints(l) {
					fresh = fresh || !strings.Contains(given, strings.ToLower(p))
				}
				if !fresh {
					return false
				}
			}
			said[strings.ToLower(l)] = true
			lines = append(lines, l)
			return true
		}
		for _, l := range c.Lines { // the summary sweep: the card's own summary, whole
			add(l, true)
		}
		if top { // the drill: the card's lines that say the most of the question, for their length
			top = false
			heading := map[string]bool{}
			for _, h := range c.Headings {
				heading[strings.ToLower(strings.TrimSpace(h))] = true
			}
			type line struct {
				text  string
				score float64
			}
			var picks []line
			for _, l := range c.Body {
				if heading[strings.ToLower(strings.TrimSpace(l))] {
					continue
				}
				toks := gopodLookupTokens(l)
				hit := map[string]bool{}
				for _, t := range toks {
					if words[t] {
						hit[t] = true
					}
				}
				if len(hit) > 0 {
					picks = append(picks, line{l, float64(len(hit)) / math.Sqrt(float64(len(toks)))})
				}
			}
			sort.SliceStable(picks, func(i, j int) bool { return picks[i].score > picks[j].score })
			n := 0
			for _, p := range picks {
				if n < drill && add(p.text, false) {
					n++
				}
			}
			for _, l := range c.Body { // nothing says the question's words: the card's first lines
				if len(lines) > 0 || n >= drill {
					break
				}
				if !heading[strings.ToLower(strings.TrimSpace(l))] && add(l, false) {
					n++
				}
			}
		}
		if len(lines) == 0 {
			if len(recalled[base]) > 0 { // nothing new: what was already given
				facts = append(facts, "["+strings.Join(recalled[base], " | ")+"]")
			}
			return
		}
		sweptBy[base] = lines
		t := strings.Join(lines, " | ")
		if chars > 0 && len(t) > chars {
			t = gopodCut(t, chars)
		}
		facts = append(facts, "["+strings.TrimSpace(gopodPersonaFill("", t))+"]")
	}
	most := gopodBrobotsSettings.BrainChain.LookupChainMax
	// the picked cards, then their "see also" cards, theirs in turn, to the chain's end - each card
	// once, at most lookup_chain_max of them; a linked card gives only its lines that say the
	// question's words.
	var queue []gopodLookupCard
	picked := gopodLookupWide(question)
	if len(picked) == 0 {
		if d := strings.TrimSpace(gopodBrobotsSettings.BrainChain.LookupDefault); d != "" {
			want := filepath.Clean(filepath.Join(gopodRepoRoot(), d))
			for _, c := range gopodLookupCards() {
				if filepath.Clean(c.Path) == want {
					take(c, chars, false)
					line := strings.TrimSpace(gopodBrobotsSettings.BrainChain.LookupDefaultLine)
					if line != "" {
						facts = append(facts, line)
					}
					break
				}
			}
		}
	}
	for _, c := range picked {
		take(c, chars, false)
		queue = append(queue, c)
	}
	if most > 0 { // the picked cards don't use up the chain: lookup_chain_max linked cards past them
		most += len(listed)
	}
	for len(queue) > 0 && (most <= 0 || len(listed) < most) {
		c := queue[0]
		queue = queue[1:]
		for _, l := range c.SeeAlso {
			if most > 0 && len(listed) >= most {
				break
			}
			if lc, ok := byName[strings.ToLower(l)]; ok && !listed[filepath.Clean(lc.Path)] {
				take(lc, -1, true)
				queue = append(queue, lc)
			}
		}
	}
	return strings.Join(facts, " "), sources, sweptBy
}

// gopodLookupMachineRE: a line that's a setting (a key: value), a build note or a path - not a fact
// to say.
// gopodLookupLinkRE: a markdown link - [text](target)
var gopodLookupLinkRE = regexp.MustCompile(`\[([^\]]+)\]\([^)]*\)`)

// gopodLookupMenuLine: a line that's three or more links and little else ("Part of X - A · B · C")
// - a page's menu, not a fact.
func gopodLookupMenuLine(l string) bool {
	if len(gopodLookupLinkRE.FindAllString(l, -1)) < 3 {
		return false
	}
	rest := gopodLookupLinkRE.ReplaceAllString(l, "")
	rest = strings.NewReplacer("·", "", "|", "", "-", "", ",", "", "Part of", "", "See also", "", "see also", "").Replace(rest)
	return len(strings.TrimSpace(rest)) < 20
}

var gopodLookupMachineRE = regexp.MustCompile(`^_?[a-z][a-z0-9_.\[\]]*:\s|\b20\d\d-\d\d-\d\d\b|operator:|[\w-]+/[\w./-]+\.(md|go|js|json|py)\b|\b[\w-]+\.(jpg|jpeg|png|gif|webp|wav|mp3|mp4|txt)\b`)

// gopodLookupKeyRE: a heading's settings key in brackets ("(battery_watch.ask_states)") - the code's
// address for it, never a word to say.
var gopodLookupKeyRE = regexp.MustCompile(`\s*\(([a-z][a-z0-9]*[_.])+[a-z0-9_.\[\]]*\)`)

// gopodLookupEmptyLabelRE: a label line whose value is empty.
var gopodLookupEmptyLabelRE = regexp.MustCompile(`^[^:]{1,40}:\s*\.?\s*$`)

// gopodLookupAskLabelRE: a card's ask line ("ask 3: ...") - a question to ask, not a fact.
var gopodLookupAskLabelRE = regexp.MustCompile(`(?i)^ask( \d+)?:`)

// gopodLookupLabelRE: a card's head label on a line ("notes 3: ") - the points after it are the facts.
var gopodLookupLabelRE = regexp.MustCompile(`(?i)^(notes|summary)( \d+)?:\s*`)

// gopodFlatPointCutRE: where a line cuts into its value points.
var gopodFlatPointCutRE = regexp.MustCompile(`\s+\|\s+|[.;:!]\s+|,\s+|\s+-\s+`)

// gopodFlatPoints: a line as its flat value points ("Foodmath: the math in party food, the kit" ->
// Foodmath, the math in party food, the kit) - so the same point from two lines is said once.
func gopodFlatPoints(l string) []string {
	var out []string
	for _, p := range gopodFlatPointCutRE.Split(l, -1) {
		if p = strings.Trim(strings.TrimSpace(p), ".,;:! "); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// gopodLookupNameLabelRE: a card's own name labels - said for him, not a fact.
var gopodLookupNameLabelRE = regexp.MustCompile(`^My (informal name|name)\b`)

// gopodLookupMeaningful: a question's words worth matching a line on (stemmed; not the little
// words, not lookup_skip's).
func gopodLookupMeaningful(question string) map[string]bool {
	skip := map[string]bool{}
	for _, w := range gopodBrobotsSettings.BrainChain.LookupSkip {
		skip[gopodLookupStem(strings.ToLower(strings.TrimSpace(w)))] = true
	}
	out := map[string]bool{}
	for _, t := range gopodLookupTokens(question) {
		if len(t) >= 4 && !skip[t] && !gopodLookupLittle[t] {
			out[t] = true
		}
	}
	return out
}

// gopodLookupDepth: each card's depth for the question - its whole text (words, head lines, headings,
// body, file name) against the question's meaningful words that some card is picked by, a word fewer
// cards say counting for more (BM25): of two cards a question's phrase picks alike, the one that goes
// deeper into it. A folder's head card goes by its own head only: its body points to the other cards.
func gopodLookupDepth(question string) map[string]float64 {
	idx := gopodLookupDepthIndex()
	out := map[string]float64{}
	words := map[string]bool{}
	for w := range gopodLookupMeaningful(question) {
		if idx.listed[w] {
			words[w] = true
		}
	}
	if len(words) == 0 || idx.avg == 0 {
		return out
	}
	const k1, b = 1.2, 0.75
	n := float64(len(idx.docs))
	for _, d := range idx.docs {
		score := 0.0
		for w := range words {
			f := float64(d.tf[w])
			if f == 0 {
				continue
			}
			has := float64(idx.has[w])
			idf := math.Log(1 + (n-has+0.5)/(has+0.5))
			score += idf * f * (k1 + 1) / (f + k1*(1-b+b*float64(d.n)/idx.avg))
		}
		if score > 0 {
			out[d.path] = score
		}
	}
	return out
}

// gopodDepthIndex: every card's word counts for gopodLookupDepth, made again when the look-up reads
// its cards again (gopodLookupCards).
type gopodDepthIndex struct {
	docs   []gopodDepthDoc
	has    map[string]int  // how many cards say each word
	listed map[string]bool // the words cards are picked by (their words lines)
	avg    float64         // a card's words, on average
}

type gopodDepthDoc struct {
	path string
	tf   map[string]int
	n    int
}

var gopodDepthCache = struct {
	sync.Mutex
	of    *gopodLookupCard
	count int
	idx   gopodDepthIndex
}{}

func gopodLookupDepthIndex() gopodDepthIndex {
	cards := gopodLookupCards()
	gopodDepthCache.Lock()
	defer gopodDepthCache.Unlock()
	c := &gopodDepthCache
	if len(cards) > 0 && c.of == &cards[0] && c.count == len(cards) {
		return c.idx
	}
	idx := gopodDepthIndex{has: map[string]int{}, listed: map[string]bool{}}
	total := 0
	for _, card := range cards {
		for _, w := range card.Words {
			for _, t := range gopodLookupTokens(w) {
				idx.listed[t] = true
			}
		}
		text := strings.TrimSuffix(filepath.Base(card.Path), ".md") + " " + strings.Join(card.Words, " ") + " " + strings.Join(card.Lines, " ")
		if !(gopodIsHeadCard(filepath.Base(card.Path)) && filepath.Dir(card.Path) != gopodRepoRoot()) {
			text += " " + strings.Join(card.Headings, " ") + " " + strings.Join(card.Body, " ")
		}
		d := gopodDepthDoc{path: filepath.Clean(card.Path), tf: map[string]int{}}
		for _, t := range gopodLookupTokens(text) {
			d.n++
			if d.tf[t] == 0 {
				idx.has[t]++
			}
			d.tf[t]++
		}
		total += d.n
		idx.docs = append(idx.docs, d)
	}
	if len(idx.docs) > 0 {
		idx.avg = float64(total) / float64(len(idx.docs))
	}
	c.of, c.count, c.idx = nil, len(cards), idx
	if len(cards) > 0 {
		c.of = &cards[0]
	}
	return idx
}

// gopodLookupName: a card as the bubble names it - its file, or its folder for a README.
func gopodLookupName(path string) string {
	if gopodIsHeadCard(filepath.Base(path)) && filepath.Dir(path) != gopodRepoRoot() {
		return filepath.Base(filepath.Dir(path)) + "/" + filepath.Base(path)
	}
	return filepath.Base(path)
}

// gopodNonsenseLine: a line with none of brain_chain.real_words and no card its words pick gets
// brain_chain.nonsense_line, said as is; "" otherwise.
func gopodNonsenseLine(text string) string {
	bc := gopodBrobotsSettings.BrainChain
	t := strings.TrimSpace(text)
	if bc.NonsenseLine == "" || t == "" || gopodIsIntro(t) || len(gopodLookup(t)) > 0 {
		return ""
	}
	words := strings.FieldsFunc(strings.ToLower(t), func(r rune) bool { return !unicode.IsLetter(r) && r != '\'' })
	for _, w := range words {
		w, _, _ = strings.Cut(w, "'") // what's, who's, you're: the word before the apostrophe
		for _, real := range strings.Split(bc.RealWords, ",") {
			if w == strings.ToLower(strings.TrimSpace(real)) {
				return ""
			}
		}
	}
	return strings.ReplaceAll(bc.NonsenseLine, "{asked}", t)
}

// gopodLookupVocab: index 1 - each topic's words (the words people say) and the repo file its topic
// tells (its source, else its own card), read with the cards.
type gopodVocabEntry struct {
	tokens []string
	path   string
}

var gopodVocabCache = struct {
	sync.Mutex
	at      time.Time
	entries []gopodVocabEntry
}{}

func gopodLookupVocab() []gopodVocabEntry {
	gopodVocabCache.Lock()
	defer gopodVocabCache.Unlock()
	if gopodVocabCache.entries != nil && time.Since(gopodVocabCache.at) < time.Minute {
		return gopodVocabCache.entries
	}
	// index 1, built from the cards as they are now (gopod_repo_index.go).
	var out []gopodVocabEntry
	index := gopodReadWordsIndex()
	var rels []string
	for rel := range index {
		rels = append(rels, rel)
	}
	sort.Strings(rels) // a fixed order: ties land the same way every time
	for _, rel := range rels {
		words := index[rel]
		path := filepath.Join(gopodRepoRoot(), rel)
		for _, w := range words {
			if toks := gopodLookupTokens(w); len(toks) > 0 {
				out = append(out, gopodVocabEntry{toks, path})
			}
		}
	}
	gopodVocabCache.entries, gopodVocabCache.at = out, time.Now()
	return out
}

// ## EOF
