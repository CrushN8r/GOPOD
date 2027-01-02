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
	up     map[string]string      // guard -> address, found by the last check
	busy   map[string]*sync.Mutex // guard -> one sound at a time on his Scout
	misses map[string]int         // guard -> checks in a row his Scout, once found, didn't answer
	gone   map[string]bool        // guard -> his Scout's not-detected alert was said
}{up: map[string]string{}, busy: map[string]*sync.Mutex{}, misses: map[string]int{}, gone: map[string]bool{}}

var gopodScoutLineRe = regexp.MustCompile(`^\s*(?:export\s+)?([A-Za-z_][A-Za-z0-9_]*)=["']?([^"'\s#]+)`)

// gopodScoutAddrs: each guard's Scout address, read from local_config (guard -> address).
func gopodScoutAddrs() map[string]string {
	sc := gopodBrobotsSettings.Scouts
	out := map[string]string{}
	if len(sc.Hosts) == 0 || strings.TrimSpace(sc.LocalConfig) == "" {
		return out
	}
	vals := gopodScoutLocalValues()
	for robot, key := range sc.Hosts {
		if gopodScoutReleased(robot) {
			continue // let go for the phone: not checked, not spoken on
		}
		if guard := gopodRobotWearer(robot); guard != "" && vals[key] != "" {
			out[guard] = vals[key]
		}
	}
	return out
}

// gopodScoutLocalValues: local_config's NAME=value lines (the Scouts' addresses live there).
func gopodScoutLocalValues() map[string]string {
	vals := map[string]string{}
	b, err := os.ReadFile(gopodHomePath(gopodBrobotsSettings.Scouts.LocalConfig))
	if err != nil {
		return vals
	}
	for _, line := range strings.Split(string(b), "\n") {
		if m := gopodScoutLineRe.FindStringSubmatch(line); m != nil {
			vals[m[1]] = m[2]
		}
	}
	return vals
}

// gopodScoutCheck: the guards' quiet check of their Scouts - a Scout answering on its robot port
// is found; each change is logged once. A Scout that was found and misses two checks in a row is
// not detected: its guard (battery_watch.guards) says so, and says when it's back.
func gopodScoutCheck() {
	defer gopodScoutAlerts()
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

// gopodScoutAlerts: after a check - a found Scout gone two checks in a row, or back after that.
func gopodScoutAlerts() {
	bw := gopodBrobotsSettings.BatteryWatch
	gopodScouts.Lock()
	var says [][2]string
	for robot := range gopodBrobotsSettings.Scouts.Hosts {
		wearer := gopodRobotWearer(robot)
		if wearer == "" {
			continue
		}
		key := wearer // the check finds him by the same name (gopodScoutAddrs)
		if gopodScoutReleased(robot) {
			gopodScouts.misses[key], gopodScouts.gone[key] = 0, false // let go: nobody's worried
			continue
		}
		_, up := gopodScouts.up[key]
		switch {
		case up && gopodScouts.gone[key]:
			gopodScouts.gone[key] = false
			says = append(says, [2]string{robot, gopodGuardLine(bw.GuardBack, gopodCallName(wearer))})
		case up:
			gopodScouts.misses[key] = 0
		case gopodScouts.misses[key] > 0 || gopodScoutSeen[key]:
			gopodScouts.misses[key]++
			if gopodScouts.misses[key] >= 2 && !gopodScouts.gone[key] {
				gopodScouts.gone[key] = true
				says = append(says, [2]string{robot, gopodGuardLine(bw.GuardDown, gopodCallName(wearer))})
			}
		}
		if up {
			gopodScoutSeen[key] = true
		}
	}
	gopodScouts.Unlock()
	for _, s := range says {
		if guard := gopodGuardFor(s[0]); guard != "" && s[1] != "" && !GopodRobotsOff() {
			go func(guard, line string) {
				logger.Println("GOPOD_SCOUT " + guard + " buzzed: " + line)
				defer gopodBatterySafeSpot()()
				gopodReporterSay(guard, line, true, true)
			}(guard, s[1])
		}
	}
}

// A Scout let go for the phone (its phone mode, its app's settings): GOPOD doesn't check it, speak
// on it or warn that it's gone, until it's captured again. A GOPOD restart captures every Scout.
var gopodScoutLetGo = struct {
	sync.Mutex
	m map[string]bool // robot ("Scout 1") -> let go
}{m: map[string]bool{}}

func gopodScoutReleased(robot string) bool {
	gopodScoutLetGo.Lock()
	defer gopodScoutLetGo.Unlock()
	return gopodScoutLetGo.m[robot]
}

// gopodScoutHold lets a Scout go (release) or takes it back (capture). Captured, it's checked at once:
// true when it answers.
func gopodScoutHold(robot string, release bool) bool {
	gopodScoutLetGo.Lock()
	if release {
		gopodScoutLetGo.m[robot] = true
	} else {
		delete(gopodScoutLetGo.m, robot)
	}
	gopodScoutLetGo.Unlock()
	gopodScoutCheck()
	if release {
		return false
	}
	_, addr := gopodScoutFor(gopodRobotWearer(robot))
	return addr != ""
}

// gopodScoutSeen: guards whose Scout has been found since GOPOD started - a Scout never found is
// switched off, nobody's worried.
var gopodScoutSeen = map[string]bool{}

// gopodGuardFor: the guard who gives robot's warnings (battery_watch.guards). Both guards answer for
// all of them: when his Scout has dropped out and the other guard's Scout is up, the other guard
// takes it.
func gopodGuardFor(robot string) string {
	guards := gopodBrobotsSettings.BatteryWatch.Guards
	g := strings.TrimSpace(guards[robot])
	if g == "" {
		return ""
	}
	if up, _ := gopodScoutFor(g); up != "" {
		return g
	}
	for _, other := range guards {
		if other = strings.TrimSpace(other); other != "" && !strings.EqualFold(other, g) {
			if up, _ := gopodScoutFor(other); up != "" {
				return other
			}
		}
	}
	return g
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
func gopodScoutSay(guard, addr, file string, at time.Time) bool {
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
	vol := sc.Volume
	if vol <= 0 {
		vol = 1
	}
	out, err := gopodAsOperator(exec.CommandContext(ctx, "python3", tool, addr, file, strconv.FormatFloat(vol, 'f', -1, 64),
		strconv.FormatFloat(sc.LeadInSeconds, 'f', -1, 64))).CombinedOutput()
	if err != nil {
		logger.Println("GOPOD_SCOUT " + guard + ": not played (" + err.Error() + ") " + strings.TrimSpace(string(out)))
		return false
	}
	logger.Println("GOPOD_SCOUT " + guard + ": " + strings.TrimSpace(string(out)))
	return true
}
