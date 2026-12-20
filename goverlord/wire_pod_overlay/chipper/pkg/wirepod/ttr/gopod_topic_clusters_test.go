// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_topic_clusters_test.go
package wirepod_ttr

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// the clusters are the one source - the settings files don't hold their values, and every value
// reaches Wire-Pod and the page.
func TestTopicClusters(t *testing.T) {
	if problems, n := gopodClustersCheck(); len(problems) > 0 || n < 40 {
		t.Fatalf("clusters: %d points, problems %v", n, problems)
	}
	s := *gopodBrobotsSettings
	if !strings.HasPrefix(s.Session.StartedText, "{run} started. Right away, sir.") || !strings.Contains(s.Session.CompleteText, "optimal execution") {
		t.Errorf("the Butler's run lines: %q / %q", s.Session.StartedText, s.Session.CompleteText)
	}
	if len(s.GoldenAnswers) != 2 || s.GoldenAnswers[0].Queries[0] != "what is ai wordplay" || !strings.HasPrefix(s.GoldenAnswers[0].Line, "AI wordplay: the fun challenges") {
		t.Errorf("golden answers: %+v", s.GoldenAnswers)
	}
	if len(s.Nicknames.Titles) != 2 || len(s.Nicknames.List) < 10 || s.Nicknames.List[0] != "gear-head" {
		t.Errorf("nicknames: %+v", s.Nicknames)
	}
	tp := s.TopicPictures
	if len(tp.EggsKeep) != 5 || tp.EggNames["roast_battle"] != "Roast Battle" || len(tp.NotListed) != 3 || len(tp.NotEggs) != 2 {
		t.Errorf("easter eggs: keep %v names %v", tp.EggsKeep, tp.EggNames)
	}
	if len(s.ValuePoints.ReminderEggs) != 2 || s.ValuePoints.ReminderEggs[1].Label != "Get Photo" || s.Photo.EggName != "Get Photo" || len(s.Photo.AskPhrases) != 7 {
		t.Errorf("phrase eggs: %+v, photo %q %v", s.ValuePoints.ReminderEggs, s.Photo.EggName, s.Photo.AskPhrases)
	}
	data, _ := gopodSettingsMerged()
	var page map[string]json.RawMessage
	if json.Unmarshal(gopodClustersOverlay(data), &page) != nil || !strings.Contains(string(page["session"]), "Right away, sir") || !strings.Contains(string(page["golden_answers"]), "AI wordplay") {
		t.Error("the page's settings don't carry the clusters")
	}
	if strings.Contains(string(data), "Executing your commands through Goverlord") || strings.Contains(string(data), "squeaky treads") || strings.Contains(string(data), "\"egg_names\"") {
		t.Error("a cluster's value is still in the settings files")
	}
}

// the shell window's words): the system texts and the help list come from system-texts.md and
// system-help.md - a status line keeps its leading spaces, "\n" is a break, " | " stays words, and
// the help keeps its columns.
func TestSystemTextsFromClusters(t *testing.T) {
	st := gopodBrobotsSettings.SystemText
	if len(st) < 150 {
		t.Fatalf("system texts: %d, want the cluster's ~168", len(st))
	}
	if v := st["system_status.page_here"]; !strings.HasPrefix(v, "  chat page") {
		t.Errorf("status line lost its column: %q", v)
	}
	if v := st["system_robots.system_brobot_beat_alias_1"]; !strings.Contains(v, "\n{out2}") {
		t.Errorf("line break lost: %q", v)
	}
	if v := st["system_edit.system_topic_topic_words_add"]; !strings.Contains(v, " | words ") {
		t.Errorf("\" | \" not kept as words: %q", v)
	}
	help := gopodBrobotsSettings.SystemHelp.Lines
	if len(help) < 50 || !strings.HasPrefix(help[1], "  system-set ") {
		t.Errorf("help list or its columns lost: %d lines, %q", len(help), help)
	}
}

// each persona's settings come from its own profile's "## My settings (managers.personas.<HOST>)" -
// and the profile's own sections stay out of the settings.
func TestPersonaSettingsFromProfiles(t *testing.T) {
	per := gopodBrobotsSettings.Managers.Personas
	for _, host := range []string{"CHALK", "PLAYHEAD", "GIT REPO", "CACHE PYC", "INTEL 404 PNFH", "INTEL 404 PNFT", "CAMEO", "BUTLER"} {
		if p, ok := per[host]; !ok || p.Host != host || p.Prompt == "" || p.WhoLine == "" {
			t.Errorf("%s: settings not read from its profile: %+v", host, p)
		}
	}
	if len(per["PLAYHEAD"].WIP) != 1 || per["BUTLER"].VoiceOf != "Goverlord" {
		t.Errorf("PLAYHEAD's wip list or the Butler's voice_of lost: %q %q", per["PLAYHEAD"].WIP, per["BUTLER"].VoiceOf)
	}
	if v := gopodPersonaProfileText("CHALK"); strings.Contains(v, "who_line:") {
		t.Errorf("the settings section leaked into CHALK's profile lines: %q", v)
	}
}

// the Brobots' brain and reply rules): brobot-brain.md, reply-rules.md and big-picture.md fill the
// brain - a backticked value keeps its leading space, the brain's lines are a line each, "\n" stays
// a break.
func TestBrainFromClusters(t *testing.T) {
	bc := gopodBrobotsSettings.BrainChain
	if bc.CastMe != " (me)" || !strings.HasPrefix(bc.RemindersPart, " Reminders:") {
		t.Errorf("backticked texts lost their space: %q %q", bc.CastMe, bc.RemindersPart)
	}
	if len(bc.IntroFact) != 6 || bc.IntroFact[0] != "I'm the proud {my_job_title}." || len(bc.Lines) != 8 || bc.Lines[0] != "WHO: {who}" || bc.Lines[1] != "WHERE: {aura}" || bc.Lines[2] != "WHAT: {what}" || bc.Lines[3] != "FACT: {fact}" || bc.Lines[4] != "RELEVANT MEMORY FOUND: {memory}" || bc.Lines[5] != "ROUTE: {route}" || bc.Lines[6] != "ROOM: {room}" || !strings.HasPrefix(bc.Lines[7], "In the chat:") {
		t.Errorf("brain lines: %q %q", bc.IntroFact, bc.Lines)
	}
	if len(gopodBrobotsSettings.ReplyTighten.NotSentenceEnds) == 0 || !strings.Contains(gopodBrobotsSettings.Summary.FactsNote, "\n") {
		t.Errorf("reply rules or the summary's line break lost")
	}
}

// spice, here and now, host pairs): spice.md, here-and-now.md and host-pairs.md fill them; each
// pair's words; "; " keeps its space.
func TestCastWordsFromClusters(t *testing.T) {
	if len(gopodBrobotsSettings.Spice.Exclamations) == 0 || gopodBrobotsSettings.Spice.Text == "" {
		t.Error("spice not read from spice.md")
	}
	if gopodBrobotsSettings.HereNow.CastJoin != "; " || gopodBrobotsSettings.HereNow.Genders["Brobot 1"] == "" {
		t.Errorf("here and now: %q %q", gopodBrobotsSettings.HereNow.CastJoin, gopodBrobotsSettings.HereNow.Genders)
	}
	p := gopodBrobotsSettings.HostPairs["Brobot 1 & Brobot 2"]
	if len(p.Hosts) != 2 || p.Banter == "" {
		t.Errorf("the brothers' pair: %+v", p)
	}
}

// the Goverlord level): the reporters' opening and closing and the sign-off are "who: line" points
// in preshow.md, in order; the page's words and the Butler's own persona text come from their
// files.
func TestPreshowFromClusters(t *testing.T) {
	rv := gopodBrobotsSettings.ReporterVoices
	if len(rv.Opening) < 5 || rv.Opening[0].Host != "CHALK reporter" || !strings.HasPrefix(rv.Opening[0].Text, "Okay. We're about to go live.") {
		t.Errorf("opening: %+v", rv.Opening)
	}
	if len(rv.Closing) == 0 || len(gopodBrobotsSettings.SignOff.Lines) == 0 || rv.SystemPersona == "" {
		t.Error("closing, sign-off or the Butler's persona not read from their files")
	}
}

// system-set on a value a cluster fills says which file to edit - it never writes the settings file
// the cluster would win over.
func TestSystemSetNamesTheCluster(t *testing.T) {
	if f := gopodClusterHolds("spice.exclamations"); f != "spice.md" {
		t.Errorf("spice.exclamations: %q, want spice.md", f)
	}
	if f := gopodClusterHolds("managers.personas.CHALK.prompt"); f != "chalk-bored.md" {
		t.Errorf("CHALK's prompt: %q, want chalk-bored.md", f)
	}
	if f := gopodClusterHolds("spice.pick"); f != "" {
		t.Errorf("spice.pick is in the settings, not %q", f)
	}
	if out := gopodSystemSetPath("spice.text", "x"); !strings.Contains(out, "spice.md") {
		t.Errorf("system-set on a cluster value: %q", out)
	}
}

// the game, pictures, math, photo, notices): their words come from game-words.md,
// topic-pictures.md, math.md, photo.md and bubble-notices.md - a card keeps its line break, "• "
// its space.
func TestOtherWordsFromClusters(t *testing.T) {
	s := *gopodBrobotsSettings
	if s.Math.Bullet != "• " || !strings.Contains(s.TopicPictures.Cards["roast_battle"], "\n") {
		t.Errorf("math bullet or a card's line break lost: %q %q", s.Math.Bullet, s.TopicPictures.Cards["roast_battle"])
	}
	if s.Game.WinText == "" || len(s.Photo.StallLines) == 0 || s.BubbleNotices.ValuePoints.Score == "" {
		t.Error("game, photo or the notice's score line not read from its file")
	}
}

// a number in the place is a list's entry, "(path[])" a line list, a bare number/true/false/[] is
// typed, a backticked number stays text, and an entry out of order is a problem, not a guess.
func TestClusterFormatNestedAndTyped(t *testing.T) {
	all := map[string]json.RawMessage{"x": json.RawMessage(`{"keep": 1}`)}
	blocks := map[string]any{}
	var v any
	_ = json.Unmarshal(all["x"], &v)
	blocks["x"] = v
	node, set, bad := gopodClusterPlace(blocks, "x", []string{"items", "0"})
	if bad != "" || node != nil {
		t.Fatalf("first entry: %v %q", node, bad)
	}
	set(map[string]any{"cmd": "a"})
	if _, _, bad := gopodClusterPlace(blocks, "x", []string{"items", "2"}); bad == "" {
		t.Error("entry 2 before entry 1 wasn't a problem")
	}
	if n, ok := gopodClusterTyped("60"); !ok || n != float64(60) {
		t.Errorf("60: %v %v", n, ok)
	}
	if b, ok := gopodClusterTyped("true"); !ok || b != true {
		t.Errorf("true: %v", b)
	}
	if l, ok := gopodClusterTyped("[]"); !ok || len(l.([]any)) != 0 {
		t.Errorf("[]: %v", l)
	}
	if _, ok := gopodClusterTyped("29%"); ok {
		t.Error("29% read as a number")
	}
	if blocks["x"].(map[string]any)["keep"] != float64(1) {
		t.Error("the settings' own value was lost")
	}
	merged, _ := gopodSettingsMerged()
	var page struct {
		SystemMenu struct {
			Groups []struct {
				Tour  []string `json:"tour"`
				Items []struct {
					Cmd string `json:"cmd"`
					Run bool   `json:"run"`
				} `json:"items"`
			} `json:"groups"`
		} `json:"system_menu"`
	}
	_ = json.Unmarshal(gopodClustersOverlay(merged), &page)
	menu := page.SystemMenu.Groups
	if len(menu) != 11 || len(menu[0].Tour) == 0 || menu[0].Items[2].Cmd != "system-status" || !menu[0].Items[2].Run {
		t.Errorf("system menu from system-menu.md: %d groups", len(menu))
	}
	if len(gopodBrobotsSettings.Managers.Takes) != 4 || len(gopodBrobotsSettings.HereNow.Cast) == 0 {
		t.Error("takes or the cast not read from their files")
	}
}

// the run cards, the topics' map, DocBS, the roast dial, addressing and the brand words come from
// their files - an empty list or group ("[]", "{}") stays one.
func TestNestedGroupsFromClusters(t *testing.T) {
	merged, _ := gopodSettingsFull()
	var s struct {
		Game struct {
			Runs []map[string]any `json:"runs"`
		} `json:"game"`
		ValuePoints struct {
			Funnels    [][]string          `json:"funnels"`
			CoreTopics map[string][]string `json:"core_topics"`
		} `json:"value_points"`
	}
	if err := json.Unmarshal(merged, &s); err != nil {
		t.Fatal(err)
	}
	for i, r := range s.Game.Runs { // every run the cards hold, however many: each has its name
		if n, _ := r["name"].(string); n == "" {
			t.Errorf("game run %d has no name", i)
		}
	}
	if len(s.Game.Runs) == 0 || len(s.ValuePoints.Funnels) != 3 || len(s.ValuePoints.CoreTopics) == 0 {
		t.Errorf("runs %d, funnels %d, core topics %d", len(s.Game.Runs), len(s.ValuePoints.Funnels), len(s.ValuePoints.CoreTopics))
	}
	if exp, _ := s.Game.Runs[0]["experience"].(map[string]any); exp == nil || exp["takes"] == nil {
		t.Errorf("an empty group was lost: %v", exp)
	}
	bs := *gopodBrobotsSettings
	if len(bs.DocBS.Chains) == 0 || len(bs.RoastDial.Levels) != 4 || len(bs.Addressing.Names["Brobot 1"]) == 0 || len(bs.ReplyTighten.BrandWords) != 4 {
		t.Error("DocBS, the roast dial, addressing or the brand words not read from their files")
	}
}

// the texts left in the settings files only come down - more than topic_clusters.words_left_allowed
// fails the deploy, so a new spoken line goes into a topic-cluster, not the settings.
func TestWordsLeftOnlyComeDown(t *testing.T) {
	left, allowed := gopodWordsLeft()
	if len(left) > allowed {
		t.Errorf("%d texts in the settings files, %d allowed - put the new ones in a topic-cluster: %q", len(left), allowed, left)
	}
}

// LOCKED: KEYS can be asked about anything in the system tour - each scripture's own ask finds its
// own card in system_scrolls/ (the look-up's pool is the whole tracked repo).
func TestKeysFindsTheTour(t *testing.T) {
	dirs, _ := filepath.Glob(filepath.Join(gopodRepoRoot(), gopodTorahDir, "scripture-*", "README.md"))
	if len(dirs) == 0 {
		t.Fatal("no scriptures")
	}
	keys := gopodBrobotsSettings.SystemBubble.VoicePersona
	for _, p := range dirs {
		ask := ""
		data, _ := os.ReadFile(p)
		for _, l := range strings.Split(string(data), "\n") {
			if k, v, ok := gopodTopicHeadKV(l); ok && k == "ask" {
				ask = v
				break
			}
		}
		if ask == "" {
			continue
		}
		_, src := gopodLookupFact(keys, ask)
		want := filepath.Base(filepath.Dir(p)) + "/README.md"
		if len(src) == 0 || src[0] != want {
			t.Errorf("KEYS, %q: cards %v, want %s first", ask, src, want)
		}
	}
}

// LOCKED: a new session reads the topic folders again (gopodChaptersReload in gopodGameReset) - the
// reminders' chapters are the folders as they are, not as they were at Wire-Pod's start.
func TestSessionReadsTopicFolders(t *testing.T) {
	saved := gopodBrobotsSettings.Chapters.Chapters
	defer func() { gopodBrobotsSettings.Chapters.Chapters = saved }()
	gopodBrobotsSettings.Chapters.Chapters = nil
	gopodGameReset("test")
	chapters, _, _ := gopodReadChaptersFolder()
	if got := len(gopodBrobotsSettings.Chapters.Chapters); got != len(chapters) || got == 0 {
		t.Errorf("after a session reset: %d chapters, the folders have %d", got, len(chapters))
	}
}

// LOCKED: the repo is one topic-cluster, root to leaf - every .md a card, every folder a head
// card (gopodPlayableGaps). The gaps only come down: more than topic_clusters.playable_cards_allowed
// / playable_folders_allowed fails the deploy; fewer, lower the number.
func TestPlayableOnlyComesDown(t *testing.T) {
	merged, err := gopodSettingsMerged()
	if err != nil {
		t.Fatal(err)
	}
	var s struct {
		TopicClusters struct {
			Cards   int `json:"playable_cards_allowed"`
			Folders int `json:"playable_folders_allowed"`
		} `json:"topic_clusters"`
	}
	if err := json.Unmarshal(merged, &s); err != nil {
		t.Fatal(err)
	}
	cards, folders := gopodPlayableGaps(gopodRepoRoot())
	if len(cards) == 0 && len(folders) == 0 && s.TopicClusters.Cards+s.TopicClusters.Folders > 0 {
		t.Log("no gaps left - set both allowed numbers to 0")
	}
	if len(cards) > s.TopicClusters.Cards {
		t.Errorf("%d .md files aren't cards, %d allowed: %q", len(cards), s.TopicClusters.Cards, cards)
	}
	if len(folders) > s.TopicClusters.Folders {
		t.Errorf("%d folders have no head card, %d allowed: %q", len(folders), s.TopicClusters.Folders, folders)
	}
	if len(cards) < s.TopicClusters.Cards || len(folders) < s.TopicClusters.Folders {
		t.Errorf("gaps came down to %d cards, %d folders - lower playable_cards_allowed / playable_folders_allowed to match", len(cards), len(folders))
	}
}

// the words left moved; none are in the settings files now): "(.)" fills the settings' top level -
// its lines come back as they were.
func TestTopLevelFromClusters(t *testing.T) {
	merged, _ := gopodSettingsFull()
	var top map[string]any
	if err := json.Unmarshal(merged, &top); err != nil {
		t.Fatal(err)
	}
	if _, bad := top[""]; bad {
		t.Error("an empty top-level key")
	}
	for _, k := range []string{"off_topic_note", "closing_riff_text", "final_output_check", "live_weather_note"} {
		if v, _ := top[k].(string); v == "" {
			t.Errorf("%s not read from brobot-answers.md", k)
		}
	}
	if moves, _ := top["experience_moves"].([]any); len(moves) == 0 {
		t.Error("experience_moves not read from game-runs.md")
	}
}

// the shared Brobots prompt is built from clusters/brobots.md, its blocks a blank line apart - the
// old wire-pod_brobots_prompt.txt, byte for byte.
func TestBrobotsPromptFromCluster(t *testing.T) {
	got, err := gopodBrobotsPromptBytes()
	if err != nil {
		t.Fatal(err)
	}
	s := string(got)
	if !strings.HasPrefix(s, "BRO! BOTS:\n\nWHO WE ARE:\n") || !strings.Contains(s, "\n\nOVERALL:\n\nNow be the best GOPOD Bro! Bot rep ever.") || !strings.HasSuffix(s, "Lol\n") {
		t.Errorf("the shared Brobots prompt isn't built as it was: %q ... %q", s[:40], s[len(s)-60:])
	}
}

// numpad-mapper.md holds a usb and a pc layout; numpad_ptt.layout picks one, usb unless named; the
// map read is that layout's.
func TestNumpadLayouts(t *testing.T) {
	m := gopodBrobotsSettings.NumpadMaps
	if len(m["usb"]) <= 2 || len(m["pc"]) <= 2 {
		t.Fatalf("numpad_maps: usb %d bytes, pc %d bytes", len(m["usb"]), len(m["pc"]))
	}
	if gopodNumpadLayout() != "usb" {
		t.Errorf("layout in use: %q, want usb", gopodNumpadLayout())
	}
	nm, _, err := gopodNumpadMap()
	if err != nil || !strings.EqualFold(nm.NumlockOn["KP1"].Persona, "Doc") || nm.NumlockOff["KP7"].Suit != "reporter" {
		t.Errorf("the usb layout's keys: %+v %v", nm.NumlockOn["KP1"], err)
	}
	if out := gopodSystemNumpadLayout("system-numpad-layout nope"); !strings.Contains(out, "pc") || !strings.Contains(out, "usb") {
		t.Errorf("an unknown layout names the layouts: %q", out)
	}
}

// LOCKED: the topic-cluster format inside every card (gopodCardFormatProblems) - a summary, and say
// N / ask N lines that point at its numbered points. The problems only come down: more than
// topic_clusters.format_problems_allowed fails the deploy; fewer, lower the number.
func TestCardFormatOnlyComesDown(t *testing.T) {
	merged, err := gopodSettingsMerged()
	if err != nil {
		t.Fatal(err)
	}
	var s struct {
		TopicClusters struct {
			Allowed int `json:"format_problems_allowed"`
		} `json:"topic_clusters"`
	}
	if err := json.Unmarshal(merged, &s); err != nil {
		t.Fatal(err)
	}
	probs := gopodCardFormatProblems(gopodRepoRoot())
	if len(probs) > s.TopicClusters.Allowed {
		t.Errorf("%d card format problems, %d allowed:\n%s", len(probs), s.TopicClusters.Allowed, strings.Join(probs, "\n"))
	} else if len(probs) < s.TopicClusters.Allowed {
		t.Logf("%d card format problems - lower topic_clusters.format_problems_allowed to %d", len(probs), len(probs))
	}
}
