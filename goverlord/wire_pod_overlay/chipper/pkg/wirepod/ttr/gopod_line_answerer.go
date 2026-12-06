// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_line_answerer.go
package wirepod_ttr

import (
	"strings"
	"sync"
)

// Who a line is for, from its bubble to its answer. Four separate personas - Brobot 1, Brobot 2,
// DOC, PIP - and two robot bodies they speak from. A line to a body is for one persona on him:
// decided once, when the line's bubble is made (gopodLineAddressee - the bubble's to_as), handed
// with the line to his answer (gopodAskAs), and answering from him only while that answer lasts
// (gopodAnswerAs). Nothing is kept per body between lines.

// gopodLineAddressee: the persona a line to this body is for - the one asked for (a key's persona;
// "" for none), else the persona he hosts when the line names it ("DOC, ..."), else the body
// himself (Brobot 1 or 2, the default persona).
func gopodLineAddressee(esn, asked, text string) string {
	if asked = strings.TrimSpace(asked); asked != "" {
		return asked
	}
	body := gopodBrobotName(esn)
	if hosted := gopodHostedPersona(body); hosted != "" && gopodAnyNamed(text) == hosted {
		return hosted
	}
	return body
}

// gopodLineAs: a line handed to a body's answer with the persona it's for (gopodAskAs), taken as
// his answer starts (gopodLineTake).
var gopodLineAs sync.Map // esn + "\x00" + line -> persona

func gopodLineKey(esn, text string) string { return esn + "\x00" + strings.TrimSpace(text) }

// gopodAskAs: the line to this body's answer, for the persona as ("" = by the line's words).
func gopodAskAs(esn, as, text string) (string, error) {
	gopodLineAs.Store(gopodLineKey(esn, text), gopodLineAddressee(esn, as, text))
	return StreamingKGSim(nil, esn, text, false)
}

// gopodLineTake: the persona this answer is for - the one its line was handed with, else by the
// line's words (a line the robot heard himself).
func gopodLineTake(esn, text string) string {
	if v, ok := gopodLineAs.LoadAndDelete(gopodLineKey(esn, text)); ok {
		return v.(string)
	}
	return gopodLineAddressee(esn, "", text)
}

// gopodAnswering: the persona answering from each body, one entry per answer going (the last one
// answers); an answer's entry goes when it ends, whatever order they end in.
var gopodAnswering = struct {
	sync.Mutex
	on   map[string][]gopodAnswerEntry
	next int
}{on: map[string][]gopodAnswerEntry{}}

type gopodAnswerEntry struct {
	id int
	as string
}

// gopodAnswerAs: as answers from this body until the returned func is called.
func gopodAnswerAs(esn, as string) func() {
	gopodAnswering.Lock()
	gopodAnswering.next++
	id := gopodAnswering.next
	gopodAnswering.on[esn] = append(gopodAnswering.on[esn], gopodAnswerEntry{id, as})
	gopodAnswering.Unlock()
	return func() {
		gopodAnswering.Lock()
		defer gopodAnswering.Unlock()
		list := gopodAnswering.on[esn]
		for i, e := range list {
			if e.id == id {
				list = append(list[:i:i], list[i+1:]...)
				break
			}
		}
		if len(list) == 0 {
			delete(gopodAnswering.on, esn)
		} else {
			gopodAnswering.on[esn] = list
		}
	}
}

// gopodAnsweringOn: the persona answering from this body now ("" = no answer going: he's himself).
func gopodAnsweringOn(esn string) string {
	gopodAnswering.Lock()
	defer gopodAnswering.Unlock()
	if list := gopodAnswering.on[esn]; len(list) > 0 {
		return list[len(list)-1].as
	}
	return ""
}

// ## EOF
