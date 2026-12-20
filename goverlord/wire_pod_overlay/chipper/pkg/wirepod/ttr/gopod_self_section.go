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
	if gopodAsksSelf(self, question) {
		return strings.TrimSpace(gopodSelfFact(self) + " " + gopodBrainLastSaid(question)), true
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

// gopodAsksSelf: the line asks the one it's sent to about himself - his name, his job
// (brain_chain.self_asks, whole phrases). The Brobots have their own card for it (02_who_we_are.md).
func gopodAsksSelf(self, question string) bool {
	return !gopodIsBrobotBody(self) && gopodPersonaProfileFile(self) != "" && !gopodIsIntro(question) &&
		(gopodAsksAny(question, gopodBrobotsSettings.BrainChain.SelfAsks) || gopodAsksToAdd(question) && !gopodAddAskTopic(question))
}

// gopodAsksToAdd: the line asks for his own take on what was just said (brain_chain.add_asks,
// whole phrases): the last answer in the chat goes in with it (gopodBrainLastSaid).
func gopodAsksToAdd(question string) bool {
	return gopodAsksAny(question, gopodBrobotsSettings.BrainChain.AddAsks)
}

// gopodAddAskTopic: past its add_asks phrase the line names a topic of its own ("what do you think
// about bingo?") - that topic's card answers; a persona's name isn't a topic.
func gopodAddAskTopic(question string) bool {
	q := " " + strings.Join(strings.Fields(gopodLookupWordRE.ReplaceAllString(strings.ToLower(question), " ")), " ") + " "
	for _, w := range strings.Split(gopodBrobotsSettings.BrainChain.AddAsks, ",") {
		if w = strings.Join(strings.Fields(gopodLookupWordRE.ReplaceAllString(strings.ToLower(w), " ")), " "); w != "" {
			q = strings.ReplaceAll(q, " "+w+" ", " ")
		}
	}
	for _, c := range gopodLookup(strings.TrimSpace(q)) {
		if !gopodIsPersonaCard(c.Path) {
			return true
		}
	}
	return false
}

// gopodSelfFact: who he is and what he does, from his own card and his job card - [name | nickname]
// [job title] [duties] [who he works with].
func gopodSelfFact(self string) string {
	parts := []string{
		gopodBrainFlat(gopodBrainCardPart(self, "My name"), gopodBrainCardPart(self, "My informal name (nickname)")),
		gopodBrainFlat(gopodBrainCardPart(self, "My job title")),
		gopodBrainFlat(strings.Split(gopodBrainCardSection(self, "Duties", ""), "; ")...),
		gopodBrainFlat(strings.Split(gopodBrainCardSection(self, "Who works with me", ""), "; ")...),
	}
	return strings.Join(strings.Fields(strings.Join(parts, " ")), " ")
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
