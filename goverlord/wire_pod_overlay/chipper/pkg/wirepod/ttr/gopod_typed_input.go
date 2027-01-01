// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_typed_input.go
package wirepod_ttr

import (
	"bytes"
	"errors"
	"os/exec"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/kercre123/wire-pod/chipper/pkg/logger"
	"github.com/kercre123/wire-pod/chipper/pkg/vars"
)

// gopodTypedAll is the serial the page sends for its "All Brobots" button: both Brobots get the
// line, as when both hear a spoken one with no name - the addressing rule picks who answers (Brobot
// 1 first, his brother defers).
const gopodTypedAll = "all"

// GopodTypedInput handles one typed line for the robot with this ESN.
func GopodTypedInput(esn, text string) error {
	if gopodNeverIn(text, "the keyboard") {
		return nil
	}
	defer gopodTurnOwn(0)()
	if cmd := gopodKeysCommandFor(gopodTypedLineTarget(esn), text); cmd != "" {
		if strings.EqualFold(strings.TrimSpace(esn), gopodTypedSystem) && strings.HasPrefix(cmd, "system-") {
			return gopodGoverlordCall(cmd, "Typed text") // -0: Goverlord answers, as typed
		}
		return gopodKeysCommandRun(cmd, "Typed text")
	}
	if strings.EqualFold(strings.TrimSpace(esn), gopodTypedSystem) {
		return gopodGoverlordCall(text, "Typed text")
	}
	if key, ok := gopodTypedKey(esn); ok && key == "KP0" {
		if fixed := gopodSystemTypo(strings.TrimSpace(text)); fixed != "" && gopodSystemCommandMatch(fixed) {
			text = fixed
		}
	}
	if key, ok := gopodTypedKey(esn); ok && key == "KP0" && gopodSystemCommandMatch(strings.TrimSpace(text)) {
		if _, target, err := gopodNumpadBrobot(key); err == nil {
			defer gopodCommandFrom(target)()
		}
		return gopodTypedToSystem(text, "Typed text")
	}
	if gopodSystemSetMatch(strings.TrimSpace(text)) || strings.HasPrefix(strings.ToLower(strings.TrimSpace(text)), "system-") {
		gopodShowCommandLine(gopodTypedTo(esn), text, "Typed text")
		GopodSystemSayHeard(gopodSystemText("typed_system.dial_zero"), 0)
		return nil
	}
	if key, ok := gopodTypedKey(esn); ok {
		return gopodTypedToKey(key, text, "Typed text")
	}
	return gopodOperatorLine(esn, text, "Typed text")
}

// gopodTypedLineTarget: a typed line's numpad target - the system, a key's, or the Brobot(s) it's to.
func gopodTypedLineTarget(esn string) string {
	if strings.EqualFold(strings.TrimSpace(esn), gopodTypedSystem) {
		return gopodTypedSystem
	}
	if key, ok := gopodTypedKey(esn); ok {
		if _, target, err := gopodNumpadBrobot(key); err == nil {
			return target
		}
		return ""
	}
	return esn
}

// gopodTypedTo: who a typed line is shown to - a Brobot, or All (a persona key's line shows as to
// All).
func gopodTypedTo(esn string) string {
	if _, ok := gopodTypedKey(esn); ok {
		return gopodTypedAll
	}
	return esn
}

// gopodTypedSystem: the page's 0 - a line to the system itself.
const gopodTypedSystem = "system"

// gopodSystemCommandMatch: a line the system runs, whoever it's typed to - system-..., stop run,
// start <run>, stop session, replay <session>.
func gopodSystemCommandMatch(text string) bool {
	_, start := gopodStartLine(text)
	return gopodSystemSetMatch(text) || gopodStopRunMatch(text) || start ||
		gopodStopSessionMatch(text) || gopodReplayMatch(text)
}

// GOLDEN Goverlord on -0: a line to -0 (typed, or KP0 held with NumLock off) runs as a line to the
// system, and the system's answer to it is said by GOVERLORD (his own voice host,
// reporter_voices.hosts) - its first line, in his deep voice, his own bubble.
const gopodGoverlordHost = "GOVERLORD"

var gopodGoverlordCalledAt atomic.Int64 // unix ms of the last -0 line

// gopodGoverlordCall: a line to Goverlord (-0).
func gopodGoverlordCall(text, how string) error {
	gopodGoverlordCalledAt.Store(time.Now().UnixMilli())
	if t := gopodSystemTypo(strings.TrimSpace(text)); t != "" && !gopodSystemCommandMatch(t) {
		if _, ok := gopodBrobotsSettings.Managers.Personas[gopodGoverlordHost]; ok {
			gopodGoverlordCalledAt.Store(0)
			return gopodKeyLine(gopodPersonaMark+gopodGoverlordHost, text, how)
		}
	}
	return gopodTypedToSystem(text, how)
}

// gopodGoverlordAnswer: the system's answer to a -0 line, said by Goverlord - once, and only within
// a few seconds of the call.
func gopodGoverlordAnswer(answer string) bool {
	at := gopodGoverlordCalledAt.Load()
	if at == 0 || time.Since(time.UnixMilli(at)) > 15*time.Second || !gopodGoverlordCalledAt.CompareAndSwap(at, 0) {
		return false
	}
	first := strings.TrimSpace(strings.SplitN(strings.TrimSpace(answer), "\n", 2)[0])
	first = strings.Trim(first, "*# ")
	if first == "" {
		return false
	}
	gopodReporterSay(gopodGoverlordHost, first, true, true)
	return true
}

// gopodSystemTypo: a system command as typed or said, in its own form - "sysem-tour" (a first
// word within two letters of "system", before its "-") and "system tour" (said, no dashes:
// a system menu command's words, system_menu) both read as "system-tour".
func gopodSystemTypo(text string) string {
	if spoken := gopodSystemSpoken(text); spoken != "" {
		return spoken
	}
	head, rest, ok := strings.Cut(strings.TrimSpace(text), "-")
	if !ok || strings.EqualFold(head, "system") || len(head) < 4 || gopodEditDistance(strings.ToLower(head), "system") > 2 {
		return text
	}
	return "system-" + rest
}

// gopodSystemSpoken: "system tour" (the mic's words) as "system-tour" - its first word
// "system" (within two letters), then a system menu command's words, the longest that fits, then
// the rest as said; "" when it's none.
func gopodSystemSpoken(text string) string {
	words := strings.Fields(strings.ToLower(strings.Trim(strings.TrimSpace(text), ".!?")))
	if len(words) < 2 || strings.Contains(words[0], "-") || gopodEditDistance(words[0], "system") > 2 {
		return ""
	}
	best := ""
	for _, g := range gopodSystemMenuGroups() {
		for _, it := range g.Items {
			cmd := strings.ToLower(strings.Fields(it.Cmd + " ")[0])
			parts := strings.Split(cmd, "-")
			if len(parts) < 2 || parts[0] != "system" || len(parts) > len(words) || len(cmd) <= len(best) {
				continue
			}
			if strings.Join(words[1:len(parts)], "-") == strings.Join(parts[1:], "-") {
				best = cmd
			}
		}
	}
	if best == "" {
		return ""
	}
	rest := strings.Fields(strings.TrimSpace(text))[len(strings.Split(best, "-")):]
	return strings.TrimSpace(best + " " + strings.Join(rest, " "))
}

// gopodTypedToSystem: a line typed to 0 - a system command runs; anything else gets the system's
// one-line pointer (system_text.typed_system.not_a_command).
func gopodTypedToSystem(text, how string) error {
	text = strings.TrimSpace(text)
	if text == "" {
		return errors.New("empty text")
	}
	if fixed := gopodSystemTypo(text); fixed != text && gopodSystemCommandMatch(fixed) {
		logger.Println("GOPOD_TYPED typo read as: " + text + " -> " + fixed)
		text = fixed
	}
	if gopodSystemCommandMatch(text) {
		if gopodRunCommandLine(text) { // a run from 0, the system's
			gopodRunFromZero.Store(true)
		}
		return gopodOperatorLine(gopodTypedAll, text, how)
	}
	gopodOperatorShow(gopodBrobotsSettings.SignOff.SystemRole, text, how)
	GopodChatFeedAdd(gopodSystemSetRole(), gopodSystemText("typed_system.not_a_command"))
	return nil
}

// GopodVisitorTypedInput: an approved visitor's line, under their username.
func GopodVisitorTypedInput(esn, text, how string) error {
	if gopodNeverIn(text, "a visitor") {
		return nil
	}
	if strings.EqualFold(strings.TrimSpace(esn), gopodTypedSystem) {
		return errors.New("the system is the admin's")
	}
	if key, ok := gopodTypedKey(esn); ok {
		return gopodTypedToKey(key, text, how)
	}
	return gopodOperatorLine(esn, text, how)
}

// gopodTypedKey: the page's "kp:N" (its 1-9 menu, 3 to 9) as the numpad key "KPN".
func gopodTypedKey(esn string) (string, bool) {
	n := strings.TrimPrefix(strings.TrimSpace(esn), "kp:")
	if n == esn {
		return "", false
	}
	if n == "dot" {
		return gopodNumpadAnyKey, true
	}
	num, _ := strings.CutSuffix(n, gopodNumlockOffSuffix)
	if len(num) != 1 || num < "0" || num > "9" {
		return "", false
	}
	return "KP" + n, true
}

// gopodTypedToKey: a typed line to a numpad key's persona, as holding the key and speaking does
// (GopodNumpadPTTStop) - a persona answers in its own bubble; a Brobot's key goes to that Brobot.
func gopodTypedToKey(key, text, how string) error {
	text = strings.TrimSpace(text)
	if text == "" {
		return errors.New("empty text")
	}
	if gopodRunAskAnswer(text, how) {
		return nil
	}
	if gopodSystemCommandMatch(text) {
		if _, target, err := gopodNumpadBrobot(key); err == nil {
			defer gopodCommandFrom(target)()
		}
		return gopodOperatorLine(gopodTypedAll, text, how)
	}
	_, target, err := gopodNumpadBrobot(key)
	if err != nil {
		return err
	}
	return gopodKeyLine(target, gopodCapsTypoFix(gopodSpellNames(text)), how)
}

// GopodVoiceCommandInput: a line a voice command's script hands over (stop run,
// GOPOD Yourself) - the robot heard it, so the page already shows it as the operator's line and no
// second one is added.
func GopodVoiceCommandInput(esn, text string) error {
	return gopodOperatorLine(esn, text, gopodVoiceCommandHow)
}

const gopodVoiceCommandHow = "Voice command"

// gopodCapsTypoRE: a word typed small then capitals ("iS", "tHE").
var gopodCapsTypoRE = regexp.MustCompile(`\b\p{Ll}\p{Lu}+\b`)

// gopodCapsTypoFix: a word typed small-then-capitals is made small ("is"); "iPhone" and "eBay" stay
// as typed.
func gopodCapsTypoFix(text string) string {
	return gopodCapsTypoRE.ReplaceAllStringFunc(text, strings.ToLower)
}

// gopodOperatorLine: a typed line, or the words of a numpad push-to-talk capture (how names which
// in the log), for one Brobot or "all" - for whoever the line's words call (gopodLineAddressee).
func gopodOperatorLine(esn, text, how string) error {
	return gopodOperatorLineAs(esn, "", text, how)
}

// gopodOperatorLineAs: the line for the persona as on that Brobot (a key's persona; "" = by the
// line's words) - its bubble says who, his answer is that persona's.
func gopodOperatorLineAs(esn, as, text, how string) error {
	text = gopodCapsTypoFix(strings.TrimSpace(text))
	if text == "" {
		return errors.New("empty text")
	}
	gopodPictureForget()
	if gopodSystemSetMatch(text) {
		gopodSystemSetLine(esn, text, how)
		return nil
	}
	if gopodTourLoopStopLine(esn, text, how) {
		return nil
	}
	if gopodStopRunMatch(text) {
		songRun := gopodRunActive()
		if gopodStopRuns("stop run") {
			defer gopodTurnOwn(0)()
			gopodShowCommandLine(esn, text, how)
			if !songRun {
				gopodStoppedSay()
			}
			return nil
		}
		gopodShowCommandLine(esn, text, how)
		gopodStopRunCommand(text)
		return nil
	}
	if gopodWarmupHold(esn, text, how) {
		return nil
	}
	if gopodRunAskAnswer(text, how) || GopodRecordSessionAnswer(text, how) {
		return nil
	}
	if gopodStopSessionMatch(text) {
		gopodShowCommandLine(esn, text, how)
		gopodStopSessionCommand()
		return nil
	}
	if gopodReplayMatch(text) {
		gopodShowCommandLine(esn, text, how)
		gopodReplayCommand(text)
		return nil
	}
	if gopodWarmGateDrop(esn, how, text) {
		return nil
	}
	if !gopodIsThanks(text) && gopodRunGateDrop(esn, how, text) {
		return nil
	}
	if gopodThanksCloseOut(esn, text, how) {
		return nil
	}
	if gopodYourselfCommand(esn, text, how) {
		return nil
	}
	if esn == gopodTypedAll && gopodSolo() {
		esn = gopodBrobot1ESN
	}
	answerers := []string{gopodBrobotName(esn)}
	if esn == gopodTypedAll {
		answerers = []string{"Brobot 1", "Brobot 2"}
	}
	return gopodLineTurn(text, answerers, func() error { return gopodOperatorAsk(esn, as, text, how) })
}

// gopodOperatorAsk: a question to one Brobot (for the persona as) or "all", in its turn.
func gopodOperatorAsk(esn, as, text, how string) error {
	gopodRecordOperatorInput(how)
	if esn == gopodTypedAll {
		return gopodTypedInputAll(text, how)
	}
	if gopodBrobotName(esn) == "Brobot" {
		return errors.New("not a Brobot: " + esn)
	}
	logger.Println("Bot " + esn + " " + how + ": " + text)
	as = gopodLineAddressee(esn, as, text)
	gopodOperatorShowAs(gopodBrobotName(esn), as, text, how)
	run := gopodRunAllowed(text)
	if run && gopodTypedCommandMatch(text) {
		go func() {
			gopodOperatorRead(gopodBrobotName(esn), text, how)
			gopodRunTypedCommand(esn, text)
		}()
		return nil
	}
	if run && gopodStartNotFound(text, func() { gopodOperatorRead(gopodBrobotName(esn), text, how) }) {
		return nil
	}
	if gopodRunNativeCube(esn, text) {
		return nil
	}
	go func() {
		gopodOperatorRead(gopodBrobotName(esn), text, how)
		gopodShowTopicPictures(esn, text)
		if _, err := gopodAskAs(esn, as, text); err != nil {
			logger.Println("LLM error (typed): " + err.Error())
		}
	}()
	return nil
}

// gopodTypedAll's gap between the two Brobots' requests, so Brobot 1 is the one heard first.
const gopodTypedAllGap = 100 * time.Millisecond

// gopodAllPair: a line to both - who answers first, his brother, and whether he answers alone (a
// Brobot off the network drops out of the duo: the one who can be reached answers on his own).
func gopodAllPair(first string) (lead, brother string, alone bool) {
	brother = gopodBrotherOf(first)
	if !gopodNetworkUp(first) && gopodNetworkUp(brother) {
		first, brother = brother, first
	}
	return first, brother, !gopodNetworkUp(brother)
}

func gopodTypedInputAll(text, how string) error {
	logger.Println("Bot " + gopodBrobot1ESN + " " + how + " (all): " + text)
	to := gopodLineTo("Brobots")
	gopodOperatorShow(to, text, how)
	run := gopodRunAllowed(text)
	if run && gopodTypedCommandMatch(text) {
		go func() {
			gopodOperatorRead(to, text, how)
			gopodRunTypedCommand(gopodBrobot1ESN, text)
		}()
		return nil
	}
	if run && gopodStartNotFound(text, func() { gopodOperatorRead(to, text, how) }) {
		return nil
	}
	if run && gopodRunTypedCommand(gopodBrobot1ESN, text) {
		return nil
	}
	if gopodNativeCubeIntent(text) != "" {
		gopodRunNativeCube(gopodBrobot1ESN, text)
		gopodRunNativeCube(gopodBrobot2ESN, text)
		return nil
	}
	read := make(chan struct{})
	go func() {
		gopodOperatorRead(to, text, how)
		gopodShowTopicPictures(gopodAllFirst(text), text)
		close(read)
	}()
	if _, _, ok := gopodMathParts(text); ok {
		lead := gopodAllFirst(text)
		if lead != gopodBrobot1ESN {
			gopodMathLeadPick.Store(strings.TrimSpace(text), lead)
			gopodAnswerNext.Store(lead, true)
		}
		go func() {
			<-read
			if _, err := StreamingKGSim(nil, lead, text, false); err != nil {
				logger.Println("LLM error (typed): " + err.Error())
			}
		}()
		return nil
	}
	first := gopodAllFirst(text)
	if gopodAddressedTo(text) == "" || gopodAllStartsWith(text) != "" {
		first, second, alone := gopodAllPair(first)
		if gopodIsWeatherAsk(first, text) {
			b := gopodBrobotName(second)
			if alone {
				b = ""
			}
			go func() {
				<-read
				gopodWeatherRunPlay(gopodBrobotName(first), b, text) // the golden weather run (gopod_weather_run.go)
			}()
			return nil
		}
		if alone {
			// his brother can't be reached: he answers on his own, no handover
			logger.Println("GOPOD_ALL " + gopodBrobotName(second) + " can't be reached - " + gopodBrobotName(first) + " answers alone: " + text)
			go func() {
				<-read
				if first != gopodBrobot1ESN {
					gopodAnswerNext.Store(first, true)
				}
				if _, err := gopodAskAs(first, gopodBrobotName(first), text); err != nil { // both asked: as himself
					logger.Println("LLM error (typed): " + err.Error())
					gopodNetworkDown(first, err)
					gopodAnswerNext.Delete(first)
				}
			}()
			return nil
		}
		gopodExchangeOpen(text, second)
		go func() {
			<-read
			done := gopodReplyDone(first)
			failed := make(chan struct{})
			gopodAllFirstAnswer.Store(first, true) // his answer hands over to his brother (kgsim.go)
			if first != gopodBrobot1ESN {
				gopodAnswerNext.Store(first, true)
			}
			go func() {
				if _, err := gopodAskAs(first, gopodBrobotName(first), text); err != nil { // both asked: as himself
					logger.Println("LLM error (typed): " + err.Error())
					gopodNetworkDown(first, err)
					close(failed)
				}
			}()
		wait:
			for {
				select {
				case <-done:
					break wait
				case <-failed:
					break wait
				case <-time.After(gopodSecondsToDuration(gopodBrobotsSettings.Addressing.AllNextWaitSeconds)):
					if gopodReplyGoing(first) {
						continue
					}
					logger.Println("GOPOD_ALL " + gopodBrobotName(first) + "'s answer didn't end in time")
					break wait
				}
			}
			alone := false
			select {
			case <-failed:
				// he couldn't answer: the duo is off, his brother answers on his own
				gopodAllFirstAnswer.Delete(first)
				gopodAnswerNext.Delete(first)
				alone = true
			default:
			}
			logger.Println("GOPOD_ALL " + gopodBrobotName(second) + " answers next: " + text)
			gopodAnswerNext.Store(second, true)
			if !alone {
				gopodFollowingUp.Store(second, true)
			}
			if _, err := gopodAskAs(second, gopodBrobotName(second), text); err != nil { // as himself
				logger.Println("LLM error (typed): " + err.Error())
				gopodNetworkDown(second, err)
				gopodFollowingUp.Delete(second) // he couldn't answer: the duo closes
				gopodAnswerNext.Delete(second)
			}
		}()
		return nil
	}
	for i, esn := range []string{gopodBrobot1ESN, gopodBrobot2ESN} {
		go func(esn string, wait time.Duration) {
			<-read
			time.Sleep(wait)
			if _, err := StreamingKGSim(nil, esn, text, false); err != nil {
				logger.Println("LLM error (typed): " + err.Error())
			}
		}(esn, time.Duration(i)*gopodTypedAllGap)
	}
	return nil
}

// gopodRunTypedCommand runs the first custom voice command whose phrase is in the typed text, the
// same match Wire-Pod uses for a heard one (system and Lua intents are left to voice).
var gopodAllStartsWithRE = regexp.MustCompile(`(?i)\b(?:start(?:ing)?\s+with|begin(?:ning)?\s+with)\s+(` + gopodAllNameRE + `)\b|\b(` + gopodAllNameRE + `)\s+(?:goes\s+|answers\s+)?first\b`)

const gopodAllNameRE = `(?:brobot|bro\s*bo(?:ugh)?t|bro\s*but)\s*(?:[12]|one|two|too|to)|doc|pip`

// gopodAllStartsWith: the Brobot a line to both says to start with ("Brobot 2"), or "".
func gopodAllStartsWith(text string) string {
	m := gopodAllStartsWithRE.FindStringSubmatch(text)
	if m == nil {
		return ""
	}
	who := strings.ToLower(strings.Join(strings.Fields(m[1]+m[2]), ""))
	switch {
	case who == "pip" || strings.HasSuffix(who, "2") || strings.HasSuffix(who, "two") || strings.HasSuffix(who, "to") || strings.HasSuffix(who, "too"):
		return "Brobot 2"
	case who == "doc" || strings.HasSuffix(who, "1") || strings.HasSuffix(who, "one"):
		return "Brobot 1"
	}
	return ""
}

// gopodAllFirst: the Brobot answering first in a line to both (Brobot 1 unless told).
func gopodAllFirst(text string) string {
	switch gopodAllStartsWith(text) {
	case "Brobot 2":
		return gopodBrobot2ESN
	case "Brobot 1":
		return gopodBrobot1ESN
	}
	switch gopodFirstNamed(text) {
	case "Brobot 2":
		return gopodBrobot2ESN
	case "Brobot 1":
		return gopodBrobot1ESN
	}
	if gopodAllFirstPicked(text) == "2" {
		return gopodBrobot2ESN
	}
	return gopodBrobot1ESN
}

// The page's All menu: "2" is the same as "Starting with Brobot 2" for that line - kept by its
// words, so only that line is turned round (typed_line.all_first).
var gopodAllFirstPick = struct {
	sync.Mutex
	text, first, standing string
}{}

// GopodAllFirstPick: the menu's choice for a typed line ("" = the default).
func GopodAllFirstPick(text, first string) {
	first = strings.TrimSpace(first)
	from := "the page's All menu"
	if first == "" {
		first = strings.TrimSpace(gopodBrobotsSettings.TypedLine.AllFirst)
		from = "typed_line.all_first (no pick sent)"
	}
	line := "GOPOD_PICK all-first=" + first + " (" + from + ")"
	if t := strings.TrimSpace(text); t != "" {
		line += " for: " + gopodCut(t, 80)
	}
	logger.Println(line)
	gopodAllFirstPick.Lock()
	gopodAllFirstPick.text, gopodAllFirstPick.first = strings.TrimSpace(text), first
	gopodAllFirstPick.standing = first
	gopodAllFirstPick.Unlock()
}

func gopodAllFirstPicked(text string) string {
	gopodAllFirstPick.Lock()
	defer gopodAllFirstPick.Unlock()
	if gopodAllFirstPick.text != "" && gopodAllFirstPick.text == strings.TrimSpace(text) {
		return gopodAllFirstPick.first
	}
	return gopodAllFirstPick.standing
}

// gopodShowCommandLine: a command line's Operator bubble ("Keyboard to Brobot 1"), read out in the
// background.
func gopodShowCommandLine(esn, text, how string) {
	to := gopodBrobotName(esn)
	if esn == gopodTypedAll {
		to = gopodLineTo("Brobots")
	}
	gopodOperatorShow(to, text, how)
	gopodOperatorRead(to, text, how) // made if new, then heard
}

// gopodStartNotFound: a "start ..." line that is no run command gets session.not_found_text with
// its name.
func gopodStartNotFound(text string, readOut func()) bool {
	name, ok := gopodStartLine(text)
	if !ok || gopodTypedCommandMatch(text) {
		return false
	}
	go func() {
		readOut()
		if name == "" { // system-start alone: the runs it starts
			var runs []string
			for _, r := range gopodBrobotsSettings.Game.Runs {
				if r.Start != "" {
					runs = append(runs, r.Start)
				}
			}
			gopodSessionSay(strings.ReplaceAll(gopodBrobotsSettings.Session.StartListText, "{runs}", strings.Join(runs, ", ")))
			return
		}
		logger.Println("GOPOD_SESSION start not found: " + name)
		gopodSessionSay(strings.ReplaceAll(gopodBrobotsSettings.Session.NotFoundText, "{run}", name))
	}()
	return true
}

// gopodStartLine: a "system-start <run>" line (system start, any hyphens) and the run's name
// ("" - system-start alone).
func gopodStartLine(text string) (string, bool) {
	words := strings.Fields(gopodLookupWordRE.ReplaceAllString(strings.ToLower(text), " "))
	cmd := strings.Fields(strings.ReplaceAll(gopodStartCommand, "-", " "))
	if len(words) < len(cmd) || strings.Join(words[:len(cmd)], " ") != strings.Join(cmd, " ") {
		return "", false
	}
	return strings.Join(words[len(cmd):], " "), true
}

// gopodStartCommand starts a run; gopodStopRunsCommand stops whatever is going (with song_stop's
// stop_words) - both system calls, to KEYS.
const (
	gopodStartCommand    = "system-start"
	gopodStopRunsCommand = "system-stop-runs"
)

// gopodRunFromZero: the next run command came on 0 (KEYS) - the only key that runs one; taken once
// by the line it came with.
var gopodRunFromZero gopodRunPermits

// gopodRunPermits: one per run line that came on 0, so two typed close together both run (one
// flag let the second fall through to chat).
type gopodRunPermits struct{ n atomic.Int32 }

func (p *gopodRunPermits) Store(on bool) {
	if on {
		p.n.Add(1)
	} else {
		p.n.Store(0)
	}
}

func (p *gopodRunPermits) Load() bool { return p.n.Load() > 0 }

func (p *gopodRunPermits) take() bool {
	for {
		v := p.n.Load()
		if v <= 0 {
			return false
		}
		if p.n.CompareAndSwap(v, v-1) {
			return true
		}
	}
}

// gopodRunCommandLine: a run command or a "start ..." line.
func gopodRunCommandLine(text string) bool {
	_, start := gopodStartLine(text)
	return gopodTypedCommandMatch(text) || start
}

// gopodRunAllowed: this line's run command came on 0; taken once.
func gopodRunAllowed(text string) bool {
	if !gopodRunCommandLine(text) {
		return false
	}
	if gopodRunFromZero.take() {
		return true
	}
	logger.Println("GOPOD_TYPED run command off 0 - talk: " + text)
	return false
}

// gopodTypedCommandMatch: text is a run command gopodRunTypedCommand would run.
func gopodTypedCommandMatch(text string) bool {
	if !vars.CustomIntentsExist {
		return false
	}
	lower := strings.ToLower(text)
	for _, c := range vars.CustomIntents {
		if c.IsSystemIntent || c.LuaScript != "" || c.Exec == "" {
			continue
		}
		for _, u := range c.Utterances {
			if seek := strings.ToLower(strings.TrimSpace(u)); seek != "" && gopodIntentIsLine(lower, seek) {
				return true
			}
		}
	}
	return false
}

// gopodIntentIsLine: a custom intent goes off when the line is the command itself, who it's said to
// aside ("Brobots, GOPOD yourself"); its words inside a longer ask are an ask ("Tell me about the
// GOPOD Yourself guide") - the ops manual's custom-intents card.
func gopodIntentIsLine(line, utterance string) bool {
	norm := func(s string) string {
		s = strings.Join(strings.Fields(gopodLookupWordRE.ReplaceAllString(strings.ToLower(s), " ")), " ")
		return strings.TrimSpace(gopodAddressStrip(s))
	}
	u := norm(utterance)
	return u != "" && norm(line) == u
}

func gopodRunTypedCommand(esn, text string) bool {
	if !vars.CustomIntentsExist {
		return false
	}
	lower := strings.ToLower(text)
	for _, c := range vars.CustomIntents {
		if c.IsSystemIntent || c.LuaScript != "" || c.Exec == "" {
			continue
		}
		for _, u := range c.Utterances {
			seek := strings.ToLower(strings.TrimSpace(u))
			if seek == "" || !gopodIntentIsLine(lower, seek) {
				continue
			}
			var args []string
			for _, arg := range c.ExecArgs {
				switch arg {
				case "":
					continue
				case "!botSerial":
					arg = esn
				case "!speechText":
					arg = "\"" + lower + "\""
				case "!intentName":
					arg = c.Name
				case "!locale":
					arg = vars.APIConfig.STT.Language
				}
				args = append(args, arg)
			}
			logger.Println("Bot " + esn + " Custom Intent Matched (typed): " + c.Name)
			logger.Println("Bot " + esn + " Executing: " + c.Exec + " " + strings.Join(args, " "))
			cmd := gopodAsOperator(exec.Command(vars.GopodExecPath(c.Exec), args...))
			var out bytes.Buffer
			cmd.Stdout, cmd.Stderr = &out, &out
			go func() {
				if err := cmd.Run(); err != nil {
					logger.Println("Bot " + esn + " Custom Intent Exec error: " + err.Error())
				}
				logger.Println("Bot " + esn + " Custom Intent Exec Output: " + strings.TrimSpace(out.String()))
			}()
			return true
		}
	}
	return false
}

// ## EOF
