// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_fuel_log.go
package wirepod_ttr

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/kercre123/wire-pod/chipper/pkg/logger"
	"github.com/sashabaranov/go-openai"
)

// gopodFuelFacts: this answer's facts (what the sweep found), held from the system block to the
// question message - read last, right before the question (esn -> text).
var gopodFuelFacts sync.Map

// gopodFuelDir: one file per answer - exactly what the model read, in order.
func gopodFuelDir() string { return filepath.Join(gopodSessionDir(), "fuel") }

// gopodFuelSave writes what the model is about to read for this answer, and keeps the newest
// brain_chain.fuel_keep files (0 = off).
func gopodFuelSave(esn, question string, msgs []openai.ChatCompletionMessage) {
	keep := gopodBrobotsSettings.BrainChain.FuelKeep
	if keep <= 0 || testing.Testing() && os.Getenv("GOPOD_SESSION_DIR") == "" { // tests never write the real folder
		return
	}
	gopodFuelSaveWho(gopodAnswerer(gopodBrobotName(esn)), question, msgs)
}

// gopodFuelSaveWho: the same file, for any persona answering (who: his call name).
func gopodFuelSaveWho(who, question string, msgs []openai.ChatCompletionMessage) {
	keep := gopodBrobotsSettings.BrainChain.FuelKeep
	if keep <= 0 || testing.Testing() && os.Getenv("GOPOD_SESSION_DIR") == "" {
		return
	}
	total := 0
	for _, m := range msgs {
		total += len(m.Content)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "FUEL %s - %s\nasked: %s\n%d messages, %d chars\n", who, time.Now().Format("2006-01-02 15:04:05"), question, len(msgs), total)
	for i, m := range msgs {
		fmt.Fprintf(&b, "\n===== %d %s (%d chars)\n%s\n", i+1, m.Role, len(m.Content), m.Content)
	}
	dir := gopodFuelDir()
	if err := gopodMkdirAll(dir, 0o755); err != nil {
		return
	}
	path := filepath.Join(dir, time.Now().Format("20060102_150405.000")+"_"+strings.ReplaceAll(who, " ", "_")+".txt")
	if err := os.WriteFile(path, []byte(b.String()), 0o644); err != nil {
		logger.Println("GOPOD_FUEL not saved: " + err.Error())
		return
	}
	logger.Println(fmt.Sprintf("GOPOD_FUEL %s: %d messages, %d chars -> %s", who, len(msgs), total, path))
	files, _ := filepath.Glob(filepath.Join(dir, "*.txt"))
	sort.Strings(files)
	for len(files) > keep {
		os.Remove(files[0])
		files = files[1:]
	}
}
