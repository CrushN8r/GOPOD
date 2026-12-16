package wirepod_ttr

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The guards' folder check sees a card dropped in, changed and removed; template folders ("_...")
// are skipped; and the guard has words for a new card and a gap.
func TestFolderWatchSeesNewCards(t *testing.T) {
	bw := gopodBrobotsSettings.BatteryWatch
	if bw.FolderNew == "" || bw.FolderGap == "" {
		t.Error("the guard has words for new cards and a format gap (battery_watch.folder_new, folder_gap)")
	}
	before := gopodFolderLook()
	for p := range before {
		if strings.Contains(p, string(filepath.Separator)+"_topic_cluster"+string(filepath.Separator)) {
			t.Errorf("a template folder is never played: %s", p)
		}
	}
	dir := filepath.Join(gopodTopicRoot(), "company", "ops_manual", "4_go_for_it", "zz_folder_watch_test")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Skip(err)
	}
	defer os.RemoveAll(dir)
	card := filepath.Join(dir, "01_card.md")
	os.WriteFile(card, []byte("# test card\n\n---\n\n1. one\n"), 0o644)
	added, changed := gopodFolderDiff(before, gopodFolderLook())
	if len(added) != 1 || added[0] != card || len(changed) != 1 {
		t.Errorf("a card dropped in is new: added %v, changed %v", added, changed)
	}
	if len(gopodFolderLook()) != len(before)+1 {
		t.Error("the look counts the new card")
	}
	gaps := strings.Join(gopodCardFormatProblems(gopodRepoRoot()), "\n")
	if !strings.Contains(gaps, "zz_folder_watch_test/01_card.md: no summary") {
		t.Error("the new card's gap (no summary) is named for the guard")
	}
	withCard := gopodFolderLook()
	gopodFolderSeen.Lock()
	first := gopodFolderFirstSeen(false, added, withCard)
	gopodFolderSeen.Unlock()
	if len(first) != 1 {
		t.Errorf("a card seen for the first time is new: %v", first)
	}
	os.RemoveAll(dir)
	if _, changed := gopodFolderDiff(withCard, gopodFolderLook()); len(changed) != 1 {
		t.Errorf("a card removed is a change: %v", changed)
	}
	// moved out and back in: read again, but not new
	gopodFolderSeen.Lock()
	again := gopodFolderFirstSeen(false, []string{card}, withCard)
	gopodFolderSeen.Unlock()
	if len(again) != 0 {
		t.Errorf("a card moved out and back isn't new: %v", again)
	}
}
