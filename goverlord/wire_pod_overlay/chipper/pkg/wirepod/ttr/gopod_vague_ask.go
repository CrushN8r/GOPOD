// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_vague_ask.go
package wirepod_ttr

import (
	"strconv"
	"strings"
	"unicode"
)

// gopodVagueAsk: the wide sweep's first pass - an ask no card takes (none passes the bar, none of its
// own words, not a card's own ask) whose words still touch vague_asks.min_matches cards or more; the
// line that asks which one (vague_asks.line), "" when the ask is clear enough to answer.
func gopodVagueAsk(message string) string {
	vs := gopodBrobotsSettings.VagueAsks
	if vs.MinMatches <= 0 || strings.TrimSpace(vs.Line) == "" || !gopodBrobotsSettings.Lightning.On {
		return ""
	}
	if gopodGameQuestionTopic(strings.ToLower(message)) != "" || len(gopodLookup(message)) > 0 {
		return "" // a card's own ask, or the look-up has its card
	}
	for _, w := range strings.FieldsFunc(strings.ToLower(message), func(r rune) bool { return !unicode.IsLetter(r) && r != '\'' }) {
		if gopodContains(vs.SelfWords, w) {
			return "" // about the persona itself - who am I comes first, not a menu
		}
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

// ## EOF
