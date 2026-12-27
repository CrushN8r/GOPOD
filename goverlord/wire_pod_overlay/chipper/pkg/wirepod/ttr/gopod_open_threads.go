package wirepod_ttr

import (
	"strconv"
	"strings"
	"sync"
)

// Open threads: a question asked but not answered yet, in the brain as an OPEN line
// (brain_chain.open_stopped, open_which, at most open_max, the newest first):
//   - stopped: its turn was stopped before its answer was kept (system-stop-runs, a cleared turn) -
//     open until a later answer is on the same words, or the session ends.
//   - which: its answer was "which one?" (vague_asks) - open until the next answer: the next ask may
//     be its reply.

type gopodOpenThread struct {
	seq      int // the chat's records when it opened
	to       string
	question string
	why      string // stopped, which
}

var gopodOpen = struct {
	sync.Mutex
	asking map[int64]gopodOpenThread // turn -> the question being answered in it
	open   []gopodOpenThread
}{asking: map[int64]gopodOpenThread{}}

func gopodBrainRecCount() int {
	gopodBrainChain.Lock()
	defer gopodBrainChain.Unlock()
	return len(gopodBrainChain.recs)
}

// gopodAskingStart: to is answering question in this turn.
func gopodAskingStart(to, question string) {
	turn := gopodTurnNow.Load()
	if turn == 0 || strings.TrimSpace(question) == "" {
		return
	}
	gopodOpen.Lock()
	gopodOpen.asking[turn] = gopodOpenThread{to: to, question: strings.Join(strings.Fields(question), " ")}
	gopodOpen.Unlock()
}

// gopodAskingDone: the turn's answer is kept (gopodBrainAdd).
func gopodAskingDone(turn int64) {
	gopodOpen.Lock()
	delete(gopodOpen.asking, turn)
	gopodOpen.Unlock()
}

// gopodOpenStopped: the turn was stopped - its question, if its answer wasn't kept, stays open.
func gopodOpenStopped(turn int64) {
	n := gopodBrainRecCount()
	gopodOpen.Lock()
	defer gopodOpen.Unlock()
	if a, ok := gopodOpen.asking[turn]; ok {
		delete(gopodOpen.asking, turn)
		a.seq, a.why = n, "stopped"
		gopodOpen.open = append(gopodOpen.open, a)
	}
}

// gopodOpenWhich: to answered question with "which one?".
func gopodOpenWhich(to, question string) {
	n := gopodBrainRecCount()
	gopodOpen.Lock()
	gopodOpen.open = append(gopodOpen.open, gopodOpenThread{seq: n + 1, to: to, question: strings.Join(strings.Fields(question), " "), why: "which"}) // n+1: its own record, kept next
	gopodOpen.Unlock()
}

func gopodOpenReset() {
	gopodOpen.Lock()
	gopodOpen.asking = map[int64]gopodOpenThread{}
	gopodOpen.open = nil
	gopodOpen.Unlock()
}

// gopodOpenLines: the OPEN lines for this ask - the threads still open, the newest first, at most
// open_max; the one this ask repeats isn't shown.
func gopodOpenLines(question string) []string {
	bc := gopodBrobotsSettings.BrainChain
	recs := gopodBrainSnapshot()
	gopodOpen.Lock()
	var still []gopodOpenThread
	for _, o := range gopodOpen.open {
		closed := false
		for _, r := range recs {
			if r.Seq <= o.seq || r.Full == "" || r.Kind == gopodBrainPerformedKind {
				continue
			}
			if o.why == "which" || gopodRecalled(o.question, r.Question) {
				closed = true
				break
			}
		}
		if !closed {
			still = append(still, o)
		}
	}
	gopodOpen.open = still
	gopodOpen.Unlock()
	asked := strings.Join(strings.Fields(question), " ")
	max, _ := strconv.Atoi(strings.Trim(bc.OpenMax, "` "))
	var out []string
	for i := len(still) - 1; i >= 0 && (max <= 0 || len(out) < max); i-- {
		o := still[i]
		if strings.EqualFold(o.question, asked) {
			continue
		}
		line := bc.OpenStopped
		if o.why == "which" {
			line = bc.OpenWhich
		}
		if line = strings.TrimSpace(strings.NewReplacer("{asked}", bc.Asked, "{to}", o.to, "{question}", o.question).Replace(line)); line != "" {
			out = append(out, line)
		}
	}
	return out
}
