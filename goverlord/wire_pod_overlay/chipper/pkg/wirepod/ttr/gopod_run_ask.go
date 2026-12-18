package wirepod_ttr

// A run asks the operator one question before it starts (the wave call's line-up): the asker
// (KEYS by default - the system bubble's voice) says it, and the operator's next line, typed or
// said, is the answer - taken, not answered by anyone. No answer in time: "" (the run's default).

import (
	"strings"
	"sync"
	"time"

	"github.com/kercre123/wire-pod/chipper/pkg/logger"
)

var gopodRunAskState struct {
	sync.Mutex
	answer chan string
	as     string
}

// GopodRunAsk: as says text, then waits up to wait for the operator's next line.
func GopodRunAsk(as, text string, wait time.Duration) string {
	if strings.TrimSpace(as) == "" {
		as = gopodBrobotsSettings.SystemBubble.VoicePersona
	}
	ch := make(chan string, 1)
	gopodRunAskState.Lock()
	gopodRunAskState.answer, gopodRunAskState.as = ch, as
	gopodRunAskState.Unlock()
	defer func() {
		gopodRunAskState.Lock()
		if gopodRunAskState.answer == ch {
			gopodRunAskState.answer = nil
		}
		gopodRunAskState.Unlock()
	}()
	logger.Println("GOPOD_RUN_ASK " + as + ": " + text)
	gopodReporterSay(as, text, true, false)
	select {
	case a := <-ch:
		logger.Println("GOPOD_RUN_ASK answer: " + a)
		return a
	case <-time.After(wait):
		logger.Println("GOPOD_RUN_ASK no answer - the default")
		return ""
	}
}

// gopodRunAskAnswer: while a run is asking, the operator's line is its answer (shown as said to
// the asker); true = taken.
func gopodRunAskAnswer(text, how string) bool {
	gopodRunAskState.Lock()
	ch, as := gopodRunAskState.answer, gopodRunAskState.as
	gopodRunAskState.answer = nil
	gopodRunAskState.Unlock()
	if ch == nil {
		return false
	}
	text = strings.TrimSpace(text)
	if how != gopodVoiceCommandHow {
		gopodOperatorShow(as, text, how)
	}
	ch <- text
	return true
}

// ## EOF
