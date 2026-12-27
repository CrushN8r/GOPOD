package wirepod_ttr

import (
	"strconv"
	"strings"
	"sync"
)

// The brain's chat history recall, three lines worked out once as the brain is built
// (brain_bubble 05 and 06), from the whole session's chat - the last recent_minutes first,
// nothing there, the whole session (deep_minutes):
//   - WHY: why this is asked - asked before (they want more, not the same), a follow-up (go
//     deeper), a topic (they want to know it), or just chatting.
//   - CHATTED ALREADY: did we chat about this already - yes, the newest line this ask calls up that
//     someone else answered, and what he said; or no.
//   - TO ADD: do I have anything to add - the next value point this ask gives me, in full; nothing
//     new when it was chatted and no point is left: riff on it.
//
// The prompt and the visible brain bubble show the same lines (brain_chain.why_*, chatted_*,
// to_add_*). A duo follow-up reads them too: points left, the next one in full; none, a riff.

type gopodBrainRecallLines struct {
	question string
	chatted  string
	toAdd    string
	why      string
}

var gopodBrainRecallKept sync.Map // persona -> gopodBrainRecallLines, for his bubble

// gopodBrainRecall: the lines for this ask (WHY, CHATTED ALREADY, TO ADD), from the lines it
// recalled; "" for a line with nothing to say (TO ADD on a fresh ask with no point).
func gopodBrainRecall(self, question string, recalled []gopodBrainRecord, followUp bool) (string, string, string) {
	bc := gopodBrobotsSettings.BrainChain
	chatted, said := bc.ChattedNo, false
	for i := len(recalled) - 1; i >= 0; i-- {
		if r := recalled[i]; r.Full != "" && r.Kind != gopodBrainPerformedKind && r.To != self {
			chatted = strings.NewReplacer("{to}", r.To, "{answer}", gopodBrainNoteTo(r.Full, bc.AnswerChars)).Replace(bc.ChattedYes)
			said = true
			break
		}
	}
	toAdd, topic := "", ""
	for _, esn := range []string{gopodBrobot1ESN, gopodBrobot2ESN} {
		if esn == "" || gopodBrobotName(esn) != self {
			continue
		}
		for _, given := range gopodGivenPoints(esn) {
			if t, n, total, ok := gopodGivenParts(given); ok {
				toAdd, topic = strings.NewReplacer("{n}", n, "{total}", total, "{topic}", t).Replace(bc.ToAddPoint), t
				break
			}
		}
	}
	if toAdd == "" && said {
		toAdd = bc.ToAddRiff
	}
	why := bc.WhyChat
	if before, ok := gopodBrainAskedBefore(question); ok {
		why = strings.NewReplacer("{seq}", strconv.Itoa(before.Seq), "{to}", before.To).Replace(bc.WhyAgain)
	} else if followUp && len(recalled) > 0 {
		why = strings.ReplaceAll(bc.WhyFollow, "{seq}", strconv.Itoa(recalled[len(recalled)-1].Seq))
	} else if topic != "" {
		why = strings.ReplaceAll(bc.WhyTopic, "{topic}", topic)
	}
	why, chatted, toAdd = strings.TrimSpace(why), strings.TrimSpace(chatted), strings.TrimSpace(toAdd)
	gopodBrainRecallKept.Store(self, gopodBrainRecallLines{question: question, chatted: chatted, toAdd: toAdd, why: why})
	return why, chatted, toAdd
}

// gopodGivenParts: a point given out ("what_gopod_is 2/3") - its topic, by its card's label, its
// number and how many the topic has.
func gopodGivenParts(given string) (topic, n, total string, ok bool) {
	i := strings.LastIndex(given, " ")
	if i < 0 {
		return "", "", "", false
	}
	name, nt := given[:i], strings.SplitN(given[i+1:], "/", 2)
	if len(nt) != 2 {
		return "", "", "", false
	}
	if _, err := strconv.Atoi(nt[0]); err != nil {
		return "", "", "", false
	}
	topic = strings.ReplaceAll(name, "_", " ")
	if t, found := gopodTopicFileByName(name); found && strings.TrimSpace(t.Label) != "" {
		topic = strings.TrimSpace(t.Label)
	}
	return topic, nt[0], nt[1], true
}

// gopodBrainRecallFor: the lines his brain was given for this question (CHATTED ALREADY, TO ADD,
// WHY), for his bubble; "" when his brain wasn't built for it.
func gopodBrainRecallFor(self, question string) (string, string, string) {
	v, ok := gopodBrainRecallKept.Load(self)
	if !ok {
		return "", "", ""
	}
	l := v.(gopodBrainRecallLines)
	if l.question != question {
		return "", "", ""
	}
	return l.chatted, l.toAdd, l.why
}

// gopodBrainRecallPair: the lines as the brain lists them (WHY, CHATTED ALREADY, TO ADD), a blank
// one left out.
func gopodBrainRecallPair(why, chatted, toAdd string) []string {
	var out []string
	for _, l := range []string{why, chatted, toAdd} {
		if l != "" {
			out = append(out, l)
		}
	}
	return out
}
