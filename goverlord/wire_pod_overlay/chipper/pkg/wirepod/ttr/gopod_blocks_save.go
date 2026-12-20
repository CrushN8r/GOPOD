// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_blocks_save.go
package wirepod_ttr

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"

	"github.com/kercre123/wire-pod/chipper/pkg/logger"
)

// Save on the GOPOD blocks page: a song, a card or a settings group goes back into GOPOD, only what
// changed on the page changed. Each save is checked; one that doesn't pass is put back. The page's
// Undo is system-undo.

var gopodBlocksSaving sync.Mutex // one save at a time

// gopodBlocksSaved: what the page sends. A song and a card go to blocks_save_001.py as they are.
type gopodBlocksSaved struct {
	Kind    string `json:"kind"` // song, card, setting
	ID      string `json:"id"`   // the song's
	Path    string `json:"path"` // the card's
	Name    string `json:"name"` // the settings group's
	Changes []struct {
		Path []string `json:"path"` // under the group
		Was  any      `json:"was"`
		Now  any      `json:"now"`
	} `json:"changes"`
}

// gopodBlocksCompose: the files a song or a card from the page is, and what each says now (swapped in tests).
var gopodBlocksCompose = func(sent []byte) (map[string]string, error) {
	cmd := exec.Command("python3", filepath.Join(gopodChipperRoot(), "gopod_probes", "tools", "blocks_save_001.py"))
	cmd.Stdin = bytes.NewReader(sent)
	out, err := gopodAsOperator(cmd).Output()
	if err != nil {
		return nil, errors.New("it can't be read")
	}
	var made struct {
		Files map[string]string `json:"files"`
		Why   string            `json:"why"`
	}
	if err := json.Unmarshal(out, &made); err != nil {
		return nil, err
	}
	if made.Why != "" {
		return nil, errors.New(made.Why)
	}
	return made.Files, nil
}

// gopodBlocksWriteFiles writes the files, all or none.
func gopodBlocksWriteFiles(files map[string]string) (putBack func(), err error) {
	before := map[string][]byte{}
	putBack = func() {
		for path, data := range before {
			if err := gopodWriteRaw(path, data); err != nil {
				logger.Println("GOPOD_BLOCKS not put back: " + path + ": " + err.Error())
			}
		}
		gopodUndoForget()
	}
	for path, text := range files {
		data, err := os.ReadFile(path)
		if err == nil {
			err = gopodWriteFileSafe(path, []byte(text))
		}
		if err != nil {
			putBack()
			return putBack, err
		}
		before[path] = data
	}
	return putBack, nil
}

// gopodBlocksSaveSetting: a settings group's changed values, each the same kind of value as before.
func gopodBlocksSaveSetting(s gopodBlocksSaved) (int, error) {
	file := gopodSettingsFileFor([]string{s.Name})
	before, err := os.ReadFile(file)
	if err != nil {
		return 0, err
	}
	fail := func(err error) (int, error) {
		gopodWriteRaw(file, before)
		gopodUndoForget()
		return 0, err
	}
	for _, c := range s.Changes {
		path := append([]string{s.Name}, c.Path...)
		dotted := strings.Join(path, ".")
		if f := gopodClusterHolds(dotted); f != "" {
			return fail(errors.New(dotted + " is in its card, " + f))
		}
		old, ok := gopodSettingsGet(path)
		var was any
		if !ok || json.Unmarshal([]byte(old), &was) != nil || !reflect.DeepEqual(was, c.Was) {
			return fail(errors.New("the setting has changed since you opened it. Open it again"))
		}
		if reflect.TypeOf(c.Now) != reflect.TypeOf(was) {
			return fail(errors.New(dotted + " isn't that kind of value"))
		}
		var raw bytes.Buffer
		enc := json.NewEncoder(&raw)
		enc.SetEscapeHTML(false)
		if err := enc.Encode(c.Now); err != nil {
			return fail(err)
		}
		if _, err := gopodSettingsWrite(path, func(file string) (string, error) {
			return gopodJSONFileSet(file, path, strings.TrimSpace(raw.String()))
		}); err != nil {
			return fail(err)
		}
	}
	return len(s.Changes), nil
}

// gopodBlocksSave: what to tell the page, and whether anything was saved.
func gopodBlocksSave(body []byte) (string, bool) {
	var s gopodBlocksSaved
	if err := json.Unmarshal(body, &s); err != nil {
		return "Not saved: it can't be read.", false
	}
	gopodBlocksSaving.Lock()
	defer gopodBlocksSaving.Unlock()
	name := map[string]string{"song": s.ID, "card": filepath.Base(s.Path), "setting": s.Name}[s.Kind]
	gopodUndoBegin("the blocks page: " + name)
	defer gopodUndoEnd()
	n, err, then := 0, error(nil), "Saved. It takes hold after system-restart."
	switch s.Kind {
	case "setting":
		n, err = gopodBlocksSaveSetting(s)
	case "song", "card":
		var files map[string]string
		if files, err = gopodBlocksCompose(body); err != nil || len(files) == 0 {
			break
		}
		n = len(files)
		var had []string
		if s.Kind == "card" {
			had, _ = gopodSourceCheck()
		}
		var putBack func()
		if putBack, err = gopodBlocksWriteFiles(files); err != nil {
			break
		}
		if s.Kind == "song" {
			then = "Saved. The song plays this way from its next run."
			for path := range files {
				if filepath.Base(path) == "knobs.json" {
					gopodKnobsMDSync(filepath.Dir(path))
				}
			}
			break
		}
		err = gopodSettingsStillLoad()
		if now, _ := gopodSourceCheck(); err == nil {
			for _, p := range now {
				if !slices.Contains(had, p) {
					err = errors.New(p)
					break
				}
			}
		}
		if err != nil {
			putBack()
			break
		}
		gopodChaptersReload()
	default:
		err = errors.New("it can't be read")
	}
	if err != nil {
		logger.Println("GOPOD_BLOCKS not saved: " + name + ": " + err.Error())
		return "Not saved: " + err.Error() + ".", false
	}
	if n == 0 {
		return "Nothing has changed.", false
	}
	logger.Println("GOPOD_BLOCKS saved " + name)
	return then, true
}

// gopodBlocksPost: an admin's JSON, from this page only (another site's page can't send JSON here unasked).
func gopodBlocksPost(r *http.Request) bool {
	return r.Method == http.MethodPost && GopodIsAdminRequest(r) && strings.HasPrefix(r.Header.Get("Content-Type"), "application/json")
}

func init() {
	answer := func(w http.ResponseWriter, v map[string]any) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(v)
	}
	// one song, card or settings group as it is now
	http.HandleFunc("/gopod_blocks/one", func(w http.ResponseWriter, r *http.Request) {
		kind := r.FormValue("kind")
		if !slices.Contains([]string{"song", "card", "setting"}, kind) {
			http.Error(w, "no such thing", http.StatusNotFound)
			return
		}
		one, err := gopodBlocksRepo(kind, r.FormValue("name"))
		if err != nil {
			http.Error(w, "no such "+kind, http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		w.Write(one)
	})
	http.HandleFunc("/api-sdk/gopod_blocks_save", func(w http.ResponseWriter, r *http.Request) {
		if !gopodBlocksPost(r) {
			http.Error(w, "admin POST only", http.StatusForbidden)
			return
		}
		var body bytes.Buffer
		if _, err := body.ReadFrom(http.MaxBytesReader(w, r.Body, gopodBlocksMax)); err != nil {
			http.Error(w, "too big", http.StatusBadRequest)
			return
		}
		said, ok := gopodBlocksSave(body.Bytes())
		answer(w, map[string]any{"ok": ok, "said": said})
	})
	http.HandleFunc("/api-sdk/gopod_blocks_undo", func(w http.ResponseWriter, r *http.Request) {
		if !gopodBlocksPost(r) {
			http.Error(w, "admin POST only", http.StatusForbidden)
			return
		}
		gopodBlocksSaving.Lock()
		defer gopodBlocksSaving.Unlock()
		said := gopodSystemUndo()
		gopodChaptersReload()
		answer(w, map[string]any{"said": said})
	})
}

// ## EOF
