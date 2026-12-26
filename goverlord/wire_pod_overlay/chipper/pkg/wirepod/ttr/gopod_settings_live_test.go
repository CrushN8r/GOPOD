// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_settings_live_test.go
package wirepod_ttr

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// gopodRepoCopyForTest: GOPOD running on a throwaway copy of the repo's cards and settings, so a test
// can pull any folder out of it; everything is put back after.
func gopodRepoCopyForTest(t *testing.T) (root string) {
	t.Helper()
	from := gopodRepoRoot()
	files, err := gopodRepoListed(from, "--cached", "--others", "--exclude-standard")
	if err != nil {
		t.Skip(err)
	}
	root = t.TempDir()
	for _, f := range files {
		if ext := filepath.Ext(f); ext != ".md" && ext != ".json" && ext != ".txt" {
			continue
		}
		data, err := os.ReadFile(filepath.Join(from, f))
		if err != nil {
			continue // removed, not committed yet
		}
		to := filepath.Join(root, f)
		os.MkdirAll(filepath.Dir(to), 0o755)
		if err := os.WriteFile(to, data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, args := range [][]string{{"init", "-q"}, {"add", "-A"}} {
		if out, err := exec.Command("git", append([]string{"-C", root}, args...)...).CombinedOutput(); err != nil {
			t.Skip(string(out))
		}
	}
	rel, _ := filepath.Rel(from, gopodChipperRoot())
	settings, dir := gopodBrobotsSettings, gopodSettingsDir
	t.Cleanup(func() {
		gopodSettingsDir = dir
		gopodCardsForget()
		gopodSettingsSwap(settings)
		gopodTopicRootDocsSetting.Store(gopodTopicDocsFound())
		gopodGameReset("test")
		gopodSettingsSwap(settings)
	})
	t.Setenv(gopodChipperRootEnvVar, filepath.Join(root, rel))
	gopodSettingsDir = filepath.Join(root, rel, "webroot", "gopod_settings")
	if err := gopodChaptersReload(); err != nil {
		t.Fatal(err)
	}
	gopodGameReset("test")
	return root
}

// gopodGameTotals: the game as it stands - its chapters and what there is to win.
func gopodGameTotals() string {
	names, counts := gopodPackPointCounts()
	return fmt.Sprint(len(gopodBrobotsSettings.Chapters.Chapters), names, counts)
}

// gopodPlayAWhile: a bit of every part of a chat; what was said.
func gopodPlayAWhile() string {
	out := ""
	for _, q := range []string{"Brobot 1, who are you?", "Brobot 2, what's GOPOD?", "tell me about the rig", "who is CHALK?", "tell me about Paradise", "what else can we talk about?", "what's the weather like?", "tell me more"} {
		out += gopodQuestionFacts(q) + "\n" + gopodReminderLine(q) + "\n"
	}
	score, _ := gopodCoverageScoreText()
	gopodGameWinText()
	gopodGameAllRevealed()
	return out + score
}

// LOCKED: any topic-cluster folder comes out of the repo and goes back in while GOPOD runs - the chat,
// the score and the reminders carry on without it, and it's back as it was. A folder GOPOD can't run
// without: the last good one stays.
func TestAnyFolderOutAndBackIn(t *testing.T) {
	gopodTestChangesRepoFiles(t)
	root := gopodRepoCopyForTest(t)
	topics := gopodTopicRoot()
	var folders []string
	filepath.WalkDir(topics, func(p string, d fs.DirEntry, err error) error {
		if err == nil && d.IsDir() {
			folders = append(folders, p)
		}
		return nil
	})
	if len(folders) < 40 {
		t.Fatalf("only %d folders", len(folders))
	}
	whole := gopodGameTotals()
	away := filepath.Join(root, "..", filepath.Base(root)+"_away")
	defer os.RemoveAll(away)
	game := gopodChaptersDir()
	for _, f := range folders {
		rel, _ := filepath.Rel(topics, f)
		var gone []string
		if filepath.Dir(f) == game {
			for _, e := range gopodTopicRegistry() {
				if filepath.Dir(e.File) == f {
					gone = append(gone, e.Name)
				}
			}
		}
		if err := os.Rename(f, away); err != nil {
			t.Fatal(err)
		}
		before := gopodBrobotsSettings
		err := gopodChaptersReload()
		if err != nil && gopodBrobotsSettings != before {
			t.Errorf("%s out: not read, yet the settings changed", rel)
		}
		if len(gopodBrobotsSettings.Personas) == 0 {
			t.Fatalf("%s out: nobody left", rel)
		}
		if len(gone) > 0 {
			if err != nil {
				t.Errorf("%s out: a chapter of the game holds GOPOD up: %v", rel, err)
			}
			_, counts := gopodPackPointCounts()
			for _, g := range gone {
				if counts[g] != 0 || gopodBrobotsSettings.Chapters.TopicLabels[g] != "" {
					t.Errorf("%s out: %s is still in the game", rel, g)
				}
			}
		}
		gopodQuestionFacts("what else can we talk about?")
		gopodCoverageScoreText()
		if err := os.Rename(away, f); err != nil {
			t.Fatal(err)
		}
		if filepath.Dir(f) != game {
			continue // read again with the next one out
		}
		if err := gopodChaptersReload(); err != nil {
			t.Fatalf("%s back in: %v", rel, err)
		}
		if now := gopodGameTotals(); now != whole {
			t.Fatalf("%s back in: the game isn't as it was", rel)
		}
	}
	if err := gopodChaptersReload(); err != nil || gopodGameTotals() != whole {
		t.Fatalf("every folder back in: the game isn't as it was (%v)", err)
	}
	gopodPlayAWhile()
}

// LOCKED: a folder dropped in plays at once, whatever state its cards are in - no chapter.md, no words,
// Windows line ends, a name already taken, a folder inside it, an empty card, a file that isn't text.
func TestFolderDroppedInPlays(t *testing.T) {
	gopodTestChangesRepoFiles(t)
	gopodRepoCopyForTest(t)
	whole := gopodGameTotals()
	dir := filepath.Join(gopodChaptersDir(), "98_birthday_twins")
	put := func(name, text string) {
		p := filepath.Join(dir, name)
		os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	put("../99_client_example_party/01_candles.md", "# the candles\n\n- **words:** candles\n- **summary:** the candles\n\n---\n\n1. Blown out together.\n")
	defer os.RemoveAll(filepath.Join(dir, "..", "99_client_example_party"))
	put("01_twin_cake.md", "\ufeff# the twin cake\r\n\r\n- **summary:** two cakes\r\n\r\n---\r\n\r\n1. Two cakes, one for each twin.\r\n2. Nobody shares.\r\n")
	put("02_zebra_piñata.md", "Just words, no form at all: the zebra has candy in it.")
	put("03_mobile_gear.md", "# their go-karts\n\n- **words:** go-karts\n- **summary:** the twins' go-karts\n\n---\n\n1. Two go-karts.\n")
	put("games/01_sack_race.md", "# the sack race\n\n- **words:** sack race\n- **summary:** a sack race\n\n---\n\n1. Both twins, one sack.\n")
	put("04_empty.md", "")
	put("05_picture.md", "\xff\xfe\x00\x01")
	if err := gopodChaptersReload(); err != nil {
		t.Fatal(err)
	}
	if page := gopodAsksPage(); !strings.Contains(page, "twins' go-karts") || strings.Contains(page, "the candles") {
		t.Error("a client's private folder is on the public asks page, or the new one isn't")
	}
	last := gopodBrobotsSettings.Chapters.Chapters[len(gopodBrobotsSettings.Chapters.Chapters)-2]
	if last.Title != "birthday twins" {
		t.Errorf("its chapter is named %q", last.Title)
	}
	_, counts := gopodPackPointCounts()
	for name, want := range map[string]int{"twin_cake": 2, "mobile_gear_birthday_twins": 1, "sack_race": 1, "candles": 1, "mobile_gear": 2, "empty": 0} {
		if counts[name] != want {
			t.Errorf("%s: %d value points, want %d", name, counts[name], want)
		}
	}
	gopodGameReset("test")
	for ask, want := range map[string]string{"tell me all about the twin cake": "twin cake", "what about the go-karts?": "go-kart", "who won the sack race?": "sack"} {
		if facts := gopodQuestionFacts(ask); !strings.Contains(facts, want) {
			t.Errorf("%q: %q", ask, facts)
		}
	}
	if !gopodTopicTouched("twin_cake") || !gopodTopicTouched("sack_race") {
		t.Error("the new folder's topics don't score")
	}
	// edited
	put("03_mobile_gear.md", "# their scooters\n\n- **words:** scooters\n- **summary:** the twins' scooters\n\n---\n\n1. Two scooters.\n2. Both red.\n")
	if err := gopodChaptersReload(); err != nil {
		t.Fatal(err)
	}
	if _, counts := gopodPackPointCounts(); counts["mobile_gear_birthday_twins"] != 2 || gopodBrobotsSettings.Chapters.TopicLabels["mobile_gear_birthday_twins"] != "their scooters" {
		t.Error("the edit isn't in the game")
	}
	gopodPlayAWhile()
	os.RemoveAll(dir)
	os.RemoveAll(filepath.Join(dir, "..", "99_client_example_party"))
	if err := gopodChaptersReload(); err != nil {
		t.Fatal(err)
	}
	if gopodGameTotals() != whole {
		t.Error("the folder is gone, the game isn't as it was")
	}
	gopodPlayAWhile()
}

// LOCKED: a folder is taken in once it has stopped changing - never half copied.
func TestFolderTakenInWhole(t *testing.T) {
	gopodFolderSeen.Lock()
	files, last, ever := gopodFolderSeen.files, gopodFolderSeen.last, gopodFolderSeen.ever
	gopodFolderSeen.files, gopodFolderSeen.last, gopodFolderSeen.ever = nil, nil, map[string]bool{}
	gopodFolderSeen.Unlock()
	defer func() {
		gopodFolderSeen.Lock()
		gopodFolderSeen.files, gopodFolderSeen.last, gopodFolderSeen.ever = files, last, ever
		gopodFolderSeen.Unlock()
	}()
	for i, step := range []struct {
		look        map[string]string
		added, read int
	}{
		{map[string]string{"a": "1"}, 0, 0},                     // the baseline
		{map[string]string{"a": "1", "b": "1"}, 0, 0},           // a copy starts
		{map[string]string{"a": "1", "b": "2", "c": "1"}, 0, 0}, // still going
		{map[string]string{"a": "1", "b": "2", "c": "1"}, 2, 2}, // settled: both at once
		{map[string]string{"a": "1", "b": "2", "c": "1"}, 0, 0},
		{map[string]string{"a": "1"}, 0, 0}, // taken out
		{map[string]string{"a": "1"}, 0, 2},
	} {
		if added, changed := gopodFolderCheck(step.look); len(added) != step.added || len(changed) != step.read {
			t.Errorf("look %d: new %v, read %v", i+1, added, changed)
		}
	}
}

// LOCKED: cards that don't read change nothing, and GOPOD can start on the last good ones.
func TestLastGoodStays(t *testing.T) {
	gopodTestChangesRepoFiles(t)
	gopodRepoCopyForTest(t)
	before := gopodBrobotsSettings
	broken := filepath.Join(gopodSettingsDir, "99_broken.json")
	os.WriteFile(broken, []byte("{ half a file"), 0o644)
	if err := gopodChaptersReload(); err == nil || gopodBrobotsSettings != before {
		t.Errorf("a broken file was taken in: %v", err)
	} else if line := gopodFolderKeptLine(err); !strings.Contains(line, "99_broken.json") {
		t.Errorf("the guard doesn't name the file: %q", line)
	}
	os.Remove(broken)
	if err := gopodChaptersReload(); err != nil {
		t.Errorf("mended, and still not read: %v", err)
	}
	copyAt := filepath.Join(t.TempDir(), "kept", "settings_last_good.json")
	if err := gopodSettingsKeepGood(gopodBrobotsSettings, copyAt); err != nil {
		t.Fatal(err)
	}
	last, err := gopodSettingsLastGood(copyAt)
	if err != nil {
		t.Fatal(err)
	}
	a, b := reflect.ValueOf(*gopodBrobotsSettings), reflect.ValueOf(*last)
	for i := 0; i < a.NumField(); i++ {
		x, _ := json.Marshal(a.Field(i).Interface())
		y, _ := json.Marshal(b.Field(i).Interface())
		if string(x) != string(y) {
			t.Errorf("the last good copy lost some of %s", a.Type().Field(i).Name)
		}
	}
}

// LOCKED: folders can change in the middle of a chat.
func TestFoldersChangeWhileChatting(t *testing.T) {
	gopodTestChangesRepoFiles(t)
	gopodRepoCopyForTest(t)
	dir := filepath.Join(gopodChaptersDir(), "98_birthday_twins")
	done := make(chan bool)
	go func() {
		defer close(done)
		for i := 0; i < 12; i++ {
			if i%2 == 0 {
				os.MkdirAll(dir, 0o755)
				os.WriteFile(filepath.Join(dir, "01_twin_cake.md"), []byte("# the twin cake\n\n- **words:** cake\n- **summary:** two cakes\n\n---\n\n1. Two cakes.\n"), 0o644)
			} else {
				os.RemoveAll(dir)
			}
			if err := gopodChaptersReload(); err != nil {
				t.Error(err)
			}
		}
	}()
	for {
		select {
		case <-done:
			return
		default:
			gopodPlayAWhile()
		}
	}
}

// LOCKED: every topic card can be won by asking about it - taking part in the chat is taking part in
// the game - and an answer from a persona's card scores too, once a session.
func TestEveryTopicCardScores(t *testing.T) {
	gopodRepoCopyForTest(t)
	if n := len(gopodBrobotsSettings.ValuePoints.BackgroundTopics); n != 0 {
		t.Errorf("%d topics are switched off (value_points.background_topics)", n)
	}
	for _, e := range gopodTopicRegistry() {
		if e.Name == gopodBrobotsSettings.ValuePoints.WhatElseTopic {
			continue // the ask for what's left to win
		}
		gopodGameReset("test")
		content, err := gopodReadTopicFacts(e.File)
		if err != nil {
			t.Error(err)
			continue
		}
		if _, point := gopodCoverageRevealFor(e.Name, content, "tell me about "+e.Triggers[0]); point == "" {
			t.Errorf("%s: no value point to win", e.Name)
		}
	}
	gopodGameReset("test")
	path := gopodPersonaProfileFile("CHALK")
	if line := gopodCardPoint(path, "who is CHALK?"); line == "" {
		t.Error("an answer from CHALK's card doesn't score")
	}
	if line := gopodCardPoint(path, "who is CHALK?"); line != "" {
		t.Error("the same card scored twice")
	}
	if score, _ := gopodCoverageScoreText(); !strings.Contains(score, "Value Points 1 of") {
		t.Errorf("score %q", score)
	}
	gopodGameReset("test")
	if score, _ := gopodCoverageScoreText(); !strings.Contains(score, "Value Points 0 of") {
		t.Errorf("after a reset: %q", score)
	}
}

// ## EOF

// gopodTestChangesRepoFiles: this test changes the repo's own files for a while (card folders, settings)
// - test_changed.sh runs it alone, never beside the other tests, which read them.
func gopodTestChangesRepoFiles(t *testing.T) { t.Helper() }
