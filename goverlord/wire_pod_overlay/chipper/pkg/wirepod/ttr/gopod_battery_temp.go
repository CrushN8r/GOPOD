package wirepod_ttr

// The guards' temperature log: with each battery reading, his robot's temperature (its thermal
// zones, read over SSH), logged when it moves - and his last one on the "back" line after a freeze.

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/kercre123/wire-pod/chipper/pkg/logger"
)

// gopodBatteryTemps: each robot's last temperature reading (esn -> gopodBatteryTempRead).
var gopodBatteryTemps sync.Map

type gopodBatteryTempRead struct {
	at   time.Time
	max  int
	line string
}

// gopodBatteryTempLast: his last temperature line and when ("" with none).
func gopodBatteryTempLast(esn string) string {
	if v, ok := gopodBatteryTemps.Load(esn); ok {
		if r := v.(gopodBatteryTempRead); r.line != "" {
			return r.line + " (" + r.at.Format("15:04:05") + ")"
		}
	}
	return ""
}

// gopodBatteryTemp: his robot's temperature, read at most every temp_every_seconds, in the
// background; logged the first time and when the hottest zone moves temp_change_c or more.
func gopodBatteryTemp(esn, name string) {
	bw := gopodBrobotsSettings.BatteryWatch
	if bw.TempEverySeconds <= 0 {
		return
	}
	last := gopodBatteryTempRead{}
	if v, ok := gopodBatteryTemps.Load(esn); ok {
		last = v.(gopodBatteryTempRead)
		if time.Since(last.at) < time.Duration(bw.TempEverySeconds*float64(time.Second)) {
			return
		}
	}
	gopodBatteryTemps.Store(esn, gopodBatteryTempRead{time.Now(), last.max, last.line})
	go func() {
		c, err := gopodRobotSSH(esn)
		if err != nil {
			return
		}
		defer c.Close()
		out, err := gopodRobotRun(c, `for z in /sys/class/thermal/thermal_zone*; do echo "$(cat $z/type) $(cat $z/temp)"; done`)
		if err != nil {
			return
		}
		max, line := gopodBatteryTempLine(out)
		if line == "" {
			return
		}
		gopodBatteryTemps.Store(esn, gopodBatteryTempRead{time.Now(), max, line})
		diff := max - last.max
		if diff < 0 {
			diff = -diff
		}
		if last.line == "" || float64(diff) >= bw.TempChangeC {
			logger.Println("GOPOD_BATTERY_WATCH " + name + " temp " + line)
		}
	}()
}

// gopodBatteryTempLine: the thermal zones ("cpu0-2-lowf 84000" lines, millidegrees) as
// "max=84C cpu0-2-lowf=84 ...", and the hottest.
func gopodBatteryTempLine(out string) (int, string) {
	max := -1000
	var parts []string
	for _, l := range strings.Split(strings.TrimSpace(out), "\n") {
		f := strings.Fields(l)
		if len(f) != 2 {
			continue
		}
		var m int
		if _, err := fmt.Sscanf(f[1], "%d", &m); err != nil {
			continue
		}
		c := m / 1000
		if c > max {
			max = c
		}
		parts = append(parts, fmt.Sprintf("%s=%d", f[0], c))
	}
	if len(parts) == 0 {
		return 0, ""
	}
	return max, fmt.Sprintf("max=%dC ", max) + strings.Join(parts, " ")
}

// ## EOF
