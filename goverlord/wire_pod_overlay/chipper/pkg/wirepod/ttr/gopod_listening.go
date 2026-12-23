// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_listening.go
package wirepod_ttr

import "github.com/kercre123/wire-pod/chipper/pkg/wirepod/speechrequest"

// When a robot decides you've finished talking (settings: listening), read fresh each time it
// listens - in Wire-Pod's 10 ms frames.
func init() {
	speechrequest.GopodListening = gopodListeningFrames
}

func gopodListeningFrames() (minSpeech, endSilence int) {
	l := gopodBrobotsSettings.Listening
	minSpeech, endSilence = 18, 23
	if l.MinSpeechSeconds > 0 {
		minSpeech = int(l.MinSpeechSeconds*100 + 0.5)
	}
	if l.EndSilenceSeconds > 0 {
		endSilence = int(l.EndSilenceSeconds*100 + 0.5)
	}
	return minSpeech, endSilence
}

// ## EOF
