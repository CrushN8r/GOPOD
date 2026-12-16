// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_job_route.go
package wirepod_ttr

import (
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"github.com/kercre123/wire-pod/chipper/pkg/logger"
)

var gopodJobRouteState = struct {
	sync.Mutex
	strikes     map[string]int    // persona|owner -> lines asked outside his job
	note        map[string]string // persona -> his ROUTE line for the answer he's making
	welcome     map[string]bool   // the rep -> his next look-up is README.md's welcome
	welcomeLine map[string]bool   // the rep -> his next answer opens with route_welcome_line
}{strikes: map[string]int{}, note: map[string]string{}, welcome: map[string]bool{}, welcomeLine: map[string]bool{}}

// gopodJobRoute: who answers a line sent to host - host himself (his ROUTE line set for it), or the
// GOPOD rep on the third strike.
func gopodJobRoute(host, text string) string {
	bc := gopodBrobotsSettings.BrainChain
	gopodJobRouteState.Lock()
	delete(gopodJobRouteState.note, gopodCallName(host))
	gopodJobRouteState.Unlock()
	rep := gopodAnyNamed(bc.RouteRep)
	if rep == "" || host == rep || gopodIsBrobotBody(host) || host == gopodGoverlordHost ||
		gopodCommCheckRunning.Load() || gopodIsIntro(text) || gopodIsThanks(text) {
		return host
	}
	if gopodExperienceAsked(text) != nil {
		logger.Println("GOPOD_JOB_ROUTE " + host + ": a run's experience - over to " + rep + " for: " + text)
		if line := strings.TrimSpace(strings.ReplaceAll(gopodPersonaFill(host, bc.RouteHandoff), "{rep}", gopodRoleName(rep))); line != "" {
			gopodAnySay(host, line)
		}
		return rep
	}
	if gopodAsksContact(text) || gopodOwnJob(host, text) {
		return host
	}
	owner := gopodAnyOwner(text)
	if cards := gopodLookup(text); owner == "" && len(cards) > 0 {
		// the game's cards - the chapters, what GOPOD is - are the GOPOD reps' job, even with a rule
		// card beside them; only the company's own cards (its people, rules, system) stay with the one
		// asked
		company, inGame := false, false
		for _, c := range cards {
			if gopodInFolderHolding(c.Path, "game") {
				inGame = true
			} else if gopodInFolderHolding(c.Path, "company") || gopodIsPersonaCard(c.Path) {
				company = true
			}
		}
		if inGame || !company {
			owner = rep
		}
	}
	// KEYS, the supreme Gomad, carries every job under him and answers it himself; the other Gomads
	// may know, but the game is the Gominions' to answer - they send it to the GOPOD rep
	if owner == "" || owner == host || (host == gopodBrobotsSettings.SystemBubble.VoicePersona && gopodChainBelow(host)[owner]) {
		return host
	}

	fill := func(t string) string {
		return strings.TrimSpace(strings.NewReplacer("{owner}", gopodRoleName(owner), "{rep}", gopodRoleName(rep)).Replace(gopodPersonaFill(host, t)))
	}
	key := host + "|" + owner
	gopodJobRouteState.Lock()
	gopodJobRouteState.strikes[key]++
	n := gopodJobRouteState.strikes[key]
	switch n {
	case 1:
		gopodJobRouteState.note[gopodCallName(host)] = fill(bc.RouteOther)
	case 2:
		gopodJobRouteState.note[gopodCallName(host)] = fill(bc.RouteAgain)
	default:
		delete(gopodJobRouteState.strikes, key)
		gopodJobRouteState.welcome[gopodCallName(rep)] = true
		gopodJobRouteState.welcomeLine[gopodCallName(rep)] = true
	}
	gopodJobRouteState.Unlock()
	logger.Println("GOPOD_JOB_ROUTE " + host + ": owner=" + owner + " strike=" + strconv.Itoa(n) + " for: " + text)
	if n >= 3 {
		if line := fill(bc.RouteHandoff); line != "" {
			gopodAnySay(host, line)
		}
		return rep
	}
	return host
}

// gopodChainBelow: everyone under who in the chain of command - the company's folder tree: each
// folder's README says who it is assigned to; whoever is assigned a folder is over everyone
// assigned the folders inside it, all the way down.
func gopodChainBelow(who string) map[string]bool {
	assigned := map[string][]string{} // folder -> its personas
	root := gopodTopicRoot()
	_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || !d.IsDir() {
			return nil
		}
		if path != root && strings.HasPrefix(d.Name(), "_") {
			return fs.SkipDir
		}
		data, err := os.ReadFile(filepath.Join(path, "README.md"))
		if err != nil {
			return nil
		}
		for _, line := range strings.Split(string(data), "\n") {
			t := strings.TrimSpace(line)
			if t == "---" {
				break
			}
			if k, v, ok := gopodTopicHeadKV(t); ok && k == "assigned to" {
				for _, n := range strings.Split(v, ",") {
					if p := gopodAnyNamed(n); p != "" {
						assigned[path] = append(assigned[path], p)
					}
				}
			}
		}
		return nil
	})
	out := map[string]bool{}
	for dir, bosses := range assigned {
		mine, peers := false, map[string]bool{}
		for _, b := range bosses {
			mine = mine || b == who
			peers[b] = true // assigned the same folder: equals, not under him
		}
		if !mine {
			continue
		}
		for sub, people := range assigned {
			if strings.HasPrefix(sub, dir+string(filepath.Separator)) {
				for _, x := range people {
					if !peers[x] {
						out[x] = true
					}
				}
			}
		}
	}
	return out
}

// gopodOwnJob: the line is about the host's own job - its words are in his card's summary or job
// title ("watches Brobot 1's battery": a guard asked about that battery answers it himself).
func gopodOwnJob(host, text string) bool {
	f := gopodPersonaProfileFile(host)
	if f == "" {
		return false
	}
	c, ok := gopodLookupRead(f)
	if !ok {
		return false
	}
	words := gopodLookupMeaningful(text)
	for _, n := range c.Names {
		for _, t := range gopodLookupTokens(n) {
			delete(words, t) // his own name isn't his job
		}
	}
	var job []string
	job = append(job, c.Lines...)
	for _, l := range c.Body {
		if strings.Contains(l, "job") {
			job = append(job, l)
		}
	}
	for _, t := range gopodLookupTokens(strings.Join(job, " ")) {
		if words[t] {
			return true
		}
	}
	return false
}

// gopodGoverlordHandsDown: a line to Goverlord that isn't about him - he says his one cold line
// (brain_chain.route_goverlord) and KEYS takes it as the "." key does: he says whose job it is, and
// its owner answers.
func gopodGoverlordHandsDown(text, how string) bool {
	keys := gopodBrobotsSettings.SystemBubble.VoicePersona
	line := strings.TrimSpace(gopodBrobotsSettings.BrainChain.RouteGoverlord)
	if keys == "" || line == "" || gopodCommCheckRunning.Load() || gopodIsIntro(text) || gopodIsThanks(text) {
		return false
	}
	if gopodAnyOwner(text) == gopodGoverlordHost {
		return false
	}
	logger.Println("GOPOD_JOB_ROUTE GOVERLORD hands down to " + keys + " for: " + text)
	gopodAnySay(gopodGoverlordHost, strings.ReplaceAll(line, "{keys}", gopodCallName(keys)))
	if err := gopodAnyPersonaLineNamed(keys, text, how); err != nil {
		logger.Println("GOPOD_JOB_ROUTE " + keys + ": " + err.Error())
	}
	return true
}

// gopodRoleName: who to name when sending someone on - a Brobot as himself (the GOPOD rep), never
// the persona his dial puts on his body.
func gopodRoleName(who string) string {
	if gopodIsBrobotBody(who) {
		return who
	}
	return gopodCallName(who)
}

// gopodJobRouteNote: self's ROUTE line for the answer he's making ("" when it's his job).
func gopodJobRouteNote(self string) string {
	gopodJobRouteState.Lock()
	defer gopodJobRouteState.Unlock()
	return gopodJobRouteState.note[gopodCallName(self)]
}

// gopodJobRouteWelcome: self's look-up this time is README.md's welcome (taken once).
func gopodJobRouteWelcome(self string) bool {
	gopodJobRouteState.Lock()
	defer gopodJobRouteState.Unlock()
	w := gopodJobRouteState.welcome[gopodCallName(self)]
	delete(gopodJobRouteState.welcome, gopodCallName(self))
	return w
}

// gopodJobRouteWelcomeDue: self's look-up this time will be README.md's welcome (not taken).
func gopodJobRouteWelcomeDue(self string) bool {
	gopodJobRouteState.Lock()
	defer gopodJobRouteState.Unlock()
	return gopodJobRouteState.welcome[gopodCallName(self)]
}

// gopodJobRouteWelcomeLine: the third strike's welcome, word for word, once.
func gopodJobRouteWelcomeLine(self string) string {
	gopodJobRouteState.Lock()
	due := gopodJobRouteState.welcomeLine[gopodCallName(self)]
	delete(gopodJobRouteState.welcomeLine, gopodCallName(self))
	gopodJobRouteState.Unlock()
	if !due {
		return ""
	}
	return strings.TrimSpace(gopodBrobotsSettings.BrainChain.RouteWelcomeLine)
}

// gopodAsksContact: a line asking for contact info, or about booking (booking is "email us") -
// route_staff_words.
func gopodAsksContact(text string) bool {
	return gopodAsksAny(text, gopodBrobotsSettings.BrainChain.RouteStaffWords)
}

// gopodAsksAny: text says one of words (a comma list), whole words.
func gopodAsksAny(text, words string) bool {
	q := " " + strings.Join(gopodLookupTokens(text), " ") + " "
	for _, w := range strings.Split(words, ",") {
		if w = strings.Join(gopodLookupTokens(w), " "); w != "" && strings.Contains(q, " "+w+" ") {
			return true
		}
	}
	return false
}

// gopodYourselfStitch: his own line, then the card's golden lines word for word - the keep-up line
// for a keeping-up or subscribing ask, the contact line for a contact or booking ask.
func gopodYourselfStitch(question, raw string) string {
	if gopodIsThanks(question) || gopodIsIntro(question) {
		return raw
	}
	gy := gopodBrobotsSettings.GopodYourselfQr
	out := strings.TrimSpace(raw)
	if line := strings.TrimSpace(gy.KeepUpLine); line != "" && gopodAsksAny(question, gy.KeepUpWords) && !strings.Contains(out, line) {
		logger.Println("GOPOD_YOURSELF keep-up line given for: " + question)
		out += gopodThoughtGap() + line
	}
	if line := strings.TrimSpace(gy.ContactLine); line != "" && gopodAsksContact(question) {
		if addr := gopodContactAddress(line); addr == "" || !strings.Contains(strings.ToLower(out), strings.ToLower(addr)) {
			logger.Println("GOPOD_YOURSELF contact line given for: " + question)
			out += gopodThoughtGap() + line
		}
	}
	if out == strings.TrimSpace(raw) {
		return raw
	}
	return out
}

// gopodContactAddress: the email address in the contact line.
func gopodContactAddress(line string) string {
	for _, f := range strings.Fields(line) {
		if strings.Contains(f, "@") {
			return strings.Trim(f, ".,;:!?()")
		}
	}
	return ""
}

// gopodJobRouteReset: a new session - no strikes.
func gopodJobRouteReset() {
	gopodJobRouteState.Lock()
	gopodJobRouteState.strikes = map[string]int{}
	gopodJobRouteState.note = map[string]string{}
	gopodJobRouteState.welcome = map[string]bool{}
	gopodJobRouteState.welcomeLine = map[string]bool{}
	gopodJobRouteState.Unlock()
}

// ## EOF
