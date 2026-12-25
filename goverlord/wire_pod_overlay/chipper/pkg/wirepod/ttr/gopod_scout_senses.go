// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_scout_senses.go
package wirepod_ttr

import (
	"context"
	"encoding/json"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/kercre123/wire-pod/chipper/pkg/logger"
)

// The Scouts' senses (settings: scouts.sense_tool): on the guards' quiet check, each found Scout
// is read once - the distance clear ahead and what its own AI sees - and every persona's brain
// says it (brain_chain.senses_line), while the reading is fresh (scouts.sense_fresh_seconds).

type gopodScoutSense struct {
	CM   *int   `json:"cm"`
	Sees string `json:"sees"`
	At   time.Time
}

var gopodScoutSenses = struct {
	sync.Mutex
	got map[string]gopodScoutSense // guard -> his Scout's last reading
}{got: map[string]gopodScoutSense{}}

var gopodScoutSensing atomic.Bool

// gopodScoutSenseCheck: read each found Scout's senses, one at a time; a slow Scout never holds up
// the watch (run in the background, one round at a time).
func gopodScoutSenseCheck() {
	sc := gopodBrobotsSettings.Scouts
	if strings.TrimSpace(sc.SenseTool) == "" || !gopodScoutSensing.CompareAndSwap(false, true) {
		return
	}
	gopodScouts.Lock()
	up := map[string]string{}
	for g, a := range gopodScouts.up {
		up[g] = a
	}
	gopodScouts.Unlock()
	go func() {
		defer gopodScoutSensing.Store(false)
		for guard, addr := range up {
			if s, ok := gopodScoutSenseRead(addr); ok {
				gopodScoutSenses.Lock()
				gopodScoutSenses.got[guard] = s
				gopodScoutSenses.Unlock()
			}
		}
	}()
}

func gopodScoutSenseRead(addr string) (gopodScoutSense, bool) {
	sc := gopodBrobotsSettings.Scouts
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	tool := filepath.Join(gopodChipperRoot(), sc.SenseTool)
	out, err := gopodAsOperator(exec.CommandContext(ctx, "python3", tool, addr,
		strconv.FormatFloat(sc.SenseWatchSeconds, 'f', -1, 64))).Output()
	var s gopodScoutSense
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	if err != nil || json.Unmarshal([]byte(lines[len(lines)-1]), &s) != nil {
		logger.Println("GOPOD_SCOUT senses not read from " + addr)
		return s, false
	}
	s.At = time.Now()
	return s, true
}

// gopodSensesLine: the Scouts' fresh readings, for the brain - "" with none.
func gopodSensesLine() string {
	bc := gopodBrobotsSettings.BrainChain
	fresh := gopodSecondsToDuration(gopodBrobotsSettings.Scouts.SenseFreshSeconds)
	gopodScoutSenses.Lock()
	defer gopodScoutSenses.Unlock()
	var parts []string
	for guard, s := range gopodScoutSenses.got {
		if time.Since(s.At) > fresh {
			continue
		}
		var has []string
		if s.CM != nil {
			has = append(has, strings.ReplaceAll(bc.SensesAhead, "{cm}", strconv.Itoa(*s.CM)))
		}
		if s.Sees != "" {
			has = append(has, strings.ReplaceAll(bc.SensesSees, "{thing}", s.Sees))
		}
		if len(has) > 0 {
			parts = append(parts, gopodCallName(guard)+"'s Scout "+strings.Join(has, " and "))
		}
	}
	if len(parts) == 0 || bc.SensesLine == "" {
		return ""
	}
	sort.Strings(parts)
	return strings.ReplaceAll(bc.SensesLine, "{senses}", strings.Join(parts, "; "))
}
