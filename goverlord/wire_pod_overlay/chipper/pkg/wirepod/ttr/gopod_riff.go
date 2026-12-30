// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_riff.go
package wirepod_ttr

import (
	"sort"
	"strings"
	"time"
)

// The system voice's riff (session.riff): a session line named in riff.lines is said as the
// system voice's own live take on it - the line is the idea, the language model words it fresh
// each time, in the voice's persona (the manager persona whose voice_of is sign_off.system_role).
// The line itself is said when the model is off or not back in time.

const gopodRiffKeyPrefix = "riff:"

// gopodRiffs: the line (by its session field name) is riffed.
func gopodRiffs(field string) bool {
	for _, f := range gopodBrobotsSettings.Session.Riff.Lines {
		if strings.TrimSpace(f) == field {
			return true
		}
	}
	return false
}

// gopodRiffPersona: the system voice's persona prompt, "" when none.
func gopodRiffPersona() string {
	sr := strings.TrimSpace(gopodBrobotsSettings.SignOff.SystemRole)
	hosts := make([]string, 0, len(gopodBrobotsSettings.Managers.Personas))
	for host := range gopodBrobotsSettings.Managers.Personas {
		hosts = append(hosts, host)
	}
	sort.Strings(hosts)
	for _, host := range hosts {
		if p := gopodBrobotsSettings.Managers.Personas[host]; sr != "" && strings.TrimSpace(p.VoiceOf) == sr {
			return gopodPersonaFill(host, p.Prompt)
		}
	}
	return ""
}

// gopodRiffAhead: the riff of line is asked for now, kept for gopodRiffSay.
func gopodRiffAhead(field, line string) {
	r := gopodBrobotsSettings.Session.Riff
	if !gopodRiffs(field) || strings.TrimSpace(line) == "" || strings.TrimSpace(r.Prompt) == "" {
		return
	}
	prompt := strings.NewReplacer("{persona}", gopodRiffPersona(), "{line}", line).Replace(r.Prompt)
	gopodAskAhead(gopodRiffKeyPrefix+field, prompt, 80)
}

// gopodRiffLine: the line as the system voice's riff - asked for if not already, waited for up to
// riff.wait_seconds - else the line itself.
func gopodRiffLine(field, line string) string {
	if !gopodRiffs(field) || strings.TrimSpace(line) == "" {
		return line
	}
	gopodRiffAhead(field, line)
	wait := time.Duration(gopodBrobotsSettings.Session.Riff.WaitSeconds * float64(time.Second))
	riff := strings.Join(strings.Fields(gopodAskAheadGet(gopodRiffKeyPrefix+field, wait)), " ")
	riff = strings.Trim(riff, "\"'“”‘’ ")
	if riff == "" {
		return line
	}
	return riff
}

// ## EOF
