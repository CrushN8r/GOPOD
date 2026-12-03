// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_keys_command.go
package wirepod_ttr

import (
	"strings"

	"github.com/kercre123/wire-pod/chipper/pkg/logger"
	"github.com/kercre123/wire-pod/chipper/pkg/vars"
)

// One route to KEYS for every command: "system-comm-check" and "start bingo test" also work in
// plain words - "Hey KEYS, do a comm check", "bingo test please". The line is a command only when
// it is the command's name and nothing else but filler (keys_command.filler); anything more stays
// chat. Said to anyone else, the line goes to KEYS (keys_command.redirect_text); a one-word command
// ("tour", "status") only when said to KEYS himself.

// gopodKeysCommandWords: a line's words, small, no punctuation, dashes as spaces.
func gopodKeysCommandWords(text string) []string {
	text = strings.ToLower(strings.ReplaceAll(text, "-", " "))
	text = strings.Map(func(r rune) rune {
		if strings.ContainsRune(".,!?;:\"'()", r) {
			return ' '
		}
		return r
	}, text)
	return strings.Fields(text)
}

// gopodKeysCommand: the command a plain-words line is ("system-comm-check", "start bingo test"), and
// how many words its name has; "" when the line is more than a command, or already in its own form.
func gopodKeysCommand(text string) (string, int) {
	t := strings.TrimSpace(text)
	lower := strings.ToLower(t)
	if t == "" || strings.HasPrefix(lower, "system-") || gopodSystemCommandMatch(t) || gopodTypedCommandMatch(t) {
		return "", 0
	}
	filler := map[string]bool{}
	for _, f := range gopodBrobotsSettings.KeysCommand.Filler {
		filler[strings.ToLower(strings.TrimSpace(f))] = true
	}
	var core []string
	for _, w := range gopodKeysCommandWords(t) {
		if !filler[w] {
			core = append(core, w)
		}
	}
	if len(core) == 0 {
		return "", 0
	}
	name := strings.Join(core, " ")
	for _, g := range gopodSystemMenuGroups() {
		for _, it := range g.Items {
			cmd := strings.ToLower(strings.Fields(it.Cmd + " ")[0])
			if words, ok := strings.CutPrefix(cmd, "system-"); ok && strings.ReplaceAll(words, "-", " ") == name {
				return cmd, len(core)
			}
		}
	}
	if vars.CustomIntentsExist {
		for _, c := range vars.CustomIntents {
			if c.IsSystemIntent || c.LuaScript != "" || c.Exec == "" {
				continue
			}
			for _, u := range c.Utterances {
				u = strings.ToLower(strings.TrimSpace(u))
				if words, ok := strings.CutPrefix(u, "start "); ok && strings.Join(gopodKeysCommandWords(words), " ") == name {
					return u, len(core)
				}
			}
		}
	}
	return "", 0
}

// gopodKeysTarget: KEYS' own numpad target (the system bubble's voice persona).
func gopodKeysTarget() string {
	return gopodPersonaMark + gopodBrobotsSettings.SystemBubble.VoicePersona
}

// gopodKeysCommandFor: the command a line to target is - to KEYS (or the system) any command; to
// anyone else only a command of two words or more, with the redirect note shown. "" = not one.
func gopodKeysCommandFor(target, text string) string {
	cmd, n := gopodKeysCommand(text)
	if cmd == "" {
		return ""
	}
	toKeys := target == gopodKeysTarget() || target == gopodTypedSystem
	if !toKeys && n < 2 {
		return ""
	}
	logger.Println("GOPOD_KEYS_COMMAND " + gopodTargetName(target) + ": " + text + " -> " + cmd)
	if !toKeys {
		if t := strings.TrimSpace(gopodBrobotsSettings.KeysCommand.RedirectText); t != "" {
			t = strings.ReplaceAll(t, "{who}", gopodCallName(gopodTargetName(target)))
			t = strings.ReplaceAll(t, "{keys}", gopodCallName(gopodTargetName(gopodKeysTarget())))
			t = strings.ReplaceAll(t, "{command}", cmd)
			GopodChatFeedAdd(gopodSystemSetRole(), t)
		}
	}
	return cmd
}

// gopodKeysCommandRun: a command line run by KEYS - a system command to the system, a run on 0.
func gopodKeysCommandRun(cmd, how string) error {
	defer gopodCommandFrom(gopodKeysTarget())()
	if strings.HasPrefix(cmd, "system-") {
		return gopodTypedToSystem(cmd, how)
	}
	gopodRunFromZero.Store(true)
	return gopodOperatorLine(gopodTypedAll, cmd, how)
}

// ## EOF
