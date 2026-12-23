// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_cozmo_dizzy.go
package wirepod_ttr

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/kercre123/wire-pod/chipper/pkg/logger"
)

// The Cozmos in the dizzy check (dizzy-brobots.md): low, the intern says his dizzy line before the
// eyes go; gone, or left released too long, the Cozmo's security guard (battery_watch.guards) says
// which one and what to do, and when it's back. Once each, until it's charged or back.

// gopodCozmoHow: how a Cozmo is, from the interns' quiet checks.
type gopodCozmoHow struct {
	up, seen, onCharger bool // connected now; connected since it was last released; on its charger
	volts               float64
	lows, misses        int // readings in a row: low; not connected
	saidLow, saidGone   bool
	releasedAt          time.Time
}

var gopodCozmoVolts = regexp.MustCompile(`battery ([0-9.]+) V`)

// gopodCozmoReading: one check's answer (the helper's status) -> who says what now, "" for nothing.
// Low and gone both take two checks in a row: a voltage dips while it moves, a busy helper can miss one.
func gopodCozmoReading(intern, out string, now time.Time) (who, line string) {
	bw := gopodBrobotsSettings.BatteryWatch
	robot, _, _ := gopodRobotOf(intern)
	gopodCozmos.Lock()
	defer gopodCozmos.Unlock()
	h := gopodCozmos.how[intern]
	defer func() { gopodCozmos.how[intern] = h }()
	gone := ""
	switch {
	case strings.HasPrefix(out, "COZMO_UP"):
		wasGone := h.saidGone
		h.up, h.seen, h.misses, h.saidGone, h.releasedAt = true, true, 0, false, time.Time{}
		if wasGone { // its guard said it was gone: now it's back
			return strings.TrimSpace(bw.Guards[robot]), gopodGuardLine(bw.GuardBack, gopodCallName(intern))
		}
		h.onCharger = strings.Contains(out, "on the charger")
		if m := gopodCozmoVolts.FindStringSubmatch(out); m != nil {
			h.volts, _ = strconv.ParseFloat(m[1], 64)
		}
		switch {
		case strings.Contains(out, "charging") || h.volts >= bw.RecoverVolts:
			h.lows, h.saidLow = 0, false
		case h.volts > 0 && h.volts < bw.CozmoLowVolts:
			h.lows++
		default:
			h.lows = 0
		}
		if h.lows >= 2 && !h.saidLow {
			h.saidLow = true
			return intern, gopodBatteryDizzyWords(intern, h.onCharger)
		}
		return "", ""
	case strings.Contains(out, "released"):
		h.up, h.seen, h.misses = false, false, 0
		if h.releasedAt.IsZero() {
			h.releasedAt = now
		}
		if bw.CozmoReleasedMin > 0 && now.Sub(h.releasedAt) >= gopodSecondsToDuration(bw.CozmoReleasedMin*60) {
			gone = bw.CozmoReleased
		}
	default:
		h.up, h.releasedAt = false, time.Time{}
		if h.seen {
			h.misses++
		}
		if h.misses >= 2 {
			gone = bw.CozmoDown
		}
	}
	if gone == "" || h.saidGone {
		return "", ""
	}
	h.saidGone = true
	return strings.TrimSpace(bw.Guards[robot]), gopodCozmoFill(gone, intern, robot)
}

func gopodCozmoFill(line, intern, robot string) string {
	return strings.TrimSpace(strings.NewReplacer("{cozmo}", robot, "{intern}", gopodCallName(intern)).Replace(line))
}

// gopodCozmoWarn: said at the next safe spot (never during a reply or a run), if it's still so then.
func gopodCozmoWarn(intern, who, line string) {
	if who == "" || GopodRobotsOff() {
		return
	}
	logger.Println("GOPOD_COZMO " + who + ": " + line)
	defer gopodBatterySafeSpot()()
	gopodCozmos.Lock()
	h := gopodCozmos.how[intern]
	gopodCozmos.Unlock()
	if still := who == intern && h.saidLow && h.up || who != intern && h.saidGone != h.up; still { // gone, or back
		gopodReporterSay(who, line, true, true)
	}
}

// gopodCozmoDizzy: an intern asked the catchphrase - his Cozmo's battery level and how it is; ok false
// when he has no Cozmo.
func gopodCozmoDizzy(who string) (a gopodDizzyAnswer, ok bool) {
	robot, body, _ := gopodRobotOf(who)
	if body != "Cozmo" {
		return a, false
	}
	bw := gopodBrobotsSettings.BatteryWatch
	gopodCozmos.Lock()
	h := gopodCozmos.how[who]
	gopodCozmos.Unlock()
	state, how := "good", ""
	switch {
	case !h.up:
		return gopodDizzyAnswer{gopodCozmoFill(bw.AskStates["cozmo_missing"], who, robot), strings.ReplaceAll(bw.AskNote, "{state}", "missing")}, true
	case h.saidLow || h.volts > 0 && h.volts < bw.CozmoLowVolts:
		state, how = "dizzy", gopodBatteryDizzyWords(who, h.onCharger)
	}
	line := strings.NewReplacer("{volts}", fmt.Sprintf("%.2f", h.volts), "{state}", how).Replace(bw.AskLine)
	return gopodDizzyAnswer{strings.Join(strings.Fields(line), " "), strings.ReplaceAll(bw.AskNote, "{state}", state)}, true
}

// ## EOF
