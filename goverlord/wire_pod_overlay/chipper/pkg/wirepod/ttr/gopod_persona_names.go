package wirepod_ttr

import (
	"regexp"
	"strings"
)

// A persona's name lives on its persona card only (game_rules/persona-names.md); everywhere else
// points at it, numpad key then short ID - {KP9 CAMEO} is its name, {KP9 CAMEO.nickname} its
// nickname (also .job, .call); an ID may have spaces ({KP3 GIT REPO}) - filled fresh from the card when it's read or said.
var gopodPersonaPointerRE = regexp.MustCompile(`\{(KP[0-9])\s+([A-Za-z0-9_-]+(?: [A-Za-z0-9_-]+)*)(?:\.(name|nickname|job|call))?\}`)

// gopodPersonaPointerKeyOK: key is on who's card ("- key: KP9").
func gopodPersonaPointerKeyOK(key, who string) bool {
	keys, _ := gopodNumpadCardKeys(who)
	for _, k := range keys {
		if k.Key == key {
			return true
		}
	}
	return false
}

// gopodPersonaPointerKeyCheck: the key check, wired at init - the settings fill pointers while they
// load, before the cards' keys can be read through them (then a pointer fills unchecked; the test
// TestPersonaPointersResolve checks every pointer's key).
var gopodPersonaPointerKeyCheck func(key, who string) bool

func init() { gopodPersonaPointerKeyCheck = gopodPersonaPointerKeyOK }

// gopodPersonaPointersFill: every pointer in text filled from hps; one whose key isn't on that
// persona's card, or an unknown persona, stays as written (TestPersonaPointersResolve finds it).
func gopodPersonaPointersFill(text string, hps map[string]gopodHostPersona) string {
	if !strings.Contains(text, "{KP") {
		return text
	}
	return gopodPersonaPointerRE.ReplaceAllStringFunc(text, func(m string) string {
		p := gopodPersonaPointerRE.FindStringSubmatch(m)
		o, ok := hps[p[2]]
		if !ok || gopodPersonaPointerKeyCheck != nil && !gopodPersonaPointerKeyCheck(p[1], p[2]) {
			return m
		}
		switch p[3] {
		case "nickname":
			return o.Nickname
		case "job":
			return o.JobName
		case "call":
			if o.CallName != "" {
				return o.CallName
			}
		}
		return o.Name
	})
}
