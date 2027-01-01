// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_any_persona.go
package wirepod_ttr

import (
	"path/filepath"
	"regexp"

	"github.com/kercre123/wire-pod/chipper/pkg/logger"
	"sort"
	"strings"
)

// gopodNumpadAnyKey: the "." key (both layouts' NumpadDecimal).
const gopodNumpadAnyKey = "KPdot"

// gopodTypedAny: the "." key's target - any persona.
const gopodTypedAny = "any"

// gopodLeadWordsRE: addressing.lead_words, the words that may lead a call ("so hey <name>, ..."), as
// one regexp group - the longest first; a group that matches nothing when there are none.
func gopodLeadWordsRE() string {
	var alts []string
	for _, w := range gopodBrobotsSettings.Addressing.LeadWords {
		if w = strings.TrimSpace(w); w != "" {
			alts = append(alts, regexp.QuoteMeta(w))
		}
	}
	if len(alts) == 0 {
		return `[^\s\S]`
	}
	sort.SliceStable(alts, func(i, j int) bool { return len(alts[i]) > len(alts[j]) })
	return "(?:" + strings.Join(alts, "|") + ")"
}

// gopodDropCallName: text without its call to who at the start or the end ("Hey DOC, ...",
// "..., PIP?") - the name a line calls a persona by isn't what the line is about.
func gopodDropCallName(who, text string) string {
	hp, ok := gopodBrobotsSettings.HostPersonas[who]
	if !ok {
		return text
	}
	var alts []string
	for _, n := range []string{who, hp.Name, hp.Nickname, hp.CallName} {
		if n = strings.TrimSpace(n); n != "" {
			alts = append(alts, regexp.QuoteMeta(n))
		}
	}
	if len(alts) == 0 {
		return text
	}
	sort.SliceStable(alts, func(i, j int) bool { return len(alts[i]) > len(alts[j]) })
	names := "(?:" + strings.Join(alts, "|") + ")"
	lead := regexp.MustCompile(`(?i)^\s*(?:\b` + gopodLeadWordsRE() + `\s*,?\s+)*` + names + `(?:\s*[,!:.?-]+\s*|\s+|$)`)
	trail := regexp.MustCompile(`(?i)\s*,\s*` + names + `\s*([?!.]*)\s*$`)
	return strings.TrimSpace(trail.ReplaceAllString(lead.ReplaceAllString(text, ""), "$1"))
}

// gopodAnyNamed: the persona a line names (its key in host_personas), "" for none - the longest
// name said first, whole words.
func gopodAnyNamed(text string) string {
	q := " " + strings.Join(gopodLookupTokens(text), " ") + " "
	type name struct{ who, words string }
	var names []name
	for who, hp := range gopodBrobotsSettings.HostPersonas {
		for _, n := range []string{who, hp.Name, hp.Nickname, hp.CallName} {
			if n = strings.TrimSpace(n); n != "" {
				names = append(names, name{who, strings.Join(gopodLookupTokens(n), " ")})
			}
		}
	}
	sort.SliceStable(names, func(i, j int) bool { return len(names[i].words) > len(names[j].words) })
	for _, n := range names {
		if n.words != "" && strings.Contains(q, " "+n.words+" ") {
			return n.who
		}
	}
	return ""
}

// gopodAnyOwner: who owns the topic a line asks about - the first of the look-up's cards that has
// an owner.
func gopodAnyOwner(text string) string {
	for _, c := range gopodLookup(text) {
		if o := gopodCardOwner(c); o != "" {
			return o
		}
	}
	return ""
}

// gopodCardOwner: a card's owner - its "owner" head line, else the persona whose card it is, else
// the system's (the scrolls, the system cards), else "".
func gopodCardOwner(c gopodLookupCard) string {
	if c.Owner != "" {
		if o := gopodAnyNamed(c.Owner); o != "" {
			return o
		}
	}
	folder := gopodBrobotsSettings.PersonaProfiles.Folder
	for who := range gopodBrobotsSettings.HostPersonas {
		if f := gopodPersonaProfileFileIn(folder, who); f != "" && filepath.Clean(f) == filepath.Clean(c.Path) {
			return who
		}
	}
	if strings.Contains(c.Path, "/"+gopodScripturesDir+"/") || gopodInFolderHolding(c.Path, "system") {
		return gopodBrobotsSettings.SystemBubble.VoicePersona
	}
	return ""
}

// gopodAnyTarget: a persona's line target - a Brobot himself (his body), DOC or PIP
// (their body), any other persona its own voice.
func gopodAnyTarget(who string) string {
	if gopodIsBrobotBody(who) {
		return gopodHimselfMark + gopodBrobotESN(who)
	}
	if esn := gopodPersonaBodyESN(who); esn != "" {
		return esn
	}
	return gopodPersonaMark + who
}

// gopodAnyPersonaLine: a line on "." - to whoever it names, or to the topic's owner.
func gopodAnyPersonaLine(text, how string) error {
	return gopodAnyPersonaLineNamed(gopodAnyNamed(text), text, how)
}

// gopodAnyPersonaLineNamed: a line to named (the one it names, or KEYS when Goverlord hands it
// down) - he says whose job it is, and the owner answers.
func gopodAnyPersonaLineNamed(named, text, how string) error {
	ap := gopodBrobotsSettings.NumpadPTT.Any
	owner := gopodAnyOwner(text)
	logger.Println("GOPOD_PICK any persona: named=" + named + " owner=" + owner + " for: " + text)
	if named != "" && gopodAsksSelf(named, text) {
		owner = named // asked about himself: his own to answer
	}
	who := named
	if who == "" {
		who = owner
		if who == "" {
			who = strings.TrimSpace(ap.DefaultOwner)
		}
	} else if owner != "" && owner != named && strings.TrimSpace(ap.RedirectText) != "" {
		line := strings.ReplaceAll(ap.RedirectText, "{owner}", gopodRoleName(owner))
		gopodAnySay(named, line)
		who = owner
	}
	if who == "" {
		who = gopodBrobotsSettings.SystemBubble.VoicePersona
	}
	return gopodKeyLine(gopodAnyTarget(who), text, how)
}

// gopodAnySay: who says one line - a Brobot's or DOC's/PIP's on his body, a voice persona's in its
// voice.
func gopodAnySay(who, line string) {
	if gopodIsBrobotBody(who) {
		gopodBodySay(who, line)
		return
	}
	if hp := gopodBrobotsSettings.HostPersonas[who]; hp.Body != "" {
		gopodRecordSay(hp.Body, line)
		return
	}
	gopodReporterSay(who, line, true, true)
}

// ## EOF
