// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_blocks.go
package wirepod_ttr

import (
	"encoding/json"
	"errors"
	"net/http"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/kercre123/wire-pod/chipper/pkg/logger"
)

// The GOPOD blocks page (webroot/gopod_blocks): a song put together from blocks. Run writes it as an
// ordinary song folder and the song engine plays it, as system-play does; the page's Stop is Esc's own
// (/api-sdk/gopod_escape).

// gopodBlocksSongID: the one song id the page's songs play under (SONG_REGISTRY, golden_song_runner_001.py).
const gopodBlocksSongID = "blocks_song"

// gopodBlocksMax: the most a song from the page may weigh, in bytes.
const gopodBlocksMax = 1 << 20

// gopodBlocksDir: the song's folder (swapped in tests).
var gopodBlocksDir = func() string {
	return filepath.Join(gopodChipperRoot(), "sessions", gopodBlocksSongID)
}

// gopodBlocksStart starts the engine on the song's folder (swapped in tests: no robots there).
var gopodBlocksStart = func(dir string) error {
	return gopodPlayStart([]string{"GOPOD_GOLDEN_SONG_DIR=" + dir, "GOPOD_GOLDEN_ROBOT_FILTER=both", "GOPOD_PLAY_LIVE=1", "GOPOD_GOLDEN_SUPPRESS_PROMOTE=1"}, "play")
}

// gopodBlocksWrite: the page's song -> its folder (knobs.json, story.md), under the page's song id.
func gopodBlocksWrite(knobs map[string]any, story string) (string, error) {
	steps, _ := knobs["steps"].([]any)
	if len(steps) == 0 || strings.TrimSpace(story) == "" {
		return "", errors.New("the song has no steps")
	}
	for _, s := range steps {
		if step, ok := s.(map[string]any); !ok || step["step_id"] == nil || step["note"] == nil {
			return "", errors.New("a step has no name or no note")
		}
	}
	if kind, _ := knobs["song_type"].(string); kind != "" && kind != "bingo_capture" {
		return "", errors.New("this song has its own start")
	}
	knobs["song_id"] = gopodBlocksSongID
	data, err := json.MarshalIndent(knobs, "", "  ")
	if err != nil {
		return "", err
	}
	dir := gopodBlocksDir()
	if err := gopodMkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	if err := gopodWriteFile(filepath.Join(dir, "knobs.json"), append(data, '\n'), 0o644); err != nil {
		return "", err
	}
	return dir, gopodWriteFile(filepath.Join(dir, "story.md"), []byte(story), 0o644)
}

// gopodBlocksRun: "" once the song is started, else why it isn't.
func gopodBlocksRun(knobs map[string]any, story string) string {
	if gopodWarmGateClosed.Load() {
		return "GOPOD isn't LLM Ready yet. Open the chat page first."
	}
	if gopodRunActive() {
		return gopodBrobotsSettings.Session.BusyText
	}
	dir, err := gopodBlocksWrite(knobs, story)
	if err == nil {
		err = gopodBlocksStart(dir)
	}
	if err != nil {
		logger.Println("GOPOD_BLOCKS not started: " + err.Error())
		return "Not started: " + err.Error()
	}
	logger.Println("GOPOD_BLOCKS started " + dir)
	return ""
}

// gopodBlocksRepo: the repo as the page's blocks (blocks_repo_001.py), read fresh: the song shelf and the
// folders, or with args one folder's cards.
func gopodBlocksRepo(args ...string) ([]byte, error) {
	tool := filepath.Join(gopodChipperRoot(), "gopod_probes", "tools", "blocks_repo_001.py")
	return gopodAsOperator(exec.Command("python3", append([]string{tool}, args...)...)).Output()
}

// gopodBlocksPersonas: the persona cards as the page's blocks (blocks_personas_001.py), read fresh.
func gopodBlocksPersonas() ([]byte, error) {
	return gopodAsOperator(exec.Command("python3", filepath.Join(gopodChipperRoot(), "gopod_probes", "tools", "blocks_personas_001.py"))).Output()
}

// gopodBlocksGameMarks: each card the page opens says where the game's own asks for it land by its
// words alone (the game without its word-for-word match) - all on this card (brain_chain.game_here),
// or the first one that lands elsewhere (game_elsewhere): the blocks page shows the game's weak
// spots, and a card's words are fixed right there.
func gopodBlocksGameMarks(folder []byte) []byte {
	var f map[string]any
	if json.Unmarshal(folder, &f) != nil {
		return folder
	}
	chapters, always, _ := gopodReadChaptersFolder()
	pathOf := map[string]string{} // a topic's card; a section of a page ("02_SONGS.md#...") is that page
	for _, t := range always {
		pathOf[t.Name] = filepath.Clean(strings.SplitN(t.Path, "#", 2)[0])
	}
	for _, c := range chapters {
		for _, t := range c.Topics {
			pathOf[t.Name] = filepath.Clean(strings.SplitN(t.Path, "#", 2)[0])
		}
	}
	asks := map[string][]gopodGameQuestion{}
	for _, q := range gopodBrobotsSettings.GameQuestions {
		asks[pathOf[q.Topic]] = append(asks[pathOf[q.Topic]], q)
	}
	bc := gopodBrobotsSettings.BrainChain
	cards, _ := f["cards"].([]any)
	for _, c := range cards {
		card, _ := c.(map[string]any)
		path, _ := card["path"].(string)
		mine := asks[filepath.Join(gopodRepoRoot(), path)]
		if len(mine) == 0 {
			continue
		}
		mark := strings.ReplaceAll(bc.GameHere, "{n}", strconv.Itoa(len(mine)))
		for _, q := range mine {
			landed := "-"
			if got := gopodLoadPacketsByWords(strings.ToLower(q.Ask)); len(got) > 0 {
				if got[0].Name == q.Topic {
					continue
				}
				landed = filepath.Base(strings.SplitN(got[0].File, "#", 2)[0])
			}
			mark = strings.NewReplacer("{ask}", gopodAskWithoutAddress(q.Ask), "{card}", landed).Replace(bc.GameElsewhere)
			break
		}
		card["game"] = mark
	}
	out, err := json.Marshal(f)
	if err != nil {
		return folder
	}
	return out
}

func init() {
	http.HandleFunc("/gopod_blocks/repo.js", func(w http.ResponseWriter, r *http.Request) {
		js, err := gopodBlocksRepo()
		if err != nil {
			http.Error(w, "no repo: "+err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Write(js)
	})
	http.HandleFunc("/gopod_blocks/repo_folder", func(w http.ResponseWriter, r *http.Request) {
		folder, err := gopodBlocksRepo("folder", r.FormValue("path"))
		if err != nil {
			http.Error(w, "no such folder", http.StatusNotFound)
			return
		}
		folder = gopodBlocksGameMarks(folder)
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		w.Write(folder)
	})
	http.HandleFunc("/gopod_blocks/personas.js", func(w http.ResponseWriter, r *http.Request) {
		js, err := gopodBlocksPersonas()
		if err != nil {
			http.Error(w, "no personas: "+err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Write(js)
	})
	http.HandleFunc("/api-sdk/gopod_blocks_run", func(w http.ResponseWriter, r *http.Request) {
		if !gopodBlocksPost(r) {
			http.Error(w, "admin POST only", http.StatusForbidden)
			return
		}
		var song struct {
			Knobs map[string]any `json:"knobs"`
			Story string         `json:"story"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, gopodBlocksMax)).Decode(&song); err != nil {
			http.Error(w, "not a song", http.StatusBadRequest)
			return
		}
		why := gopodBlocksRun(song.Knobs, song.Story)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"ok": why == "", "why": why})
	})
}

// ## EOF
