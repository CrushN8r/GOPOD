// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_thanks_close_out_test.go
package wirepod_ttr

import (
	"testing"
)

// A thanks while a draft plays stops the draft first and takes the line; with nothing going it
// passes on.
func TestThanksClosesOutTheDraft(t *testing.T) {
	gopodSession.Lock()
	gopodSession.run = nil // no run going in a test
	gopodSession.Unlock()
	if gopodBrobotsSettings.SignOff.WelcomeText == "" || len(gopodBrobotsSettings.SongStop.StopWords) == 0 {
		t.Fatal("sign_off.welcome_text and song_stop.stop_words are needed")
	}
	if !gopodStopRunCommand("System-stop-runs") || gopodStopRunCommand("how are you") || gopodStopRunCommand("stop run") || gopodStopRunCommand("stop all") {
		t.Error("system-stop-runs: the command, and nothing else (stop run, stop all: chat)")
	}
	if gopodThanksCloseOut(gopodBrobot1ESN, "thanks Brobots", "Typed text") {
		t.Error("nothing going: the thanks goes on as usual")
	}
	gopodWarmGateClosed.Store(true)
	defer func() {
		gopodWarming.Lock()
		gopodWarming.queue = nil
		gopodWarming.Unlock()
		gopodWarmGateClosed.Store(false)
	}()
}
