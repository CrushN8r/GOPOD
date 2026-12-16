// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_self_section.go
package wirepod_ttr

import "strings"

// gopodSelfSectionFact: a question about the one asked ("who answers to you?", "your history") that
// names a part of a persona's cards - its heading's words all in the question - is answered from his
// own cards (his card, his job card, his group's README); a part he doesn't have yet, or one still
// "(to come)", is brain_chain.nothing_found_line. ok is false when it isn't such a question.
func gopodSelfSectionFact(self, question string) (string, bool) {
	bc := gopodBrobotsSettings.BrainChain
	if gopodIsIntro(question) || strings.TrimSpace(bc.SelfWords) == "" {
		return "", false
	}
	q := gopodSelfWords(question, "")
	about := false
	for _, w := range strings.Split(bc.SelfWords, ",") {
		about = about || q[strings.TrimSpace(strings.ToLower(w))]
	}
	if !about {
		return "", false
	}
	// the parts the personas' cards have, by heading: the one whose words are all asked, the most words
	best, bestN := "", 0
	for who := range gopodBrobotsSettings.HostPersonas {
		for heading := range gopodPersonaProfileSections(who) {
			hw := gopodSelfWords(heading, bc.SelfSkipWords)
			if len(hw) == 0 || len(hw) < bestN {
				continue
			}
			all := true
			for w := range hw {
				all = all && q[w]
			}
			if all && (len(hw) > bestN || heading < best) {
				best, bestN = heading, len(hw)
			}
		}
	}
	if best == "" {
		return "", false
	}
	if sec := gopodBrainCardSection(self, best, ""); sec != "" {
		return gopodBrainFlat(strings.Split(sec, "; ")...), true
	}
	return strings.TrimSpace(bc.NothingFoundLine), true
}

// gopodSelfWords: text's words, lower case, punctuation off, skip's words (a comma list) left out.
func gopodSelfWords(text, skip string) map[string]bool {
	drop := map[string]bool{}
	for _, w := range strings.Split(skip, ",") {
		drop[strings.TrimSpace(strings.ToLower(w))] = true
	}
	out := map[string]bool{}
	for _, w := range strings.Fields(strings.ToLower(text)) {
		w = strings.TrimSuffix(strings.Trim(w, ".,!?;:'\"()-"), "'s")
		if w != "" && !drop[w] {
			out[w] = true
		}
	}
	return out
}
