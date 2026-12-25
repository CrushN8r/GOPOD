package wirepod_ttr

import (
	"strconv"
	"strings"
	"sync"

	"github.com/kercre123/wire-pod/chipper/pkg/logger"
)

// The T95 boxes' heat (security/t95_boxes/t95-heat.md): each Cozmo check also reads its bridge
// box's hottest zone. At t95_hot_c or hotter, the box's guard (his Cozmo's, battery_watch.guards)
// warns once; back under t95_cool_c, he says so, and it can warn again.

// gopodT95TempCmd: the box's hottest zone, in thousandths of a degree, on its own last line.
const gopodT95TempCmd = `echo "T95_TEMP $(cat /sys/class/thermal/thermal_zone*/temp 2>/dev/null | sort -n | tail -1)"`

var gopodT95Hot sync.Map // intern -> true while his box's warning stands

var gopodT95Last sync.Map // intern -> his box's last temperature (C), for the roll call

// gopodT95Heat: the check's answer without its temperature line; warns or clears on the way.
func gopodT95Heat(intern, out string) string {
	i := strings.LastIndex(out, "T95_TEMP")
	if i < 0 {
		return out
	}
	rest := strings.TrimSpace(out[i+len("T95_TEMP"):])
	out = strings.TrimSpace(out[:i])
	milli, err := strconv.Atoi(rest)
	if err != nil {
		return out
	}
	gopodT95Last.Store(intern, float64(milli)/1000)
	if who, line := gopodT95Reading(intern, float64(milli)/1000); line != "" {
		go gopodT95Warn(who, line)
	}
	return out
}

// gopodT95Reading: one temperature -> who says what now, "" for nothing.
func gopodT95Reading(intern string, c float64) (who, line string) {
	bw := gopodBrobotsSettings.BatteryWatch
	if bw.T95HotC <= 0 {
		return "", ""
	}
	robot, _, _ := gopodRobotOf(intern)
	_, hot := gopodT95Hot.Load(intern)
	var say string
	switch {
	case !hot && c >= bw.T95HotC:
		gopodT95Hot.Store(intern, true)
		say = bw.T95Hot
	case hot && c < bw.T95CoolC:
		gopodT95Hot.Delete(intern)
		say = bw.T95Cool
	default:
		return "", ""
	}
	box := "T95 box " + robot[strings.LastIndex(robot, " ")+1:]
	return gopodGuardFor(robot), strings.TrimSpace(strings.NewReplacer("{box}", box, "{c}", strconv.Itoa(int(c+0.5))).Replace(say))
}

// gopodT95Warn: said at the next safe spot (never during a reply or a run).
func gopodT95Warn(who, line string) {
	logger.Println("GOPOD_T95 " + who + ": " + line)
	if who == "" || GopodRobotsOff() {
		return
	}
	defer gopodBatterySafeSpot()()
	gopodReporterSay(who, line, true, true)
}
