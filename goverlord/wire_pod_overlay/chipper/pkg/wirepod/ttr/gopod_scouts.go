package wirepod_ttr

import (
	"context"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/kercre123/wire-pod/chipper/pkg/logger"
)

// The guards' Scouts (settings: scouts): each guard's own robot body, a Moorebot Scout. The
// guards' quiet check finds them; a found guard's voice plays on his Scout (his page bubble keeps
// its timing, its page sound muted) - not found, his voice plays on the page as always.

// gopodScoutPort: the Scout's robot port (its ROS master) - answering means the Scout is there.
const gopodScoutPort = "11311"

var gopodScouts = struct {
	sync.Mutex
	up   map[string]string      // guard -> address, found by the last check
	busy map[string]*sync.Mutex // guard -> one sound at a time on his Scout
}{up: map[string]string{}, busy: map[string]*sync.Mutex{}}

var gopodScoutLineRe = regexp.MustCompile(`^\s*(?:export\s+)?([A-Za-z_][A-Za-z0-9_]*)=["']?([^"'\s#]+)`)

// gopodScoutAddrs: each guard's Scout address, read from local_config (guard -> address).
func gopodScoutAddrs() map[string]string {
	sc := gopodBrobotsSettings.Scouts
	out := map[string]string{}
	if len(sc.Hosts) == 0 || strings.TrimSpace(sc.LocalConfig) == "" {
		return out
	}
	b, err := os.ReadFile(gopodHomePath(sc.LocalConfig))
	if err != nil {
		return out
	}
	vals := map[string]string{}
	for _, line := range strings.Split(string(b), "\n") {
		if m := gopodScoutLineRe.FindStringSubmatch(line); m != nil {
			vals[m[1]] = m[2]
		}
	}
	for robot, key := range sc.Hosts {
		if guard := gopodRobotWearer(robot); guard != "" && vals[key] != "" {
			out[guard] = vals[key]
		}
	}
	return out
}

// gopodScoutCheck: the guards' quiet check of their Scouts - a Scout answering on its robot port
// is found; each change is logged once.
func gopodScoutCheck() {
	addrs := gopodScoutAddrs()
	found := map[string]string{}
	for guard, addr := range addrs {
		if c, err := net.DialTimeout("tcp", net.JoinHostPort(addr, gopodScoutPort), 2*time.Second); err == nil {
			c.Close()
			found[guard] = addr
		}
	}
	gopodScouts.Lock()
	defer gopodScouts.Unlock()
	var guards []string
	for g := range addrs {
		guards = append(guards, g)
	}
	for g := range gopodScouts.up {
		if _, ok := addrs[g]; !ok {
			guards = append(guards, g)
		}
	}
	sort.Strings(guards)
	for _, g := range guards {
		_, was := gopodScouts.up[g]
		_, now := found[g]
		if was != now {
			state := "not found - his voice on the page"
			if now {
				state = "found - his voice on his Scout"
			}
			logger.Println("GOPOD_SCOUT " + g + ": " + state)
		}
	}
	gopodScouts.up = found
}

// gopodScoutFor: the guard (as the settings name him) and his Scout's address, when this voice is
// a guard whose Scout was found - else "".
func gopodScoutFor(host string) (string, string) {
	gopodScouts.Lock()
	defer gopodScouts.Unlock()
	for g, addr := range gopodScouts.up {
		if strings.EqualFold(strings.TrimSpace(host), g) {
			return g, addr
		}
	}
	return "", ""
}

// gopodScoutMuted: the page's copy of a voice his Scout plays - same file and timing, no sound.
func gopodScoutMuted(page string) string {
	return gopodVolRe.ReplaceAllString(page, "") + "#vol=0"
}

// gopodScoutFile: the voice file on disk for its page path.
func gopodScoutFile(page string) string {
	if i := strings.Index(page, "#"); i >= 0 {
		page = page[:i]
	}
	return filepath.Join(gopodReporterAudioDir(), filepath.Base(page))
}

// gopodScoutSay plays a voice file on his Scout so it's heard at "at" (when the page plays it):
// the tool starts its lead-in of silence (the Scout's speaker wakes in it) that much earlier.
func gopodScoutSay(guard, addr, file string, at time.Time) {
	sc := gopodBrobotsSettings.Scouts
	lead := gopodSecondsToDuration(sc.LeadInSeconds)
	if wait := time.Until(at.Add(-lead)); wait > 0 {
		time.Sleep(wait)
	}
	gopodScouts.Lock()
	m := gopodScouts.busy[guard]
	if m == nil {
		m = &sync.Mutex{}
		gopodScouts.busy[guard] = m
	}
	gopodScouts.Unlock()
	m.Lock()
	defer m.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	tool := filepath.Join(gopodChipperRoot(), sc.Tool)
	out, err := gopodAsOperator(exec.CommandContext(ctx, "python3", tool, addr, file, "1",
		strconv.FormatFloat(sc.LeadInSeconds, 'f', -1, 64))).CombinedOutput()
	if err != nil {
		logger.Println("GOPOD_SCOUT " + guard + ": not played (" + err.Error() + ") " + strings.TrimSpace(string(out)))
		return
	}
	logger.Println("GOPOD_SCOUT " + guard + ": " + strings.TrimSpace(string(out)))
}
