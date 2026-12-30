// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_session.go
package wirepod_ttr

import (
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/kercre123/wire-pod/chipper/pkg/logger"
)

type gopodRun struct {
	Name    string    `json:"name"`
	Kind    string    `json:"kind"` // "song", "phcal"
	PID     int       `json:"pid,omitempty"`
	Started time.Time `json:"started"`
	Section string    `json:"section,omitempty"` // the step it's on (gopod_run action=step)
	Step    string    `json:"step,omitempty"`
	Who     string    `json:"who,omitempty"`
}

// GopodRunStep: the run's step now - its part, the step and who it's for.
func GopodRunStep(section, step, who string) {
	gopodSession.Lock()
	defer gopodSession.Unlock()
	if r := gopodSession.run; r != nil {
		r.Section, r.Step, r.Who = section, step, who
	}
}

// gopodSongNowLine: brain_chain.song_now_line for the song playing now ("" with none).
func gopodSongNowLine() string {
	line := strings.TrimSpace(gopodBrobotsSettings.BrainChain.SongNowLine)
	r, ok := gopodRunNow()
	if line == "" || !ok || r.Kind != "song" {
		return ""
	}
	return strings.Join(strings.Fields(strings.NewReplacer("{run}", r.Name, "{section}", r.Section, "{step}", r.Step, "{who}", r.Who).Replace(line)), " ")
}

// gopodRunTurn: the run's turn of the master chat queue.
var gopodRunTurn atomic.Int64

var gopodSession = struct {
	sync.Mutex
	run      *gopodRun
	gateSaid time.Time // when session.run_gate_text was last shown
}{}

// gopodRunNow: the run going, if any.
func gopodRunNow() (gopodRun, bool) {
	gopodSession.Lock()
	defer gopodSession.Unlock()
	r := gopodSession.run
	if r == nil {
		return gopodRun{}, false
	}
	if r.PID > 0 && syscall.Kill(r.PID, 0) == syscall.ESRCH {
		logger.Println("GOPOD_SESSION run " + r.Name + " gone without checking out - cleared")
		gopodSession.run = nil
		return gopodRun{}, false
	}
	return *r, true
}

// gopodRunActive: any run is going.
func gopodRunActive() bool {
	_, ok := gopodRunNow()
	return ok
}

// gopodSongRunning: a song run (the golden song engine) is going.
func gopodSongRunning() bool {
	r, ok := gopodRunNow()
	return ok && r.Kind == "song"
}

// GopodSessionPhase: "warming", "run" or "ready".
func GopodSessionPhase() string {
	if gopodWarmGateClosed.Load() {
		return "warming"
	}
	if gopodRunActive() {
		return "run"
	}
	return "ready"
}

// gopodRunsStarted: the runs checked in since Wire-Pod started (the tour loop's start run).
var gopodRunsStarted atomic.Int64

// GopodRunStart checks a run in.
func GopodRunStart(name, kind string, pid int) (bool, string) {
	if gopodWarmGateClosed.Load() && kind != "phcal" {
		logger.Println("GOPOD_SESSION run " + name + " refused: not ready yet")
		return false, "warming"
	}
	if r, ok := gopodRunNow(); ok {
		logger.Println("GOPOD_SESSION run " + name + " refused: " + r.Name + " is going")
		gopodSessionSay(gopodBrobotsSettings.Session.BusyText)
		return false, r.Name
	}
	if !gopodSecuritySweep() {
		logger.Println("GOPOD_SESSION run " + name + " refused: security sweep")
		return false, "security sweep"
	}
	gopodSession.Lock()
	gopodSession.run = &gopodRun{Name: name, Kind: kind, PID: pid, Started: time.Now()}
	gopodSession.Unlock()
	gopodRunsStarted.Add(1)
	logger.Println("GOPOD_SESSION run " + name + " (" + kind + ") started")
	if kind == "song" {
		gopodCozmoLook("wake_call")
	}
	gopodRunTurn.Store(gopodTurnBeginAtOnce("run "+name, false))
	GopodChatFeedAdd(gopodBrobotsSettings.ReporterVoices.Role, gopodLoopPauseMark)
	gopodSessionLogRunStart(name)
	GopodChatHoldEnd("run " + name)
	if _, named := gopodBrobotsSettings.Session.RunNames[name]; named {
		if text := gopodRunText(gopodBrobotsSettings.Session.StartedText, name); strings.TrimSpace(text) != "" {
			GopodSystemSayHeard(text, 0)
		}
		gopodRiffAhead("complete_text", gopodRunText(gopodBrobotsSettings.Session.CompleteText, name))
	}
	if kind == "song" {
		gopodOpenerSay(gopodExperienceBySession(name))
	}
	return true, ""
}

// GopodRunEnd checks a run out.
func GopodRunEnd(name, reason string) {
	GopodRunEndThen(name, reason, nil)
}

// GopodRunEndThen is GopodRunEnd; a run that played to its end then runs then, after its
// complete_text is heard.
func GopodRunEndThen(name, reason string, then func()) {
	gopodSession.Lock()
	r := gopodSession.run
	if r == nil || (name != "" && r.Name != name) {
		gopodSession.Unlock()
		return
	}
	gopodSession.run = nil
	gopodSession.Unlock()
	gopodTurnEnd(gopodRunTurn.Swap(0))
	gopodWarmingEnd()
	logger.Println("GOPOD_SESSION run " + r.Name + " ended reason=" + reason + " took=" + time.Since(r.Started).Round(time.Second).String())
	gopodBrainPerformed(r.Name, reason)
	if r.Kind == "song" && reason == "done" {
		gopodCozmoLook("good_run")
	} else if r.Kind == "song" {
		gopodCozmoLook("stopped_run")
	}
	go gopodSessionLogRunEnd(r.Started)
	if e := gopodExperienceBySession(r.Name); e != nil && gopodExperienceRan(e) {
		gopodOpenerAhead(e)
	}
	resume := func() { GopodChatFeedAdd(gopodBrobotsSettings.ReporterVoices.Role, gopodLoopResumeMark) }
	if _, named := gopodBrobotsSettings.Session.RunNames[r.Name]; named && reason == "done" {
		text := gopodRunText(gopodBrobotsSettings.Session.CompleteText, r.Name)
		go func() {
			text := gopodRiffLine("complete_text", text)
			if then == nil {
				GopodSystemSayHeard(text, 0)
			} else {
				GopodSystemSayHeard(text, 30*time.Second)
				then()
			}
			resume()
		}()
		return
	}
	if reason == "stopped" && !gopodClosingOut.Load() {
		text := gopodRunText(gopodBrobotsSettings.Session.StoppedText, r.Name)
		go func() {
			GopodSystemSayHeard(text, 0)
			resume()
		}()
		return
	}
	resume()
}

// The page's background loop, quiet during a run (gopod_brobots_chat.js).
const (
	gopodLoopPauseMark  = "loop_pause"
	gopodLoopResumeMark = "loop_resume"
)

// gopodRunGateDrop: Rule D for a typed, numpad, page or voice line during a run - true when the
// line is dropped (session.run_gate_text shown, at most once every few seconds).
func gopodRunGateDrop(esn, how, text string) bool {
	r, ok := gopodRunNow()
	if !ok {
		return false
	}
	logger.Println("GOPOD_SESSION dropped " + how + " for " + esn + " during run " + r.Name + ": " + text)
	gopodSession.Lock()
	say := time.Since(gopodSession.gateSaid) > 5*time.Second
	if say {
		gopodSession.gateSaid = time.Now()
	}
	gopodSession.Unlock()
	if say {
		gopodSessionSay(gopodBrobotsSettings.Session.RunGateText)
	}
	return true
}

// gopodRunText: a session line with {run} as the run's name (session.run_names), "Run" for a run
// not listed.
func gopodRunText(text, name string) string {
	shown := gopodBrobotsSettings.Session.RunNames[name]
	if shown == "" {
		shown = "Run"
	}
	return strings.ReplaceAll(text, "{run}", shown)
}

// gopodSessionSay: a Goverlord line, its bubble shown with its voice.
func gopodSessionSay(text string) {
	if strings.TrimSpace(text) != "" {
		go GopodSystemSayHeard(text, 0)
	}
}

// ## EOF
