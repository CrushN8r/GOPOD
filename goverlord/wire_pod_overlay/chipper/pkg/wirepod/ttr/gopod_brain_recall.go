package wirepod_ttr

import (
	"strconv"
	"strings"
	"sync"
)

// The brain's chat history recall, two lines worked out once as the brain is built
// (brain_bubble 05 and 06):
//   - CHATTED ALREADY: did we chat about this already - yes, the newest line this ask calls up that
//     someone else answered, and what he said; or no.
//   - TO ADD: do I have anything to add - the next value point this ask gives me, in full; nothing
//     new when it was chatted and no point is left: riff on it.
//
// The prompt and the visible brain bubble show the same two lines (brain_chain.chatted_*,
// to_add_*). A duo follow-up reads them too: points left, the next one in full; none, a riff.

type gopodBrainRecallLines struct {
	question string
	chatted  string
	toAdd    string
}

var gopodBrainRecallKept sync.Map // persona -> gopodBrainRecallLines, for his bubble

// gopodBrainRecall: the two lines for this ask, from the lines it recalled; "" for a line with
// nothing to say (TO ADD on a fresh ask with no point).
func gopodBrainRecall(self, question string, recalled []gopodBrainRecord) (string, string) {
	bc := gopodBrobotsSettings.BrainChain
	chatted, said := bc.ChattedNo, false
	for i := len(recalled) - 1; i >= 0; i-- {
		if r := recalled[i]; r.Full != "" && r.Kind != gopodBrainPerformedKind && r.To != self {
			chatted = strings.NewReplacer("{to}", r.To, "{answer}", gopodBrainNoteTo(r.Full, bc.AnswerChars)).Replace(bc.ChattedYes)
			said = true
			break
		}
	}
	toAdd := ""
	for _, esn := range []string{gopodBrobot1ESN, gopodBrobot2ESN} {
		if esn == "" || gopodBrobotName(esn) != self {
			continue
		}
		for _, given := range gopodGivenPoints(esn) {
			if line := gopodToAddPoint(given); line != "" {
				toAdd = line
				break
			}
		}
	}
	if toAdd == "" && said {
		toAdd = bc.ToAddRiff
	}
	chatted, toAdd = strings.TrimSpace(chatted), strings.TrimSpace(toAdd)
	gopodBrainRecallKept.Store(self, gopodBrainRecallLines{question: question, chatted: chatted, toAdd: toAdd})
	return chatted, toAdd
}

// gopodToAddPoint: TO ADD for a point given out ("what_gopod_is 2/3"), named by its card's label.
func gopodToAddPoint(given string) string {
	i := strings.LastIndex(given, " ")
	if i < 0 {
		return ""
	}
	name, nt := given[:i], strings.SplitN(given[i+1:], "/", 2)
	if len(nt) != 2 {
		return ""
	}
	if _, err := strconv.Atoi(nt[0]); err != nil {
		return ""
	}
	topic := strings.ReplaceAll(name, "_", " ")
	if t, ok := gopodTopicFileByName(name); ok && strings.TrimSpace(t.Label) != "" {
		topic = strings.TrimSpace(t.Label)
	}
	return strings.NewReplacer("{n}", nt[0], "{total}", nt[1], "{topic}", topic).Replace(gopodBrobotsSettings.BrainChain.ToAddPoint)
}

// gopodBrainRecallFor: the two lines his brain was given for this question, for his bubble; ""
// when his brain wasn't built for it.
func gopodBrainRecallFor(self, question string) (string, string) {
	v, ok := gopodBrainRecallKept.Load(self)
	if !ok {
		return "", ""
	}
	l := v.(gopodBrainRecallLines)
	if l.question != question {
		return "", ""
	}
	return l.chatted, l.toAdd
}

// gopodBrainRecallPair: the two lines as the brain lists them, a blank one left out.
func gopodBrainRecallPair(chatted, toAdd string) []string {
	var out []string
	for _, l := range []string{chatted, toAdd} {
		if l != "" {
			out = append(out, l)
		}
	}
	return out
}
