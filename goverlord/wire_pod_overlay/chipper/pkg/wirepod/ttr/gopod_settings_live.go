// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_settings_live.go
package wirepod_ttr

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"unsafe"

	"github.com/kercre123/wire-pod/chipper/pkg/logger"
)

// Any topic-cluster folder can be added, edited or removed while GOPOD runs. The cards and settings
// are read whole, checked, then swapped in as one; a read that fails changes nothing, and GOPOD plays
// on with the last good one - at its start too.

// gopodBrobotsSettings: the settings GOPOD runs on. Never changed in place by a card: a fresh read
// takes its place whole (gopodSettingsSwap), so an answer being made keeps the one it started with.
var gopodBrobotsSettings = gopodSettingsAtStart()

// gopodSettingsStartProblem: why GOPOD started on its last good settings, "" when it didn't.
var gopodSettingsStartProblem string

// gopodSettingsLastGoodFile: the last settings that read well, beside the deploy's backups (never in
// the repo).
func gopodSettingsLastGoodFile() string {
	return filepath.Join(filepath.Dir(gopodChipperRoot()), "chipper_backups", "settings_last_good.json")
}

func gopodIsTestRun() bool { return strings.HasSuffix(os.Args[0], ".test") }

// gopodSettingsTry: a fresh read of the settings and every card; an error, never a panic.
func gopodSettingsTry() (s gopodBrobotsSettingsFile, err error) {
	heads, docs, same := gopodHeadCards, gopodTopicRootDocsSetting.Load(), gopodSameWords
	defer func() {
		if r := recover(); r != nil {
			gopodHeadCards, gopodSameWords = heads, same
			if docs != nil {
				gopodTopicRootDocsSetting.Store(docs)
			}
			err = fmt.Errorf("%v", r)
		}
	}()
	return loadGOPODBrobotsSettings(), nil
}

// gopodSettingsAtStart: the cards as they are; when they don't read, the last good ones.
func gopodSettingsAtStart() *gopodBrobotsSettingsFile {
	s, err := gopodSettingsTry()
	if err == nil {
		return &s
	}
	if !gopodIsTestRun() {
		if last, lerr := gopodSettingsLastGood(gopodSettingsLastGoodFile()); lerr == nil {
			gopodSettingsStartProblem = err.Error()
			gopodHeadCards = last.TopicClusters.HeadCards
			gopodSameWords = last.BrainChain.SameWords
			logger.Println("GOPOD_SETTINGS the cards don't read - started on the last good ones: " + err.Error())
			return last
		}
	}
	panic(err.Error())
}

func gopodSettingsLastGood(path string) (*gopodBrobotsSettingsFile, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var s gopodBrobotsSettingsFile
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, err
	}
	if len(s.Personas) == 0 || s.AnimationMarker == "" {
		return nil, errors.New("not a whole copy")
	}
	return &s, nil
}

// gopodSettingsKeepGood: s as the last good settings, written beside and moved into place.
func gopodSettingsKeepGood(s *gopodBrobotsSettingsFile, path string) error {
	data, err := json.Marshal(s)
	if err != nil {
		return err
	}
	if err := gopodMkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if err := gopodWriteFile(path+".new", data, 0o600); err != nil {
		return err
	}
	return os.Rename(path+".new", path)
}

// gopodSettingsSwap: s takes the settings' place, whole.
func gopodSettingsSwap(s *gopodBrobotsSettingsFile) {
	atomic.StorePointer((*unsafe.Pointer)(unsafe.Pointer(&gopodBrobotsSettings)), unsafe.Pointer(s))
}

// gopodCardsForget: everything remembered from the cards is read again at its next use.
func gopodCardsForget() {
	gopodHoldsCache.Lock()
	gopodHoldsCache.by = nil
	gopodHoldsCache.Unlock()
	gopodTopicIndex.Lock()
	gopodTopicIndex.byName = nil
	gopodTopicIndex.Unlock()
	gopodLookupCache.Lock()
	gopodLookupCache.cards = nil
	gopodLookupCache.Unlock()
	gopodVocabCache.Lock()
	gopodVocabCache.entries = nil
	gopodVocabCache.Unlock()
	gopodValueGridCache.Lock()
	gopodValueGridCache.grid = nil
	gopodValueGridCache.Unlock()
}

var gopodReloading sync.Mutex

// gopodSettingsForTest: a test run's own settings, laid over every fresh read (TestMain).
var gopodSettingsForTest func(s *gopodBrobotsSettingsFile)

// gopodChaptersReload: every card and setting read again, checked and swapped in. A read that fails
// keeps the last good ones and says why.
func gopodChaptersReload() error {
	gopodReloading.Lock()
	defer gopodReloading.Unlock()
	gopodCardsForget()
	fresh, err := gopodSettingsTry()
	if err != nil {
		logger.Println("GOPOD_CHAPTERS kept the last good ones: " + err.Error())
		return err
	}
	if gopodSettingsForTest != nil {
		gopodSettingsForTest(&fresh)
	}
	gopodSettingsSwap(&fresh)
	gopodScriptedLinePatterns.Store(gopodScriptedLinePatternsNow())
	gopodCardsForget() // what was read while the old settings were in place
	if !gopodIsTestRun() {
		gopodSettingsWriteCopies()
	}
	logger.Println(fmt.Sprintf("GOPOD_CHAPTERS reloaded: %d chapters", len(fresh.Chapters.Chapters)))
	return nil
}

// gopodSettingsWriteCopies: the snapshot the song engine reads, and the last good copy.
func gopodSettingsWriteCopies() {
	if full, err := gopodSettingsFull(); err == nil {
		_ = gopodWriteFile(filepath.Join(gopodChipperRoot(), gopodSettingsSnapshotFile), gopodPersonaProfileLabelsJSON(full), 0o644)
	}
	if err := gopodSettingsKeepGood(gopodBrobotsSettings, gopodSettingsLastGoodFile()); err != nil {
		logger.Println("GOPOD_SETTINGS no last good copy kept: " + err.Error())
	}
}

// Written at Wire-Pod's start, once the cards have read well - not in a test run.
func init() {
	if !gopodIsTestRun() && gopodSettingsStartProblem == "" {
		gopodSettingsWriteCopies()
	}
}

// ## EOF
