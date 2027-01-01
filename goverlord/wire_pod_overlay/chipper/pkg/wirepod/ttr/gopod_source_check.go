// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_source_check.go
package wirepod_ttr

import (
	"encoding/json"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/kercre123/wire-pod/chipper/pkg/logger"
)

var gopodUnfilledRE = regexp.MustCompile(`\{(name|nickname|job|self|cast|first|middle|last|fullname|task|asked)\}`)

// gopodSelfLines: the Self lines every profile has, for the intro.
var gopodSelfLines = []string{"My name", "My job title"}

// gopodSourceCheck: the problems, and how many things were checked.
func gopodSourceCheck() ([]string, int) {
	whos := map[string]bool{"Brobot 1": true, "Brobot 2": true}
	for k := range gopodBrobotsSettings.Managers.Personas {
		whos[k] = true
	}
	var mu sync.Mutex
	var problems []string
	checked := 0
	add := func(p ...string) {
		mu.Lock()
		problems = append(problems, p...)
		mu.Unlock()
	}
	count := func(n int) {
		mu.Lock()
		checked += n
		mu.Unlock()
	}
	var wg sync.WaitGroup
	for who := range whos {
		wg.Add(1)
		go func(who string) {
			defer wg.Done()
			p, n := gopodSourceCheckPersona(who)
			add(p...)
			count(n)
		}(who)
	}
	wg.Add(1)
	go func() {
		defer wg.Done()
		p, n := gopodSourceCheckKeys()
		add(p...)
		count(n)
	}()
	wg.Add(1)
	go func() {
		defer wg.Done()
		p, n := gopodSchemaCheck(whos)
		add(p...)
		count(n)
	}()
	wg.Add(1)
	go func() {
		defer wg.Done()
		breaks, gaps, n := gopodValueGridCheck(gopodValueGrid())
		add(breaks...)
		count(n)
		for _, g := range gaps { // the cards' to-do, not a break
			logger.Println("GOPOD_GRID " + g)
		}
	}()
	wg.Wait()
	if strings.TrimSpace(gopodBrobotsSettings.BrainChain.Roster) != "" {
		roster := gopodCrewRoster()
		for _, c := range gopodBrobotsSettings.HereNow.Cast {
			if c.Who == gopodBrobotsSettings.BrainChain.OperatorWho {
				continue
			}
			count(1)
			if roster[strings.ToLower(gopodCallName(c.Who))] == "" && roster[strings.ToLower(c.Who)] == "" {
				add("roster: " + gopodCallName(c.Who) + " has no line in " + gopodBrobotsSettings.BrainChain.Roster)
			}
		}
	}
	count(1)
	if sb := gopodBrobotsSettings.SystemBubble; strings.TrimSpace(sb.VoicePersona) != "" {
		hp := gopodPersona(sb.VoicePersona)
		if strings.TrimSpace(hp.Name) == "" || (strings.Contains(sb.Label, "{job}") && strings.TrimSpace(hp.JobName) == "") {
			add("headers: system_bubble.label " + sb.Label + " can't fill from " + sb.VoicePersona + "'s labels (its profile head)")
		}
	}
	sort.Strings(problems)
	return problems, checked
}

// gopodSourceCheckPersona: one participant, from his source up.
func gopodSourceCheckPersona(who string) ([]string, int) {
	var out []string
	n := 0
	bad := func(layer, what string) { out = append(out, "source "+who+" ("+layer+"): "+what) }
	n++
	head, sections := gopodPersonaProfileRead(gopodPersonaProfileFile(who))
	if head == nil {
		bad("0 source", "no profile ("+gopodPersonaProfileFile(who)+")")
		return out, n
	}
	if strings.TrimSpace(head["label"]) == "" {
		bad("0 source", "his profile has no \"# <full name>\" label")
	}
	raw := gopodPersonaProfileRawSelf(who)
	for _, label := range gopodSelfLines {
		n++
		v, ok := raw[label]
		switch {
		case !ok:
			bad("0 source", "his Self has no \""+label+"\" line (the intro needs it)")
		case strings.HasSuffix(v, "(to come)"):
			bad("0 source", "his Self \""+label+"\" is still to come")
		}
	}
	_, persona := gopodBrobotsSettings.Managers.Personas[who]
	filled := map[string]string{
		"profile":      gopodPersonaProfileText(who),
		"intro recipe": gopodIntroRecipe(who, "introduce yourself"),
	}
	if persona {
		filled["prompt"] = gopodPersonaPrompt(who)
		filled["who-line"] = gopodPersonaFill(who, gopodBrobotsSettings.Managers.Personas[who].WhoLine)
	}
	for _, c := range gopodBrobotsSettings.HereNow.Cast {
		if c.Who == who {
			filled["cast line"] = gopodPersonaFill(who, c.Line)
		}
	}
	for what, text := range filled {
		n++
		if m := gopodUnfilledRE.FindString(text); m != "" {
			bad("1 labels", "his "+what+" has "+m+" unfilled")
		}
	}
	_ = sections
	if persona {
		n++
		if gopodReporterVoice(who) == "" {
			bad("2 voice", "no voice (reporter_voices.hosts, or voice_of)")
		}
	}
	n++
	inCast := false
	for _, c := range gopodBrobotsSettings.HereNow.Cast {
		inCast = inCast || c.Who == who
	}
	if !inCast {
		bad("3 the chat", "not in here_now.cast - nobody else knows he's here")
	}
	return out, n
}

// gopodPersonaProfileRawSelf: his Self lines by label, as written (to come too).
func gopodPersonaProfileRawSelf(who string) map[string]string {
	out := map[string]string{}
	path := gopodPersonaProfileFile(who)
	data := gopodReadFileString(path)
	inSelf := false
	for _, line := range strings.Split(data, "\n") {
		t := strings.TrimSpace(line)
		if strings.HasPrefix(t, "## ") {
			inSelf = strings.TrimSpace(t[3:]) == "Self"
			continue
		}
		if !inSelf {
			continue
		}
		if m := gopodProfilePointRE.FindStringSubmatch(t); m != nil {
			if k, v, ok := strings.Cut(m[1], ":"); ok {
				out[strings.TrimSpace(k)] = strings.TrimSpace(v)
			}
		}
	}
	return out
}

// gopodSourceCheckKeys: 4 the keys - every live numpad key reaches someone.
func gopodSourceCheckKeys() ([]string, int) {
	m, _, err := gopodNumpadMap()
	if err != nil {
		return []string{"source numpad (4 the keys): the map can't be read: " + err.Error()}, 1
	}
	var out []string
	n := 0
	try := func(key string) {
		n++
		if _, _, err := gopodNumpadBrobot(key); err != nil {
			out = append(out, "source numpad (4 the keys): "+key+" is live in the map but reaches nobody: "+err.Error())
		}
	}
	for key, e := range m.NumlockOn {
		if e.Status == "live" {
			try(key)
		}
	}
	for key, e := range m.NumlockOff {
		if e.Status == "live" {
			try(key + gopodNumlockOffSuffix)
		}
	}
	try(gopodNumpadAllKey)
	// one persona a key, one persona a Cozmo or Scout (two share each Vector)
	has := map[string]string{}
	hosts := gopodPersonaProfileHosts(gopodBrobotsSettings)
	sort.Strings(hosts)
	for _, who := range hosts {
		var mine []string
		keys, line := gopodNumpadCardKeys(who)
		for _, k := range keys {
			mine = append(mine, fmt.Sprintf("%s off=%v", k.Key, k.Off))
		}
		if line != "" && len(keys) != len(strings.Split(line, ",")) && !strings.HasPrefix(line, "none") && !strings.HasPrefix(line, "(") {
			out = append(out, "source numpad (4 the keys): "+who+"'s card: \"- key: "+line+"\" isn't a key (KP3, or KP3 off)")
		}
		if robot, body, _ := gopodRobotOf(who); robot != "" && body != "Vector" {
			mine = append(mine, robot)
		}
		for _, x := range mine {
			if has[x] != "" {
				out = append(out, "source numpad (4 the keys): "+has[x]+" and "+who+" both have "+strings.TrimSuffix(strings.Replace(x, " off=true", " (NumLock off)", 1), " off=false")+" on their cards")
			}
			has[x] = who
		}
	}
	return out, n
}

// gopodReadFileString: a file's text, "" when it can't be read.
func gopodReadFileString(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return string(data)
}

// gopodSchemaShape: a topic-cluster md's shape - its head's keys ("- **job:**"), its "## " sections
// in order, and its Self lines' labels ("My name").
type gopodSchemaShape struct {
	keys, sections, self []string
	blank, misnumbered   []string // head keys with nothing after them; sections whose points don't count 1, 2, 3
	points               map[string]int
}

func gopodSchemaShapeOf(path string) (gopodSchemaShape, bool) {
	var s gopodSchemaShape
	data, err := os.ReadFile(path)
	if err != nil {
		return s, false
	}
	s.points = map[string]int{}
	inHead, section := true, ""
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		switch {
		case inHead && line == "---":
			inHead = false
		case inHead && strings.HasPrefix(line, "- "):
			if k, v, ok := gopodTopicHeadKV(line); ok {
				s.keys = append(s.keys, k)
				if v == "" {
					s.blank = append(s.blank, k)
				}
			}
		case !inHead && strings.HasPrefix(line, "## "):
			section = strings.TrimSpace(strings.TrimPrefix(line, "## "))
			s.sections = append(s.sections, section)
		case !inHead && gopodProfilePointRE.MatchString(line):
			s.points[section]++
			if n, _, _ := strings.Cut(line, "."); n != strconv.Itoa(s.points[section]) && !slices.Contains(s.misnumbered, section) {
				s.misnumbered = append(s.misnumbered, section)
			}
			if section == "Self" {
				if label, _, ok := strings.Cut(gopodProfilePointRE.FindStringSubmatch(line)[1], ":"); ok {
					s.self = append(s.self, label)
				}
			}
		}
	}
	return s, true
}

func gopodSchemaCheck(whos map[string]bool) ([]string, int) {
	var out []string
	n := 0
	has := func(list []string, v string) bool {
		for _, x := range list {
			if strings.EqualFold(x, v) {
				return true
			}
		}
		return false
	}
	if schemaPath := gopodTopicTreeFind("persona-schema.md"); schemaPath != "" {
		schema, _ := gopodSchemaShapeOf(schemaPath)
		files := map[string]bool{}
		for who := range whos {
			p := gopodPersonaProfileFile(who)
			files[p] = true
		}
		jobSchema, jobOK := gopodSchemaShapeOf(gopodTopicTreeFind("job-schema.md"))
		for p := range files {
			if jobOK {
				n++
				job := gopodPersonaJobFile(p)
				jobShape, ok := gopodSchemaShapeOf(job)
				if job == "" || !ok {
					out = append(out, "schema "+filepath.Base(p)+": no job card ("+strings.TrimSuffix(filepath.Base(p), ".md")+"-job.md, job-schema.md)")
				} else {
					for _, sec := range jobSchema.sections {
						n++
						if !has(jobShape.sections, sec) {
							out = append(out, "schema "+filepath.Base(job)+": no \"## "+sec+"\" section (job-schema.md)")
						}
					}
				}
			}
			shape, ok := gopodSchemaShapeOf(p)
			n++
			if !ok {
				continue
			}
			name := filepath.Base(p)
			for _, k := range schema.keys {
				if k == "why" || k == "about" || k == "nickname history" { // a story may be blank
					continue
				}
				n++
				if !has(shape.keys, k) {
					out = append(out, "schema "+name+": no \"- "+k+":\" head line (persona-schema.md)")
				} else if has(shape.blank, k) {
					out = append(out, "schema "+name+": \"- "+k+":\" is blank - write it, or (to come) (persona-schema.md)")
				}
			}
			at := -1
			for _, sec := range schema.sections {
				n++
				i := slices.IndexFunc(shape.sections, func(x string) bool { return strings.EqualFold(x, sec) })
				switch {
				case i < 0:
					out = append(out, "schema "+name+": no \"## "+sec+"\" section (persona-schema.md)")
				case shape.points[shape.sections[i]] == 0:
					out = append(out, "schema "+name+": \"## "+sec+"\" is empty - write it, or 1. (to come) (persona-schema.md)")
				case i < at:
					out = append(out, "schema "+name+": \"## "+sec+"\" is out of order (persona-schema.md)")
				}
				if i > at {
					at = i
				}
			}
			for _, sec := range shape.misnumbered {
				out = append(out, "schema "+name+": \"## "+sec+"\"'s points don't count 1, 2, 3, one fact a line (persona-schema.md)")
			}
			for _, label := range schema.self {
				n++
				if !has(shape.self, label) {
					out = append(out, "schema "+name+": its Self has no \""+label+"\" line (persona-schema.md)")
				}
			}
		}
	}
	if schemaPath := gopodTopicTreeFind("company-schema.md"); schemaPath != "" {
		schema, _ := gopodSchemaShapeOf(schemaPath)
		_ = filepath.WalkDir(filepath.Dir(schemaPath), func(p string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(p, ".md") || p == schemaPath {
				return nil
			}
			shape, ok := gopodSchemaShapeOf(p)
			if !ok || !has(shape.sections, "Our company") {
				return nil
			}
			for _, sec := range schema.sections {
				n++
				switch {
				case !has(shape.sections, sec):
					out = append(out, "schema "+filepath.Base(p)+": no \"## "+sec+"\" section (company-schema.md)")
				case shape.points[sec] != schema.points[sec]:
					out = append(out, "schema "+filepath.Base(p)+": \"## "+sec+"\" has "+strconv.Itoa(shape.points[sec])+" points, company-schema.md has "+strconv.Itoa(schema.points[sec]))
				}
			}
			return nil
		})
	}
	more, m := gopodSchemaCheckGame()
	cards, c := gopodSchemaCheckCards()
	return append(append(out, more...), cards...), n + m + c
}

var gopodSchemaLinkRE = regexp.MustCompile(`\]\(([^)#\s]+)`)

// gopodSchemaCheckCards: every card in the look-up's pool against card-schema.md (a persona card's
// Self holds its summary - persona-schema.md), and every folder's README.md reached from the repo's
// README.md, link by link (card-schema.md's Folders).
func gopodSchemaCheckCards() ([]string, int) {
	schema := gopodSchemaRequired(gopodTopicTreeFind("card-schema.md"))
	req := schema["Required"]
	var playReq []string
	for sec, keys := range schema {
		if strings.HasPrefix(sec, "Required on playable cards") {
			playReq = keys
		}
	}
	if req == nil {
		return nil, 0
	}
	var out []string
	n := 0
	root := gopodRepoRoot()
	rel := func(p string) string {
		if r, err := filepath.Rel(root, p); err == nil {
			return filepath.ToSlash(r)
		}
		return p
	}
	sep := string(filepath.Separator)
	for _, c := range gopodLookupCards() {
		data, err := os.ReadFile(c.Path)
		if err != nil {
			continue
		}
		var heads []string
		for _, l := range strings.Split(string(data), "\n") {
			if t := strings.TrimSpace(l); t != "" && !gopodIsSectionHead(t) {
				if heads = append(heads, t); len(heads) == 2 {
					break
				}
			}
		}
		if len(heads) < 2 || !strings.HasPrefix(heads[0], "# ") || !strings.HasPrefix(heads[1], "- ") {
			continue // a page, not a card (a song's story.md)
		}
		if strings.Contains(c.Path, sep+"personas"+sep) && filepath.Base(c.Path) != "README.md" {
			continue
		}
		if strings.Contains(c.Path, sep+"_always"+sep) && filepath.Base(c.Path) != "README.md" {
			continue // an always-in-play card's answer is built live (What else: the topics left)
		}
		head := gopodSchemaHead(c.Path)
		for _, k := range req {
			n++
			if strings.TrimSpace(head[k]) == "" {
				out = append(out, "schema card "+rel(c.Path)+": no "+k+" line (card-schema.md)")
			}
		}
		r := rel(c.Path)
		playable := (strings.Contains(r, "/topic_clusters/company/") || strings.HasPrefix(r, "docs/alias_play_studio/") || strings.HasPrefix(r, "docs/gopod_projects/")) && path.Base(r) != "chapter.md"
		for _, k := range playReq {
			if !playable {
				break
			}
			n++
			if strings.TrimSpace(head[k]) == "" && strings.TrimSpace(head["people call me"]) == "" && strings.TrimSpace(head["people call us"]) == "" {
				out = append(out, "schema card "+r+": no "+k+" line - a playable card (card-schema.md)")
			}
		}
	}
	files, err := gopodRepoListed(root)
	if err != nil {
		return out, n
	}
	tracked := map[string]bool{}
	for _, f := range files {
		tracked[filepath.ToSlash(f)] = true
	}
	seen := map[string]bool{}
	todo := append([]string{"README.md"}, gopodDropInReached(root)...) // a drop-in is reached by its anchor finding it
	for len(todo) > 0 {
		f := todo[len(todo)-1]
		todo = todo[:len(todo)-1]
		if seen[f] || !tracked[f] {
			continue
		}
		seen[f] = true
		data, err := os.ReadFile(filepath.Join(root, f))
		if err != nil {
			continue
		}
		for _, m := range gopodSchemaLinkRE.FindAllStringSubmatch(string(data), -1) {
			link := strings.ReplaceAll(m[1], "%20", " ")
			if strings.Contains(link, "://") || strings.HasPrefix(link, "mailto:") {
				continue
			}
			t := path.Clean(path.Join(path.Dir(f), link))
			switch {
			case tracked[t] && strings.HasSuffix(t, ".md"):
				todo = append(todo, t)
			case tracked[path.Join(t, "README.md")]:
				todo = append(todo, path.Join(t, "README.md"))
			}
		}
	}
	for f := range tracked {
		if path.Base(f) != "README.md" || f == "README.md" {
			continue
		}
		skip := false
		for _, d := range strings.Split(path.Dir(f), "/") {
			if (strings.HasPrefix(d, "_") && d != "_always") || d == "locks" || strings.HasPrefix(d, "z") {
				skip = true
			}
		}
		if skip {
			continue
		}
		n++
		if !seen[f] {
			out = append(out, "schema folder "+path.Dir(f)+": its README.md isn't linked from the README.md above it (card-schema.md)")
		}
	}
	sort.Strings(out)
	return out, n
}

// gopodSchemaRequired: a schema file's listed lines - the points of its "## Required..." and "##
// Known..." sections, each its name (before ":"), by section.
func gopodSchemaRequired(path string) map[string][]string {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	out := map[string][]string{}
	section := ""
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "## ") {
			section = strings.TrimSpace(strings.TrimPrefix(line, "## "))
			continue
		}
		if m := gopodProfilePointRE.FindStringSubmatch(line); m != nil && (strings.HasPrefix(section, "Required") || strings.HasPrefix(section, "Known")) {
			name := m[1]
			if strings.HasPrefix(section, "Required") {
				name, _, _ = strings.Cut(m[1], ":") // "label: what it is"; a known part is its whole name
			}
			out[section] = append(out[section], strings.TrimSpace(name))
		}
	}
	return out
}

// gopodSchemaCheckGame: every game card against topic-schema.md, every chapter against
// chapter-schema.md (and every card's chapter is one of them), every song folder against
// song-schema.md - the schemas are the Ops manual's (company/ops_manual/schemas/), found by name.
func gopodSchemaCheckGame() ([]string, int) {
	var out []string
	n := 0
	chapters := map[string]bool{}
	if req := gopodSchemaRequired(gopodTopicTreeFind("chapter-schema.md"))["Required"]; req != nil {
		files, _ := filepath.Glob(filepath.Join(gopodChaptersDir(), "*", "chapter.md"))
		for _, f := range files {
			head := gopodSchemaHead(f)
			chapters[strings.ToLower(head["label"])] = true
			for _, k := range req {
				n++
				if strings.TrimSpace(head[k]) == "" {
					out = append(out, "schema chapter "+filepath.Base(filepath.Dir(f))+": no "+k+" line (chapter-schema.md)")
				}
			}
		}
	}
	if req := gopodSchemaRequired(gopodTopicTreeFind("topic-schema.md"))["Required"]; req != nil {
		for _, c := range gopodTopicDocCardsAll() {
			head := map[string]string{}
			if at := strings.Index(c.Text, "\n---\n"); at >= 0 {
				for _, line := range strings.Split(c.Text[:at], "\n") {
					if k, v, ok := gopodTopicHeadKV(line); ok {
						head[k] = v
					}
				}
			}
			where := "topic " + c.File + " (" + filepath.Base(c.Path) + ")"
			for _, k := range req {
				n++
				switch {
				case strings.TrimSpace(head[k]) == "":
					out = append(out, "schema "+where+": no "+k+" line (topic-schema.md)")
				case k == "chapter" && len(chapters) > 0 && !chapters[strings.ToLower(head[k])]:
					out = append(out, "schema "+where+": its chapter \""+head[k]+"\" isn't a chapter (chapter-schema.md)")
				}
			}
		}
	}
	songs := filepath.Join(gopodRepoRoot(), "goverlord", "runtime", "songs")
	if req := gopodSchemaRequired(gopodTopicTreeFind("run-schema.md")); req != nil {
		for _, run := range gopodBrobotsSettings.Game.Runs {
			raw, _ := json.Marshal(run)
			var m map[string]any
			_ = json.Unmarshal(raw, &m)
			pending, _ := m["pending"].(bool)
			keys := append([]string{}, req["Required"]...)
			if !pending {
				keys = append(keys, req["Required unless pending"]...)
			}
			for _, k := range keys {
				n++
				v := strings.TrimSpace(fmt.Sprint(m[k]))
				switch {
				case m[k] == nil || v == "":
					out = append(out, "schema run "+run.Name+": no "+k+" (run-schema.md)")
				case k == "song":
					if _, err := os.Stat(filepath.Join(songs, v)); err != nil {
						out = append(out, "schema run "+run.Name+": its song "+v+" isn't a song folder (run-schema.md)")
					}
				}
			}
		}
	}
	if req := gopodSchemaRequired(gopodTopicTreeFind("answer-chain-schema.md")); req != nil {
		known := map[string]bool{}
		for _, part := range req["Known parts"] {
			known[part] = true
		}
		for name, c := range gopodBrobotsSettings.AnswerChains {
			if c.From != "" {
				n++
				if _, ok := gopodBrobotsSettings.AnswerChains[c.From]; !ok {
					out = append(out, "schema answer chain "+name+": from "+c.From+", no such chain (answer-chain-schema.md)")
				}
			}
			for _, part := range c.Parts {
				n++
				if !known[part] {
					out = append(out, "schema answer chain "+name+": part "+part+" isn't a known part (answer-chain-schema.md)")
				}
			}
		}
	}
	req := gopodSchemaRequired(gopodTopicTreeFind("song-schema.md"))
	if req != nil {
		dirs, _ := os.ReadDir(songs)
		for _, d := range dirs {
			if !d.IsDir() || strings.HasPrefix(d.Name(), "_") || d.Name() == "tools" {
				continue
			}
			dir := filepath.Join(songs, d.Name())
			var knobs map[string]json.RawMessage
			data, err := os.ReadFile(filepath.Join(dir, "knobs.json"))
			if err == nil && json.Unmarshal(data, &knobs) != nil {
				out = append(out, "schema song "+d.Name()+": knobs.json doesn't read (song-schema.md)")
				continue
			}
			if _, wip := knobs["_comment"]; wip && len(knobs) == 1 {
				continue // a song still being written
			}
			// The opener warm-up (song_type llm_warm): its steps, in order (llm-warm-schema.md).
			var kind string
			_ = json.Unmarshal(knobs["song_type"], &kind)
			if warm := gopodSchemaRequired(gopodTopicTreeFind("llm-warm-schema.md"))["Required steps, in order"]; kind == "llm_warm" && warm != nil {
				var steps []struct {
					Note string `json:"note"`
				}
				_ = json.Unmarshal(knobs["steps"], &steps)
				n++
				var got []string
				for _, s := range steps {
					got = append(got, s.Note)
				}
				if strings.Join(got, " ") != strings.Join(warm, " ") {
					out = append(out, "schema song "+d.Name()+": its steps "+strings.Join(got, ", ")+" aren't the opener's "+strings.Join(warm, ", ")+" (llm-warm-schema.md)")
				}
			}
			for _, f := range req["Required files"] {
				n++
				if _, err := os.Stat(filepath.Join(dir, f)); err != nil {
					out = append(out, "schema song "+d.Name()+": no "+f+" (song-schema.md)")
				}
			}
			for _, k := range req["Required in knobs.json"] {
				n++
				if knobs != nil && knobs[k] == nil {
					out = append(out, "schema song "+d.Name()+": its knobs.json has no "+k+" (song-schema.md)")
				}
			}
		}
	}
	return out, n
}

// gopodSchemaHead: a topic-cluster md's head lines (its "# " label and "- **k:**" lines).
func gopodSchemaHead(path string) map[string]string {
	head := map[string]string{}
	data, err := os.ReadFile(path)
	if err != nil {
		return head
	}
	for _, line := range strings.Split(string(data), "\n") {
		if strings.TrimSpace(line) == "---" {
			break
		}
		if k, v, ok := gopodTopicHeadKV(line); ok {
			head[k] = v
		}
	}
	return head
}

// ## EOF
