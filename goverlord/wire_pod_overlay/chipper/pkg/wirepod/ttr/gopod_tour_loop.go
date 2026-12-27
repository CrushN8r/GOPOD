// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_tour_loop.go
package wirepod_ttr

import (
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/kercre123/wire-pod/chipper/pkg/logger"
)

// The tour loop (tour_loop in 09_the_game.json): after the opener's LLM Ready, the game leads the
// visitor through GOPOD by itself. A quiet wait, then the start run (Brobots Ready); then Brobot 1's
// intro and his first reminder; then, after every quiet wait, the asker (GEMMA) asks Brobot 1 the next
// stop of the tour - its card's own first ask - until every stop is reached (gopodGameAllRevealed).
// A visitor's line is answered first and the wait starts over; stop run ends the loop.
var gopodTourLoopRunning, gopodTourLoopStop atomic.Bool

// gopodTourLoopStart: the loop, once per session, off the opener (never in a test).
func gopodTourLoopStart() {
	tl := gopodBrobotsSettings.TourLoop
	if !tl.On || testing.Testing() || !gopodTourLoopRunning.CompareAndSwap(false, true) {
		return
	}
	gopodTourLoopStop.Store(false)
	go func() {
		defer gopodTourLoopRunning.Store(false)
		gopodTourLoop()
	}()
}

func gopodTourLoop() {
	tl := gopodBrobotsSettings.TourLoop
	wait := gopodSecondsToDuration(tl.WaitSeconds)
	to := tl.To
	if to == "" {
		to = "Brobot 1"
	}
	esn := gopodBrobotESN(to)
	logger.Println("GOPOD_TOUR_LOOP starts")
	runs := gopodRunsStarted.Load()
	if !gopodTourLoopQuiet(wait) {
		return
	}
	if gopodRunsStarted.Load() != runs { // a song played meanwhile (duo-reboot's Brobots Ready): that was the start
		logger.Println("GOPOD_TOUR_LOOP a run already played - no start run")
	} else if start := strings.TrimSpace(tl.Start); start != "" {
		if gopodRunTypedCommand(esn, start) {
			gopodTourLoopRunDone(gopodSecondsToDuration(tl.StartWaitSeconds))
		} else {
			logger.Println("GOPOD_TOUR_LOOP no run for: " + start)
		}
		if gopodTourLoopStop.Load() {
			return
		}
	}
	intro := strings.TrimSpace(tl.IntroText)
	if rem := gopodReminderLineFor(esn, ""); rem != "" {
		intro = strings.TrimSpace(intro + "\n" + rem)
	}
	if intro != "" {
		gopodRecordSay(to, intro)
	}
	asked := map[string]bool{}
	for !gopodGameAllRevealed() {
		if !gopodTourLoopQuiet(wait) {
			return
		}
		q, ok := gopodTourLoopNext(asked)
		if !ok {
			logger.Println("GOPOD_TOUR_LOOP no stop left to ask")
			return
		}
		asked[q.Topic] = true
		logger.Println("GOPOD_TOUR_LOOP " + tl.Asker + " asks " + to + " about " + q.Topic + ": " + q.Ask)
		if err := gopodOperatorLine(esn, gopodSpellNames(q.Ask), gopodVisitorHowPrefix+tl.Asker); err != nil {
			logger.Println("GOPOD_TOUR_LOOP " + err.Error())
		}
	}
	logger.Println("GOPOD_TOUR_LOOP the tour is done - every stop reached")
}

// gopodTourBuilt: the tour for this session, built from the playing field when the session starts
// (the chapters' topics in order, each with its card's own first ask).
var gopodTourBuilt struct {
	sync.Mutex
	stops []gopodGameQuestion
}

// gopodTourBuild: the tour from the chapters and their cards as they are now.
func gopodTourBuild() []gopodGameQuestion {
	first := map[string]gopodGameQuestion{}
	for _, q := range gopodBrobotsSettings.GameQuestions {
		if f, ok := first[q.Topic]; !ok || q.Point < f.Point {
			first[q.Topic] = q
		}
	}
	_, counts := gopodPackPointCounts()
	var stops []gopodGameQuestion
	for _, c := range gopodBrobotsSettings.Chapters.Chapters {
		for _, t := range c.Topics {
			if q, ok := first[t]; ok && counts[t] > 0 && strings.TrimSpace(q.Ask) != "" {
				stops = append(stops, q)
			}
		}
	}
	gopodTourBuilt.Lock()
	gopodTourBuilt.stops = stops
	gopodTourBuilt.Unlock()
	logger.Println("GOPOD_TOUR built from the playing field: " + strconv.Itoa(len(stops)) + " stops in " + strconv.Itoa(len(gopodBrobotsSettings.Chapters.Chapters)) + " chapters")
	return stops
}

// gopodTourLoopNext: the first stop of the session's tour not reached yet and not asked yet.
func gopodTourLoopNext(asked map[string]bool) (gopodGameQuestion, bool) {
	gopodTourBuilt.Lock()
	stops := gopodTourBuilt.stops
	gopodTourBuilt.Unlock()
	if len(stops) == 0 {
		stops = gopodTourBuild()
	}
	for _, q := range stops {
		if asked[q.Topic] {
			continue
		}
		gopodCoverage.Lock()
		reached := gopodCoverage.revealed[q.Topic] >= 1
		gopodCoverage.Unlock()
		if !reached {
			return q, true
		}
	}
	return gopodGameQuestion{}, false
}

// gopodTourLoopQuiet: waits until the chat has been quiet for wait - nothing going, nothing waiting,
// no run, the page played up to the last line - starting over on anything new; false on stop run.
func gopodTourLoopQuiet(wait time.Duration) bool {
	last, since := gopodFeedLastID(), time.Now()
	for {
		if gopodTourLoopStop.Load() {
			logger.Println("GOPOD_TOUR_LOOP stopped")
			return false
		}
		busy := gopodLineBusy.Load() || gopodTurnHolding() || gopodRunActive() || len(gopodLineJobs) > 0 || gopodRobotsBusy() ||
			gopodWarmGateClosed.Load() || (gopodPageHere() && gopodPagePlayedUpTo() < gopodFeedLastID())
		if id := gopodFeedLastID(); busy || id != last {
			last, since = id, time.Now()
		} else if time.Since(since) >= wait {
			return true
		}
		time.Sleep(300 * time.Millisecond)
	}
}

// gopodTourLoopRunDone: waits for the start run to begin (up to most) and then to end.
func gopodTourLoopRunDone(most time.Duration) {
	end := time.Now().Add(most)
	for !gopodRunActive() && time.Now().Before(end) && !gopodTourLoopStop.Load() {
		time.Sleep(300 * time.Millisecond)
	}
	for gopodRunActive() && !gopodTourLoopStop.Load() {
		time.Sleep(300 * time.Millisecond)
	}
}

// gopodTourLoopStopLine: "stop tour" (tour_loop.stop_words) ends only the tour loop; stop run ends it
// with everything else going.
func gopodTourLoopStopLine(esn, text, how string) bool {
	lower := strings.ToLower(strings.TrimSpace(text))
	tl := gopodBrobotsSettings.TourLoop
	for _, w := range tl.StopWords {
		if w = strings.ToLower(strings.TrimSpace(w)); w != "" && gopodHasWholeWords(lower, w) {
			gopodShowCommandLine(esn, text, how)
			if gopodTourLoopRunning.Load() {
				gopodTourLoopStop.Store(true)
				logger.Println("GOPOD_TOUR_LOOP stop: " + text)
			}
			if t := strings.TrimSpace(tl.StoppedText); t != "" {
				gopodSystemShowSay(t)
			}
			return true
		}
	}
	return false
}

// ## EOF
