// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_battery_watch.go
package wirepod_ttr

import (
	"context"
	"fmt"
	"math/rand"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/fforchino/vector-go-sdk/pkg/vector"
	"github.com/fforchino/vector-go-sdk/pkg/vectorpb"
	"github.com/kercre123/wire-pod/chipper/pkg/logger"
	"github.com/kercre123/wire-pod/chipper/pkg/vars"
)

// gopodBatteryLow: whether each Brobot has had his say for this drop, and his last reading (the one
// before this one, for a dip).
var gopodBatteryLow = struct {
	sync.Mutex
	said   map[string]bool
	prev   map[string]float64
	seen   map[string]bool // read at least once this Wire-Pod session
	misses map[string]int  // readings in a row that didn't work
	full   map[string]bool // on his charger, the robot's own level FULL (gopodBatteryFull)
	home   map[string]bool // on his charger
}{said: map[string]bool{}, prev: map[string]float64{}, seen: map[string]bool{}, misses: map[string]int{}, full: map[string]bool{}, home: map[string]bool{}}

// gopodBatteryFull: on his charger at FULL he's full, whatever the volts.
func gopodBatteryFull(level string, onCharger bool) bool {
	return onCharger && level == "FULL"
}

// gopodBatteryBack: a reading -> whether he's just back (a freeze, a reboot, a drained battery) -
// read before this session, then back_after_misses readings in a row that didn't work, and now one
// that does.
func gopodBatteryBack(esn string, ok bool) bool {
	n := gopodBrobotsSettings.BatteryWatch.BackAfterMisses
	gopodBatteryLow.Lock()
	defer gopodBatteryLow.Unlock()
	if !ok {
		if gopodBatteryLow.seen[esn] {
			gopodBatteryLow.misses[esn]++
		}
		return false
	}
	back := n > 0 && gopodBatteryLow.seen[esn] && gopodBatteryLow.misses[esn] >= n
	gopodBatteryLow.seen[esn], gopodBatteryLow.misses[esn] = true, 0
	return back
}

// gopodBatteryDecide: one reading -> whether to say the line now, and the new said state.
func gopodBatteryDecide(said bool, prev, volts float64, charging, onCharger, full bool) (sayNow, saidAfter bool) {
	bw := gopodBrobotsSettings.BatteryWatch
	if charging || full {
		return false, false
	}
	// a dip counts off the charger only: on it, the voltage settles when charging stops (topped off)
	dip := !onCharger && bw.DipVolts > 0 && prev > 0 && volts > 0 && prev-volts >= bw.DipVolts
	if dip && !said {
		return true, true
	}
	if volts >= bw.RecoverVolts {
		return false, false
	}
	if volts > 0 && volts < bw.LowVolts && !said {
		return true, true
	}
	return false, said
}

func init() {
	go gopodBatteryWatch()
}

func gopodBatteryWatch() {
	for {
		bw := gopodBrobotsSettings.BatteryWatch
		every := gopodSecondsToDuration(bw.IntervalSeconds)
		if every <= 0 {
			every = time.Minute
		}
		time.Sleep(every)
		if bw = gopodBrobotsSettings.BatteryWatch; !bw.Enabled { // as set now, not before the wait
			continue
		}
		for _, esn := range []string{gopodBrobot1ESN, gopodBrobot2ESN} {
			gopodBatteryCheck(esn)
			gopodVectorVolumeOnce(esn)
		}
		gopodScoutCheck()                                   // the guards' Scouts (gopod_scouts.go)
		gopodScoutSenseCheck()                              // their senses (gopod_scout_senses.go)
		if gopodCozmoChecking.CompareAndSwap(false, true) { // the interns' Cozmos (gopod_cozmos.go) - a slow bridge never holds up the watch
			go func() {
				defer gopodCozmoChecking.Store(false)
				gopodCozmoCheck()
			}()
		}
	}
}

type gopodBatteryLogged struct {
	volts              float64
	level              string
	charging, onCharge bool
}

// gopodBatteryLogLast: each robot's last logged battery line (esn -> gopodBatteryLogged).
var gopodBatteryLogLast sync.Map

// gopodBatteryLogChanged: true when this check is worth a log line (the first check, a new level,
// charging or charger state, or 0.05 V or more of change).
func gopodBatteryLogChanged(esn string, volts float64, level string, charging, onCharger bool) bool {
	now := gopodBatteryLogged{volts, level, charging, onCharger}
	if v, ok := gopodBatteryLogLast.Load(esn); ok {
		last := v.(gopodBatteryLogged)
		diff := volts - last.volts
		if diff < 0 {
			diff = -diff
		}
		if last.level == level && last.charging == charging && last.onCharge == onCharger && diff < 0.05 {
			return false
		}
	}
	gopodBatteryLogLast.Store(esn, now)
	return true
}

func gopodBatteryCheck(esn string) {
	var robot *vector.Vector
	for _, bot := range vars.BotInfo.Robots {
		if bot.Esn == esn {
			robot, _ = vector.New(vector.WithSerialNo(esn), vector.WithToken(bot.GUID), vector.WithTarget(bot.IPAddress+":443"))
			robot = GopodRobotsOffConn(robot) // robots off (gopod_robots_off.go)
			break
		}
	}
	if robot == nil {
		return
	}
	name := gopodBrobotName(esn)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	b, err := robot.Conn.BatteryState(ctx, &vectorpb.BatteryStateRequest{})
	cancel()
	if err != nil {
		logger.Println("GOPOD_BATTERY_WATCH " + name + " unknown: " + err.Error())
		gopodBatteryRemember(esn, "unknown: "+err.Error())
		gopodNetworkMiss(esn, err)
		gopodBatteryBack(esn, false)
		return
	}
	gopodNetworkBack(esn)
	if gopodBatteryBack(esn, true) {
		if last := gopodBatteryTempLast(esn); last != "" {
			logger.Println("GOPOD_BATTERY_WATCH " + name + " back - his last temperature before: " + last)
		}
		if line := strings.TrimSpace(gopodBrobotsSettings.BatteryWatch.BackLines[name]); line != "" && gopodNotDuringRun(name+" back") {
			logger.Println("GOPOD_BATTERY_WATCH " + name + " back (freeze, reboot or drained battery): " + line)
			go gopodBatterySafeSay(name, line)
		}
	}
	gopodBatteryTemp(esn, name)
	volts := float64(b.GetBatteryVolts())
	gopodBatteryRemember(esn, fmt.Sprintf("%.2f V, %s%s", volts, strings.TrimPrefix(b.GetBatteryLevel().String(), "BATTERY_LEVEL_"),
		map[bool]string{true: ", on the charger", false: ""}[b.GetIsOnChargerPlatform()]+map[bool]string{true: ", charging", false: ""}[b.GetIsCharging()]))
	level := strings.TrimPrefix(b.GetBatteryLevel().String(), "BATTERY_LEVEL_")
	if gopodBatteryLogChanged(esn, volts, level, b.GetIsCharging(), b.GetIsOnChargerPlatform()) {
		logger.Println(fmt.Sprintf("GOPOD_BATTERY_WATCH %s volts=%.2f level=%s charging=%t on_charger=%t",
			name, volts, level, b.GetIsCharging(), b.GetIsOnChargerPlatform()))
	}
	if line := gopodChargerLog(esn, name, volts, b.GetIsOnChargerPlatform(), b.GetIsCharging(), time.Now()); line != "" {
		logger.Println(line)
	}
	gopodBatteryLow.Lock()
	prev := gopodBatteryLow.prev[esn]
	full := gopodBatteryFull(level, b.GetIsOnChargerPlatform())
	sayNow, said := gopodBatteryDecide(gopodBatteryLow.said[esn], prev, volts, b.GetIsCharging(), b.GetIsOnChargerPlatform(), full)
	gopodBatteryLow.said[esn] = said
	gopodBatteryLow.full[esn] = full
	gopodBatteryLow.home[esn] = b.GetIsOnChargerPlatform()
	if volts > 0 {
		gopodBatteryLow.prev[esn] = volts
	}
	if prev > 0 && volts > 0 && prev-volts >= gopodBrobotsSettings.BatteryWatch.DipVolts && gopodBrobotsSettings.BatteryWatch.DipVolts > 0 {
		logger.Println(fmt.Sprintf("GOPOD_BATTERY_WATCH %s dip: %.2f V -> %.2f V", name, prev, volts))
	}
	gopodBatteryLow.Unlock()
	if sayNow {
		go gopodBatterySay(esn, name, volts, b.GetIsOnChargerPlatform())
	}
}

// gopodBatteryLast: each Brobot's last reading.
var gopodBatteryLast = struct {
	sync.Mutex
	text map[string]string
	at   map[string]time.Time
}{text: map[string]string{}, at: map[string]time.Time{}}

func gopodBatteryRemember(esn, text string) {
	gopodBatteryLast.Lock()
	gopodBatteryLast.text[esn], gopodBatteryLast.at[esn] = text, time.Now()
	gopodBatteryLast.Unlock()
}

// gopodBatterySay: once no reply and no run is going, the Brobot says one of his lines
// (gopodRecordSay: his bubble and his voice).
func gopodBatterySay(esn, name string, volts float64, onCharger bool) {
	said := gopodBatteryDizzyWords(name, onCharger)
	if said == "" {
		return
	}
	defer gopodBatterySafeSpot()()
	guard, warning, reply, line := gopodBatteryLines(name, volts, said)
	logger.Println(fmt.Sprintf("GOPOD_BATTERY_WATCH %s low (%.2f V): %s", name, volts, line))
	if guard != "" && gopodReporterSayTo(guard, "", warning, true, true) {
		line = reply
	}
	gopodBodySay(name, line)
	if !onCharger {
		gopodBatteryGoHome(esn, name)
	}
}

// gopodBatteryGoHome: off his charger, he heads home (battery_watch.go_home_intent; "" = stays put).
func gopodBatteryGoHome(esn, name string) {
	intent := strings.TrimSpace(gopodBrobotsSettings.BatteryWatch.GoHomeIntent)
	if intent == "" {
		return
	}
	out := gopodRobotCall(esn, false, func(robot *vector.Vector, ctx context.Context) string {
		if _, err := robot.Conn.AppIntent(ctx, &vectorpb.AppIntentRequest{Intent: intent}); err != nil {
			return "not sent - " + err.Error()
		}
		return "sent"
	})
	logger.Println("GOPOD_BATTERY_WATCH " + name + " go home (" + intent + "): " + out)
}

// gopodNotDuringRun: a Brobot off the network and back during a run (duo-reboot's reboot) is the run's -
// the guards' buzz and his back line aren't said then, nor held for after it. True: say it.
func gopodNotDuringRun(what string) bool {
	if r, ok := gopodRunNow(); ok {
		logger.Println("GOPOD_BATTERY_WATCH " + what + " during the run " + r.Name + " - not said")
		return false
	}
	if gopodSweepGoing.Load() {
		logger.Println("GOPOD_BATTERY_WATCH " + what + " during the security sweep - the sweep says how he is")
		return false
	}
	return true
}

// gopodSweepRecheck: reads a Brobot not detected again, during the sweep's wait for him.
var gopodSweepRecheck = gopodBatteryCheck

// gopodSweepGoing: a security sweep is going; gopodSweepDone: when the last one ended (unix ms).
var gopodSweepGoing atomic.Bool
var gopodSweepDone atomic.Int64

// gopodBatterySafeSpot: live chat only, between replies - never while a reply, a run or a draft is
// going.
func gopodBatterySafeSpot() func() {
	for gopodReplyBusy() || gopodRunActive() || gopodSweepGoing.Load() {
		time.Sleep(2 * time.Second)
	}
	return gopodTurnBeginOwn("battery", false)
}

// gopodBatterySafeSay: his line alone, his bubble and voice, at the next safe spot.
func gopodBatterySafeSay(name, line string) {
	defer gopodBatterySafeSpot()()
	gopodBodySay(name, line)
}

// gopodBatteryLines: what a low battery says - his guard (none: ""), the guard's warning and
// handover, his reply after it, and his line alone (with no guard).
func gopodBatteryLines(name string, volts float64, line string) (guard, warning, reply, alone string) {
	bw := gopodBrobotsSettings.BatteryWatch
	guard = gopodGuardFor(name)
	if guard == "" {
		return "", "", line, line
	}
	warn := strings.NewReplacer("{brobot}", name, "{volts}", fmt.Sprintf("%.2f", volts)).Replace(bw.GuardWarning)
	hand := gopodNicknameFill(guard, strings.ReplaceAll(bw.GuardHandover, "{brobot}", name))
	come := gopodNicknameFill(name, gopodBrobotsSettings.Openers["comeback"])
	reply = strings.Join(strings.Fields(strings.NewReplacer("{comeback}", come, "{line}", line).Replace(bw.Reply)), " ")
	return guard, strings.TrimSpace(warn + " " + hand), reply, line
}

// gopodSecuritySweep: before a run checks in, each Brobot's guard (battery_watch.guards) sweeps him
// - found, and above low_volts.
func gopodSecuritySweep() bool {
	bw := gopodBrobotsSettings.BatteryWatch
	if GopodRobotsOff() || bw.SweepClear.pick() == "" {
		return true
	}
	gopodBatteryLast.Lock()
	read := len(gopodBatteryLast.text) > 0
	gopodBatteryLast.Unlock()
	if len(vars.BotInfo.Robots) == 0 && !read {
		return true
	}
	fresh := 2 * gopodSecondsToDuration(bw.IntervalSeconds)
	var wg sync.WaitGroup
	for _, esn := range []string{gopodBrobot1ESN, gopodBrobot2ESN} {
		gopodBatteryLast.Lock()
		old := time.Since(gopodBatteryLast.at[esn]) > fresh
		gopodBatteryLast.Unlock()
		if old {
			wg.Add(1)
			go func(esn string) { defer wg.Done(); gopodBatteryCheck(esn) }(esn)
		}
	}
	wg.Wait()
	gopodSweepGoing.Store(true)
	defer func() { gopodSweepDone.Store(time.Now().UnixMilli()); gopodSweepGoing.Store(false) }()
	gopodSweepWaitBack(gopodSecondsToDuration(bw.SweepWaitSeconds))
	ok := true
	var notReady []string
	for _, esn := range []string{gopodBrobot1ESN, gopodBrobot2ESN} {
		name := gopodBrobotName(esn)
		line, clear := gopodSweepLine(esn)
		if !clear {
			ok = false
			notReady = append(notReady, name)
		}
		logger.Println("GOPOD_SECURITY_SWEEP " + name + ": " + strings.ReplaceAll(line, gopodSameLineMark, " "))
		if guard := gopodGuardFor(name); guard != "" {
			gopodReporterSay(guard, line, true, true) // heard before the run it gates starts
		}
	}
	if !ok && bw.SweepStop != "" {
		if role := gopodBrobotsSettings.SystemBubble.VoicePersona; role != "" {
			gopodReporterSay(role, strings.ReplaceAll(gopodTemplatePieces(bw.SweepStop), "{who}", strings.Join(notReady, " and ")), true, true)
		}
	}
	return ok
}

// gopodSweepWaitBack: a Brobot not detected gets up to wait to come back (one just reconnecting),
// read again each second.
func gopodSweepWaitBack(wait time.Duration) {
	until := time.Now().Add(wait)
	for {
		var missing []string
		for _, esn := range []string{gopodBrobot1ESN, gopodBrobot2ESN} {
			if _, state, _ := gopodBatteryHow(esn); state == "missing" {
				missing = append(missing, esn)
			}
		}
		if len(missing) == 0 || time.Now().After(until) {
			return
		}
		time.Sleep(time.Second)
		for _, esn := range missing {
			gopodSweepRecheck(esn)
		}
	}
}

// gopodBatteryHow: how he is, from his last reading - its volts; "missing" (not read, or off the
// network), "full" (on his charger at FULL), "low" (under low_volts), "dip" (a drop not yet
// recovered), else "good"; and whether he's on his charger.
func gopodBatteryHow(esn string) (volts float64, state string, onCharger bool) {
	gopodBatteryLast.Lock()
	last := gopodBatteryLast.text[esn]
	gopodBatteryLast.Unlock()
	gopodBatteryLow.Lock()
	volts, onCharger = gopodBatteryLow.prev[esn], gopodBatteryLow.home[esn]
	full, said := gopodBatteryLow.full[esn], gopodBatteryLow.said[esn]
	gopodBatteryLow.Unlock()
	switch {
	case last == "" || strings.HasPrefix(last, "unknown") || !gopodNetworkUp(esn):
		return volts, "missing", onCharger
	case full:
		return volts, "full", onCharger
	case volts > 0 && volts < gopodBrobotsSettings.BatteryWatch.LowVolts:
		return volts, "low", onCharger
	case said:
		return volts, "dip", onCharger
	}
	return volts, "good", onCharger
}

// gopodBatteryDizzyWords: his dizzy line (battery_watch.lines), with his help-me-home line
// (home_lines) when he's off the charger; "" when he has none.
func gopodBatteryDizzyWords(name string, onCharger bool) string {
	bw := gopodBrobotsSettings.BatteryWatch
	lines := bw.Lines[name]
	if len(lines) == 0 {
		return ""
	}
	said := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(lines[rand.Intn(len(lines))]), "|"))
	if home := strings.TrimSpace(bw.HomeLines[name]); home != "" && !onCharger {
		said += " " + home
	}
	return said
}

// gopodSweepLine: his guard's security sweep words for him (sweep_clear, sweep_full, sweep_low,
// sweep_missing), and whether he's clear to go on.
func gopodSweepLine(esn string) (string, bool) {
	bw := gopodBrobotsSettings.BatteryWatch
	n := 1
	if esn == gopodBrobot2ESN {
		n = 2
	}
	volts, state, _ := gopodBatteryHow(esn)
	line, ok := bw.SweepClear.pick(), true
	switch state {
	case "missing":
		line, ok = bw.SweepMissing.pick(), false
	case "full":
		if full := bw.SweepFull.pick(); full != "" {
			line = full
		}
	case "low":
		line, ok = bw.SweepLow.pick(), false
	}
	name := gopodBrobotName(esn)
	return gopodPronounsFor(strings.NewReplacer("{n}", fmt.Sprint(n), "{brobot}", name, "{volts}", fmt.Sprintf("%.2f", volts)).Replace(gopodTemplatePieces(line)), name), ok
}

// gopodVectorVolumeSet: the Vectors whose speaker volume (speaker_volume.vectors) is set this run.
var gopodVectorVolumeSet sync.Map

// gopodVectorVolumeOnce: sets a Vector's speaker to speaker_volume.vectors the first time GOPOD
// reaches it; tried again on the next watch until it takes.
func gopodVectorVolumeOnce(esn string) {
	v := gopodBrobotsSettings.SpeakerVolume.Vectors
	if esn == "" || v <= 0 || v > 5 {
		return
	}
	if done, ok := gopodVectorVolumeSet.Load(esn); ok && done.(int) == v {
		return
	}
	if _, err := gopodWirePodCall("volume", esn, url.Values{"volume": {strconv.Itoa(v)}}); err == nil {
		gopodVectorVolumeSet.Store(esn, v)
		logger.Println(fmt.Sprintf("GOPOD_VOLUME %s speaker volume %d of 5", gopodBrobotName(esn), v))
	}
}

// ## EOF
