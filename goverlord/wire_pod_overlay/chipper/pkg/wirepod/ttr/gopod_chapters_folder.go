// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_chapters_folder.go
package wirepod_ttr

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// The game's topics live in a chapters folder:
// the game's chapters folder: GOPOD_CHAPTERS_DIR, else the folder whose head card says it holds the
// game ("- **holds:** game") - wherever it sits.

// gopodChaptersDir: the chapters folder - moved, found by its name under topic_clusters/.
func gopodChaptersDir() string {
	if p := strings.TrimSpace(os.Getenv("GOPOD_CHAPTERS_DIR")); p != "" {
		return gopodTopicPath(p)
	}
	if dirs := gopodFoldersHolding("game"); len(dirs) > 0 {
		return dirs[0]
	}
	return ""
}

// gopodTopicExt / gopodChapterFile: a topic-cluster file, and a chapter's own file.
const (
	gopodTopicExt    = ".md"
	gopodChapterFile = "chapter.md"
)

// gopodTopicHeadKV reads one settings line of a topic-cluster file: "# label" is the label (a
// chapter's title), "- **key:** value" a setting (a bare "key: value" still reads).
// gopodSectionHeads: a page's two labelled parts - the game's cards (its settings) and the part for people.
var gopodSectionHeads = map[string]bool{"gopod ai game cards": true, "for humans": true}

// gopodIsSectionHead: the line is one of those two headings ("**GOPOD AI Game Cards:**", "**For Humans**").
func gopodIsSectionHead(line string) bool {
	t := strings.TrimSpace(line)
	if !strings.HasPrefix(t, "**") {
		return false
	}
	return gopodSectionHeads[strings.ToLower(strings.TrimSuffix(strings.TrimSpace(strings.Trim(t, "*")), ":"))]
}

func gopodTopicHeadKV(line string) (key, value string, ok bool) {
	t := strings.TrimSpace(line)
	if strings.HasPrefix(t, "# ") {
		return "label", strings.TrimSpace(t[2:]), true
	}
	if strings.HasPrefix(t, "- ") || strings.HasPrefix(t, "* ") {
		t = strings.TrimSpace(t[2:])
	}
	if strings.HasPrefix(t, "**") {
		if end := strings.Index(t[2:], "**"); end >= 0 {
			k := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(t[2:2+end]), ":"))
			rest := strings.TrimSpace(t[2+end+2:])
			rest = strings.TrimSpace(strings.TrimPrefix(rest, ":"))
			if gopodSectionHeads[strings.ToLower(k)] {
				return "", "", false // a section's own heading, not a setting
			}
			if k != "" {
				return strings.ToLower(k), rest, true
			}
		}
		return "", "", false
	}
	if k, v, found := strings.Cut(t, ":"); found && strings.TrimSpace(k) != "" && !strings.ContainsAny(strings.TrimSpace(k), "#*") {
		return strings.ToLower(strings.TrimSpace(k)), strings.TrimSpace(v), true
	}
	return "", "", false
}

// gopodTopicHeadLine writes one settings line the format's way.
func gopodTopicHeadLine(key, value string) string {
	if key == "label" || key == "title" {
		return "# " + value
	}
	return "- **" + key + ":** " + value
}

type gopodTopicFile struct {
	Name               string
	Path               string
	Label              string
	Words              []string
	Pictures           []string
	Reminder           string
	Sentences          *int
	SayLines           map[int]string
	Notes              map[int]string
	StartLines         []string
	EndLines           []string
	Summary            string
	Sources            []string
	Ask                string
	Asks               map[int]string
	Pre, Post, Closing string
}

type gopodChapterFolder struct {
	Title   string
	Summary string
	DropIn  bool // "folder: drop-in" on its chapter card: an outside business, not GOPOD's own
	Topics  []gopodTopicFile
}

var gopodTopicNumberPrefix = regexp.MustCompile(`^\d+_`)

// gopodReadChaptersFolder reads every chapter folder in order, and the topics that belong to no
// chapter (folders starting with "_", read first).
func gopodReadChaptersFolder() (chapters []gopodChapterFolder, always []gopodTopicFile, summary string) {
	key := gopodChaptersKey()
	if key != "" {
		k := &gopodChaptersKept
		k.Lock()
		if k.key == key {
			chapters, always, summary = k.chapters[:len(k.chapters):len(k.chapters)], k.always[:len(k.always):len(k.always)], k.summary
			k.Unlock()
			return
		}
		k.Unlock()
		defer func() {
			if key == gopodChaptersKey() { // nothing changed while it read
				k.Lock()
				k.key, k.chapters, k.always, k.summary = key, chapters, always, summary
				k.Unlock()
			}
		}()
	}
	return gopodReadChaptersFolderFresh()
}

// gopodReadChaptersFolderFresh: the card list, read from the folders now.
func gopodReadChaptersFolderFresh() (chapters []gopodChapterFolder, always []gopodTopicFile, summary string) {
	if data, err := gopodCardRead(filepath.Join(gopodChaptersDir(), "summary.txt")); err == nil {
		summary = strings.TrimSpace(string(data))
	}
	taken := map[string]bool{}
	entries, _ := os.ReadDir(gopodChaptersDir())
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name() < entries[j].Name() })
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		dir := filepath.Join(gopodChaptersDir(), e.Name())
		c := gopodChapterFolder{}
		if data, err := gopodCardRead(filepath.Join(dir, gopodChapterFile)); err == nil {
			head, _ := gopodSplitTopicFile(string(data))
			for _, kv := range head {
				switch kv[0] {
				case "title", "label":
					c.Title = kv[1]
				case "summary":
					c.Summary = kv[1]
				case "folder":
					c.DropIn = kv[1] == "drop-in"
				}
			}
		}
		c.Topics = gopodReadTopicFiles(dir, c.Title)
		for i, t := range c.Topics {
			if taken[t.Name] { // two folders can each have a "menu" card: the second keeps its folder's name too
				c.Topics[i].Name = t.Name + "_" + gopodTopicNumberPrefix.ReplaceAllString(e.Name(), "")
			}
			taken[c.Topics[i].Name] = true
		}
		if strings.HasPrefix(e.Name(), "_") {
			always = append(always, c.Topics...)
			continue
		}
		if len(c.Topics) == 0 {
			continue // an empty folder, or one still being made, is no chapter
		}
		if c.Title == "" { // no chapter.md yet: the folder's own name
			c.Title = gopodNameWords(e.Name())
		}
		chapters = append(chapters, c)
	}
	return chapters, always, summary
}

func gopodReadTopicFiles(dir, chapter string) []gopodTopicFile {
	type file struct{ name, path string }
	var files []file
	_ = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		name := ""
		if err == nil {
			name = d.Name()
		}
		switch {
		case err != nil:
			return nil // gone while we looked
		case d.IsDir() && path != dir && (strings.HasPrefix(name, "_") || strings.HasPrefix(name, ".")):
			return fs.SkipDir
		case d.IsDir() || !strings.HasSuffix(name, gopodTopicExt) || strings.HasPrefix(name, ".") || name == gopodChapterFile || gopodIsHeadCard(name):
			return nil
		}
		files = append(files, file{name, path}) // a folder inside the chapter's folder is in the chapter
		return nil
	})
	for _, c := range gopodTopicDocCardsAll() {
		if strings.EqualFold(c.Chapter, chapter) {
			files = append(files, file{c.File, c.Path})
		}
	}
	sort.Slice(files, func(i, j int) bool { return files[i].name < files[j].name })
	var out []gopodTopicFile
	for _, e := range files {
		path := e.path
		data, err := gopodTopicFileRead(path)
		if err != nil {
			continue
		}
		t := gopodTopicFile{
			Name:     gopodTopicNumberPrefix.ReplaceAllString(strings.TrimSuffix(e.name, gopodTopicExt), ""),
			Path:     path,
			SayLines: map[int]string{},
			Notes:    map[int]string{},
		}
		head, body := gopodSplitTopicFile(string(data))
		for _, kv := range head {
			key, value := kv[0], kv[1]
			switch {
			case key == "label":
				t.Label = value
			case key == "words":
				t.Words = gopodSameWordsExpand(gopodCommaList(value))
			case key == "pictures":
				t.Pictures = gopodCommaList(value)
			case key == "reminder":
				t.Reminder = value
			case key == "sentences":
				if n, err := strconv.Atoi(value); err == nil {
					t.Sentences = &n
				}
			case key == "summary":
				t.Summary = value
			case key == "source":
				t.Sources = gopodCommaList(value)
			case key == "ask":
				t.Ask = value
			case key == "pre":
				t.Pre = value
			case key == "post":
				t.Post = value
			case key == "closing":
				t.Closing = value
			case key == "start line":
				t.StartLines = append(t.StartLines, value)
			case key == "end line":
				t.EndLines = append(t.EndLines, value)
			case strings.HasPrefix(key, "notes "):
				if n, err := strconv.Atoi(strings.TrimSpace(strings.TrimPrefix(key, "notes "))); err == nil {
					t.Notes[n] = value
				}
			case strings.HasPrefix(key, "ask "):
				if n, err := strconv.Atoi(strings.TrimSpace(strings.TrimPrefix(key, "ask "))); err == nil {
					if t.Asks == nil {
						t.Asks = map[int]string{}
					}
					t.Asks[n] = value
				}
			case strings.HasPrefix(key, "say "):
				if n, err := strconv.Atoi(strings.TrimSpace(strings.TrimPrefix(key, "say "))); err == nil {
					t.SayLines[n] = value
				}
			}
		}
		for _, l := range strings.Split(body, "\n") { // ask N's point is said as written, unless a say N differs
			if m := gopodArrangePointNRE.FindStringSubmatch(strings.TrimSpace(l)); m != nil {
				n, _ := strconv.Atoi(m[1])
				if _, asked := t.Asks[n]; asked && t.SayLines[n] == "" {
					t.SayLines[n] = strings.TrimSpace(m[2])
				}
			}
		}
		if strings.TrimSpace(body) == "" && t.Summary == "" {
			continue // nothing on it yet: not a card in play
		}
		if len(t.Words) == 0 { // a card that names no words is found by its own name
			t.Words = gopodSameWordsExpand([]string{gopodNameWords(t.Name)})
			if l := strings.ToLower(t.Label); l != "" && l != t.Words[0] {
				t.Words = append(t.Words, l)
			}
		}
		out = append(out, t)
	}
	return out
}

// gopodNameWords: a folder's or card's file name as words - "18_birthday_twins" is "birthday twins".
func gopodNameWords(name string) string {
	return strings.ReplaceAll(gopodTopicNumberPrefix.ReplaceAllString(strings.TrimSuffix(name, gopodTopicExt), ""), "_", " ")
}

// a repo-root doc (topic_clusters.root_docs) holds the game's topics as folded game cards - the
// topic's text, whole, between its mark and </details>; its chapter line names the chapter by
// title, its mark orders it there:
const gopodTopicDocMark = "<!-- gopod topic: "

type gopodTopicDocCard struct {
	Chapter, File, Path, Text string
	From, To                  int // the card's lines: after the mark, up to </details>
}

func gopodTopicDocCards(doc string) []gopodTopicDocCard {
	return gopodCardDocCards(doc, func(data []byte) []gopodTopicDocCard { return gopodTopicDocCardsIn(doc, data) })
}

// gopodTopicDocCardsIn: the game cards in a root doc's text.
func gopodTopicDocCardsIn(doc string, data []byte) []gopodTopicDocCard {
	lines := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
	var out []gopodTopicDocCard
	for i, l := range lines {
		t := strings.TrimSpace(l)
		if !strings.HasPrefix(t, gopodTopicDocMark) || !strings.HasSuffix(t, "-->") {
			continue
		}
		slot := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(t, gopodTopicDocMark), "-->"))
		end := i + 1
		for end < len(lines) && strings.TrimSpace(lines[end]) != "</details>" {
			end++
		}
		c := gopodTopicDocCard{File: slot + gopodTopicExt, Path: doc + "#" + slot,
			Text: strings.Trim(strings.Join(lines[i+1:end], "\n"), "\n") + "\n", From: i + 1, To: end}
		head, _ := gopodSplitTopicFile(c.Text)
		for _, kv := range head {
			if kv[0] == "chapter" {
				c.Chapter = kv[1]
			}
		}
		out = append(out, c)
	}
	return out
}

// gopodTopicDocsFound: the repo's docs that carry a folded game card - every .md with the gopod
// topic mark, found, not listed (the look-up's private rule: no z* or .local.md file, no dot folder).
func gopodTopicDocsFound() []string {
	root := gopodRepoRoot()
	var docs []string
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		name := d.Name()
		if d.IsDir() {
			if p != root && strings.HasPrefix(name, ".") {
				return fs.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(name, ".md") || strings.HasPrefix(name, "z") || strings.HasSuffix(name, ".local.md") {
			return nil
		}
		if data, err := gopodCardRead(p); err == nil && strings.Contains(string(data), gopodTopicDocMark) {
			if rel, err := filepath.Rel(root, p); err == nil {
				docs = append(docs, rel)
			}
		}
		return nil
	})
	sort.Strings(docs)
	return docs
}

func gopodTopicDocCardsAll() []gopodTopicDocCard {
	var out []gopodTopicDocCard
	docs, _ := gopodTopicRootDocsSetting.Load().([]string)
	for _, d := range docs {
		out = append(out, gopodTopicDocCards(filepath.Join(gopodRepoRoot(), d))...)
	}
	return out
}

// gopodTopicDocCardAt: the card a "<doc>#<mark>" path names.
func gopodTopicDocCardAt(path string) (gopodTopicDocCard, bool) {
	doc, slot, ok := strings.Cut(path, gopodTopicExt+"#")
	if !ok {
		return gopodTopicDocCard{}, false
	}
	for _, c := range gopodTopicDocCards(doc + gopodTopicExt) {
		if c.Path == doc+gopodTopicExt+"#"+slot {
			return c, true
		}
	}
	return gopodTopicDocCard{}, false
}

// gopodTopicFileRead: a topic file, or a root doc's game card.
func gopodTopicFileRead(path string) ([]byte, error) {
	if strings.Contains(path, gopodTopicExt+"#") {
		c, ok := gopodTopicDocCardAt(path)
		if !ok {
			return nil, os.ErrNotExist
		}
		return []byte(c.Text), nil
	}
	data, err := gopodCardRead(path)
	if err != nil {
		return nil, err
	}
	return []byte(strings.ToValidUTF8(strings.TrimPrefix(string(data), "\ufeff"), "")), nil
}

// gopodTopicFileWrite: a topic file, or the game card inside its root doc.
func gopodTopicFileWrite(path string, data []byte) error {
	c, ok := gopodTopicDocCardAt(path)
	if !ok {
		return gopodWriteFileSafe(path, data)
	}
	doc := path[:strings.Index(path, "#")]
	raw, err := os.ReadFile(doc)
	if err != nil {
		return err
	}
	lines := strings.Split(strings.ReplaceAll(string(raw), "\r\n", "\n"), "\n")
	card := append([]string{""}, strings.Split(strings.Trim(string(data), "\n"), "\n")...)
	out := append(append(append([]string{}, lines[:c.From]...), append(card, "")...), lines[c.To:]...)
	return gopodWriteFileSafe(doc, []byte(strings.Join(out, "\n")))
}

// gopodSplitTopicFile splits a file into its settings lines (gopodTopicHeadKV) (before a "---"
// line) and the facts (after it).
func gopodSplitTopicFile(text string) (head [][2]string, body string) {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	for i, line := range lines {
		if strings.TrimSpace(line) == "---" {
			body = strings.Join(lines[i+1:], "\n")
			break
		}
		if k, v, ok := gopodTopicHeadKV(line); ok {
			head = append(head, [2]string{k, v})
		}
	}
	return head, body
}

func gopodCommaList(value string) []string {
	var out []string
	for _, w := range strings.Split(value, ",") {
		if w = strings.TrimSpace(w); w != "" {
			out = append(out, w)
		}
	}
	return out
}

// gopodTopicRegistry: every topic, in load order (no-chapter topics first, then chapter by
// chapter), read fresh from the folder.
func gopodTopicRegistry() []scenarioPacketEntry {
	chapters, always, _ := gopodReadChaptersFolder()
	var out []scenarioPacketEntry
	add := func(t gopodTopicFile) {
		out = append(out, scenarioPacketEntry{Name: t.Name, File: t.Path, Triggers: append(append([]string{}, t.Words...), gopodDocNameWords(t)...)})
	}
	for _, t := range always {
		add(t)
	}
	for _, c := range chapters {
		for _, t := range c.Topics {
			add(t)
		}
	}
	return out
}

// gopodReadTopicFacts returns the facts part of a topic file (after "---").
func gopodReadTopicFacts(path string) ([]byte, error) {
	data, err := gopodTopicFileRead(path)
	if err != nil {
		return nil, err
	}
	_, body := gopodSplitTopicFile(string(data))
	return []byte(strings.TrimSpace(body) + "\n"), nil
}

// gopodApplyChaptersFolder fills the settings' topic parts from the folder: the chapters and
// labels, the pictures, the say-lines and reminders, the sentence budgets, and the topics' scripted
// lines (ahead of the settings' own lines).
func gopodApplyChaptersFolder(s *gopodBrobotsSettingsFile) {
	gopodSameWords = s.BrainChain.SameWords
	gopodTopicRootDocsSetting.Store(gopodTopicDocsFound()) // the game cards, while the settings load
	chapters, always, summary := gopodReadChaptersFolder()
	if len(chapters) == 0 && len(always) == 0 {
		return
	}
	if summary != "" {
		s.Chapters.Summary = summary
	}
	type chapterJSON struct {
		Title   string   `json:"title"`
		Summary string   `json:"summary"`
		DropIn  bool     `json:"drop_in"`
		Topics  []string `json:"topics"`
	}
	type snippetJSON struct {
		When  string   `json:"when"`
		At    string   `json:"at,omitempty"`
		Lines []string `json:"lines"`
	}
	var chapterList []chapterJSON
	var snippets []snippetJSON
	labels := map[string]string{}
	pictures := map[string][]string{}
	sayLines := map[string]string{}
	reminders := map[string]string{}
	notes := map[string]string{}
	sentences := map[string]int{}
	topic := func(t gopodTopicFile) {
		if t.Label != "" {
			labels[t.Name] = t.Label
		}
		if len(t.Pictures) > 0 {
			pictures[t.Name] = t.Pictures
		}
		for n, line := range t.SayLines {
			sayLines[t.Name+" "+strconv.Itoa(n)] = line
		}
		for n, line := range t.Notes {
			notes[t.Name+" "+strconv.Itoa(n)] = line
		}
		if t.Reminder != "" {
			reminders[t.Name] = t.Reminder
		}
		if t.Sentences != nil {
			sentences[t.Name] = *t.Sentences
		}
		if len(t.StartLines) > 0 {
			snippets = append(snippets, snippetJSON{When: t.Name, Lines: t.StartLines})
		}
		if len(t.EndLines) > 0 {
			snippets = append(snippets, snippetJSON{When: t.Name, At: "end", Lines: t.EndLines})
		}
	}
	topicNames := map[string]bool{}
	for _, t := range always {
		topic(t)
		topicNames[t.Name] = true
	}
	var questions []gopodGameQuestion
	for _, c := range chapters {
		cj := chapterJSON{Title: c.Title, Summary: c.Summary, DropIn: c.DropIn}
		for _, t := range c.Topics {
			topic(t)
			topicNames[t.Name] = true
			cj.Topics = append(cj.Topics, t.Name)
			// The game's questions, in chapter order, each from its own card (ask N).
			var ns []int
			for n := range t.Asks {
				ns = append(ns, n)
			}
			sort.Ints(ns)
			for _, n := range ns {
				ask := strings.TrimSpace(t.Asks[n])
				to, _, _ := strings.Cut(ask, ",")
				questions = append(questions, gopodGameQuestion{Chapter: c.Title, Topic: t.Name, To: strings.TrimSpace(to), Ask: ask, Point: n})
			}
		}
		chapterList = append(chapterList, cj)
	}
	s.GameQuestions = questions
	own, _ := json.Marshal(s.ScriptedSnippets.Lines)
	var ownLines []map[string]any
	json.Unmarshal(own, &ownLines)
	var lines []any
	for _, l := range snippets {
		lines = append(lines, l)
	}
	for _, l := range ownLines {
		if when, _ := l["when"].(string); !topicNames[when] {
			lines = append(lines, l)
		}
	}
	fill := func(v any, into any) {
		data, _ := json.Marshal(v)
		json.Unmarshal(data, into)
	}
	s.Chapters.Chapters = nil
	fill(chapterList, &s.Chapters.Chapters)
	s.ScriptedSnippets.Lines = nil
	fill(lines, &s.ScriptedSnippets.Lines)
	s.Chapters.TopicLabels = labels
	s.TopicPictures.Pictures = pictures
	s.ValuePoints.SayLines = sayLines
	s.ValuePoints.Notes = notes
	s.ValuePoints.Reminders = reminders
	s.ReplyTighten.TopicSentences = sentences
}

// gopodDocNameWords: a card is also found by the file name of the page it's sourced from
// ("wired-pod.md") - the name as written, so a plain "social media" question stays with its own card.
func gopodDocNameWords(t gopodTopicFile) []string {
	var out []string
	for _, s := range t.Sources {
		if doc := strings.TrimSpace(strings.SplitN(s, "#", 2)[0]); doc != "" {
			out = append(out, strings.ToLower(filepath.Base(doc)))
		}
	}
	if doc, _, ok := strings.Cut(t.Path, gopodTopicExt+"#"); ok {
		out = append(out, strings.ToLower(filepath.Base(doc)+gopodTopicExt))
	}
	return out
}
