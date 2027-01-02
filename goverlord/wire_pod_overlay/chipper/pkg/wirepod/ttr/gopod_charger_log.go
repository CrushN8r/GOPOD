package wirepod_ttr

import (
	"fmt"
	"sync"
	"time"
)

// GOPOD_CHARGER: each Brobot's volts as he goes on and off his charger - the line at the change
// (how long he was in the state before, his volts then and now), and at each of battery_watch's
// charger_log_minutes after it (10_robots.json). Read them with: journalctl -u wire-pod | grep GOPOD_CHARGER

type gopodChargerState struct {
	on     bool
	since  time.Time
	volts  float64 // at the change
	logged int     // how many of the minutes marks are logged
}

var gopodChargerStates = struct {
	sync.Mutex
	by map[string]*gopodChargerState
}{by: map[string]*gopodChargerState{}}

func gopodChargerWhere(on bool) string {
	if on {
		return "on the charger"
	}
	return "off the charger"
}

func gopodChargerFor(d time.Duration) string {
	d = d.Round(time.Minute)
	if d < time.Minute {
		return "under a minute"
	}
	h, m := int(d.Hours()), int(d.Minutes())%60
	if h == 0 {
		return fmt.Sprintf("%d min", m)
	}
	return fmt.Sprintf("%d h %d min", h, m)
}

// gopodChargerLog: the GOPOD_CHARGER line this check is worth, "" when none.
func gopodChargerLog(esn, name string, volts float64, onCharger, charging bool, now time.Time) string {
	if volts <= 0 {
		return ""
	}
	gopodChargerStates.Lock()
	defer gopodChargerStates.Unlock()
	st := gopodChargerStates.by[esn]
	how := fmt.Sprintf("charging=%t", charging)
	if st == nil { // the first check: where he is, from now
		gopodChargerStates.by[esn] = &gopodChargerState{on: onCharger, since: now, volts: volts}
		return fmt.Sprintf("GOPOD_CHARGER %s %s: %.2f V, %s", name, gopodChargerWhere(onCharger), volts, how)
	}
	if st.on != onCharger {
		line := fmt.Sprintf("GOPOD_CHARGER %s %s after %s %s: %.2f V then, %.2f V now (%+.2f), %s", name, gopodChargerWhere(onCharger),
			gopodChargerFor(now.Sub(st.since)), map[bool]string{true: "on it", false: "off it"}[st.on], st.volts, volts, volts-st.volts, how)
		*st = gopodChargerState{on: onCharger, since: now, volts: volts}
		return line
	}
	marks := gopodBrobotsSettings.BatteryWatch.ChargerLogMinutes
	line := ""
	for st.logged < len(marks) && now.Sub(st.since) >= time.Duration(marks[st.logged]*float64(time.Minute)) {
		line = fmt.Sprintf("GOPOD_CHARGER %s %s %s: %.2f V (%+.2f since the change), %s", name, gopodChargerWhere(onCharger),
			gopodChargerFor(now.Sub(st.since)), volts, volts-st.volts, how)
		st.logged++
	}
	return line
}
