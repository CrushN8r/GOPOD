// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_fuel_log_test.go
package wirepod_ttr

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/sashabaranov/go-openai"
)

// Each answer's fuel - what the model read, in order - is saved, and only the newest fuel_keep stay.
func TestFuelSaved(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("GOPOD_SESSION_DIR", dir)
	saved := gopodBrobotsSettings.BrainChain.FuelKeep
	defer func() { gopodBrobotsSettings.BrainChain.FuelKeep = saved }()
	gopodBrobotsSettings.BrainChain.FuelKeep = 2
	msgs := []openai.ChatCompletionMessage{{Role: "system", Content: "WHO I AM"}, {Role: "user", Content: "tell me about bingo"}}
	for i := 0; i < 3; i++ {
		gopodFuelSave(gopodBrobot1ESN, "tell me about bingo", msgs)
		time.Sleep(5 * time.Millisecond)
	}
	files, _ := filepath.Glob(filepath.Join(dir, "fuel", "*.txt"))
	if len(files) != 2 {
		t.Fatalf("%d fuel files kept, want 2", len(files))
	}
	b, _ := os.ReadFile(files[1])
	for _, want := range []string{"asked: tell me about bingo", "===== 1 system", "WHO I AM", "===== 2 user"} {
		if !strings.Contains(string(b), want) {
			t.Errorf("fuel file missing %q", want)
		}
	}
}
