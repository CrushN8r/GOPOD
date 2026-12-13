// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_brother_repeat.go
package wirepod_ttr

import (
	"regexp"
	"strings"
	"sync"
)

var gopodBrotherWords = struct {
	sync.Mutex
	last map[string]string
	ask  map[string]string // the ask each one's newest reply answered
}{last: map[string]string{}, ask: map[string]string{}}

// gopodRememberOwnAsk keeps the ask this Brobot's newest reply answers.
func gopodRememberOwnAsk(esn, ask string) {
	gopodBrotherWords.Lock()
	gopodBrotherWords.ask[esn] = ask
	gopodBrotherWords.Unlock()
}

// gopodBrotherAnsweredSame: his brother's newest reply answered this same ask - his words are
// already in the chat, so this one says something of his own.
func gopodBrotherAnsweredSame(esn, ask string) (string, bool) {
	gopodBrotherWords.Lock()
	defer gopodBrotherWords.Unlock()
	b := gopodBrotherOf(esn)
	prev, ok := gopodBrotherWords.ask[b]
	if !ok || !gopodSameQuestion(gopodAddressWords(prev), gopodAddressWords(ask)) {
		return "", false
	}
	return gopodBrotherWords.last[b], true
}

// gopodRememberOwnWords keeps this Brobot's own words of his newest reply.
func gopodRememberOwnWords(esn, reply string) {
	gopodBrotherWords.Lock()
	gopodBrotherWords.last[esn] = reply
	gopodBrotherWords.Unlock()
}

// gopodBrotherLastWords: what a follow-up's brother said in his newest reply (his own words).
func gopodBrotherLastWords(esn string) string {
	if !gopodIsFollowingUp(esn) {
		return ""
	}
	gopodBrotherWords.Lock()
	defer gopodBrotherWords.Unlock()
	return strings.TrimSpace(strings.Join(strings.Fields(gopodBrotherWords.last[gopodBrotherOf(esn)]), " "))
}

// gopodBrotherSaid: a follow-up's brother ended his newest reply with this line.
func gopodBrotherSaid(esn, line string) bool {
	if !gopodIsFollowingUp(esn) {
		return false
	}
	gopodBrotherWords.Lock()
	last := gopodBrotherWords.last[gopodBrotherOf(esn)]
	gopodBrotherWords.Unlock()
	norm := func(s string) string { return strings.ToLower(strings.Join(strings.Fields(s), " ")) }
	return line != "" && strings.Contains(norm(last), norm(line))
}

func gopodBrotherOf(esn string) string {
	switch esn {
	case gopodBrobot1ESN:
		return gopodBrobot2ESN
	case gopodBrobot2ESN:
		return gopodBrobot1ESN
	}
	return ""
}

// gopodRepeatPlainWord: a word that carries no meaning of its own (brother_repeat.plain_words).
func gopodRepeatPlainWord(w string) bool {
	for _, p := range gopodBrobotsSettings.BrotherRepeat.PlainWords {
		if strings.EqualFold(p, w) {
			return true
		}
	}
	return false
}

// gopodDropBrotherRepeat: the follow-up's reply with every sentence that only repeats his brother's
// reply taken out (paragraphs kept).
func gopodDropBrotherRepeat(reply, brother string) string {
	said := map[string]bool{}
	for _, w := range gopodHighlightWords(brother) {
		said[w.word] = true
		said[strings.TrimSuffix(w.word, "s")] = true
	}
	if len(said) == 0 {
		return reply
	}
	out := gopodEchoSentenceRe.ReplaceAllStringFunc(reply, func(sentence string) string {
		meaning := 0
		for _, w := range gopodHighlightWords(sentence) {
			if gopodRepeatPlainWord(w.word) {
				continue
			}
			meaning++
			if !said[w.word] && !said[strings.TrimSuffix(w.word, "s")] {
				return sentence // something new
			}
		}
		if meaning < 2 {
			return sentence // too short to call a repeat ("Bro!")
		}
		return ""
	})
	out = regexp.MustCompile(`[ \t]{2,}`).ReplaceAllString(out, " ")
	out = regexp.MustCompile(`[ \t]*\n[ \t]*`).ReplaceAllString(out, "\n")
	return strings.TrimSpace(regexp.MustCompile(`\n{2,}`).ReplaceAllString(out, "\n"))
}

// gopodDropSelfAddress: a reply that opens by calling its own speaker ("Brobot 1, Ron built us"
// said by Brobot 1) starts at its words instead.
func gopodDropSelfAddress(esn, reply string) string {
	self := gopodBrobotName(esn)
	if self == "" {
		return reply
	}
	t := strings.TrimSpace(reply)
	for _, sep := range []string{", ", "! ", ": "} {
		if rest, ok := strings.CutPrefix(t, self+sep); ok && strings.TrimSpace(rest) != "" {
			return strings.TrimSpace(rest)
		}
	}
	return reply
}

// gopodDropCopiedSentences: a sentence (6+ words) that is word for word in either Brobot's newest
// reply goes - an answer never repeats the last turn.
func gopodDropCopiedSentences(esn, reply string) string {
	gopodBrotherWords.Lock()
	prev := gopodBrotherWords.last[esn] + "\n" + gopodBrotherWords.last[gopodBrotherOf(esn)]
	gopodBrotherWords.Unlock()
	norm := func(s string) string {
		var ws []string
		for _, w := range gopodHighlightWords(s) {
			ws = append(ws, w.word)
		}
		return strings.Join(ws, " ")
	}
	said := map[string]bool{}
	for _, s := range gopodEchoSentenceRe.FindAllString(prev, -1) {
		if n := norm(s); len(strings.Fields(n)) >= 6 {
			said[n] = true
		}
	}
	if len(said) == 0 {
		return reply
	}
	out := gopodEchoSentenceRe.ReplaceAllStringFunc(reply, func(sentence string) string {
		if said[norm(sentence)] {
			return ""
		}
		return sentence
	})
	if len(gopodHighlightWords(out)) < gopodBrobotsSettings.SharedChat.RepeatKeepWords {
		return reply // too little of his own left: his reply stands
	}
	return strings.TrimSpace(regexp.MustCompile(`[ \t]{2,}`).ReplaceAllString(out, " "))
}

// ## EOF
