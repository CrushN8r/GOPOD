// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_vague_ask.go
package wirepod_ttr

import (
	"strconv"
	"strings"
	"unicode"
)

// gopodVagueAsk: the wide sweep's first pass - an ask no card takes (none passes the bar, none of its
// own words, not a card's own ask) whose words still touch vague_asks.min_matches cards or more, or
// (vague_asks.on_tie) one the look-up finds two or more subjects tied first for; the line that asks
// which one (vague_asks.line), "" when the ask is clear enough to answer.
func gopodVagueAsk(message string) string {
	vs := gopodBrobotsSettings.VagueAsks
	if vs.MinMatches <= 0 || strings.TrimSpace(vs.Line) == "" || !gopodBrobotsSettings.Lightning.On {
		return ""
	}
	if gopodGameQuestionTopic(strings.ToLower(message)) != "" {
		return "" // a card's own ask
	}
	for _, w := range strings.FieldsFunc(strings.ToLower(message), func(r rune) bool { return !unicode.IsLetter(r) && r != '\'' }) {
		if gopodContains(vs.SelfWords, w) {
			return "" // about the persona itself - who am I comes first, not a menu
		}
	}
	if len(gopodLookup(message)) > 0 {
		if tied := gopodLookupTieLabels(message); vs.OnTie && len(tied) >= 2 {
			if vs.MaxNamed > 0 && len(tied) > vs.MaxNamed {
				tied = tied[:vs.MaxNamed]
			}
			return strings.NewReplacer("{n}", strconv.Itoa(len(tied)), "{labels}", strings.Join(tied, ", ")).Replace(vs.Line)
		}
		return "" // the look-up has its card
	}
	registry := gopodTopicRegistry()
	if len(gopodLightningRank(message, registry, false)) > 0 {
		return "" // a card takes it
	}
	all := gopodLightningRank(message, registry, true)
	if len(all) < vs.MinMatches {
		return ""
	}
	var labels []string
	for _, t := range all {
		if t.trig {
			return ""
		}
		if l := strings.TrimSpace(t.label); l != "" && len(labels) < vs.MaxNamed && !gopodContains(labels, l) {
			labels = append(labels, l)
		}
	}
	return strings.NewReplacer("{n}", strconv.Itoa(len(all)), "{labels}", strings.Join(labels, ", ")).Replace(vs.Line)
}

// gopodLookupTieLabels: the titles of the cards tied first for the ask, when they're different subjects -
// none when one card leads, or when two of them share a word besides the ask's (one subject on two cards:
// no choice to offer, the first answers).
func gopodLookupTieLabels(message string) []string {
	hits := gopodLookupRank(message)
	if len(hits) < 2 || hits[1].score != hits[0].score {
		return nil
	}
	asked := map[string]bool{}
	for _, t := range gopodLookupTokens(message) {
		asked[t] = true
	}
	var out []string
	seen := map[string]bool{}
	said := map[string]bool{} // the tied cards' other words: one shared is one subject - no choice to offer
	for _, h := range hits {
		if h.score != hits[0].score {
			break
		}
		own := map[string]bool{}
		for _, w := range h.card.Words {
			for _, t := range gopodLookupTokens(w) {
				if !asked[t] && !gopodLookupLittle[t] && len(t) >= 3 {
					own[t] = true
				}
			}
		}
		label := gopodLookupName(h.card.Path)
		if len(h.card.Headings) > 0 {
			label = h.card.Headings[0]
		}
		for _, t := range gopodLookupTokens(label) {
			if len(t) >= 3 && !gopodLookupLittle[t] {
				own[t] = true // a title's words too: two titles sharing one are one subject
			}
		}
		for t := range own {
			if said[t] {
				return nil
			}
		}
		for t := range own {
			said[t] = true
		}
		if key := strings.ToLower(strings.TrimSpace(label)); key != "" && !seen[key] {
			seen[key] = true
			out = append(out, strings.TrimSpace(label))
		}
	}
	return out
}

// ## EOF
