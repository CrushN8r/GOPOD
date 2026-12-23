// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_preshow.go
package wirepod_ttr

import (
	"fmt"
	"strings"
)

// gopodPreshowLine: system-test-preshow.
func gopodPreshowLine() (bool, string) {
	var parts, problems []string
	keys := map[string]bool{} // each numpad key's mapping: it routes, and a persona on it has a prompt
	for _, k := range gopodNumpadLiveKeys() {
		_, target, err := gopodNumpadBrobot(k)
		if err != nil {
			problems = append(problems, k+": "+err.Error())
			continue
		}
		if target == gopodTypedSystem || strings.EqualFold(k, gopodNumpadAllKey) {
			continue
		}
		keys[k] = true
		if strings.HasPrefix(target, gopodPersonaMark) {
			if host := strings.TrimPrefix(target, gopodPersonaMark); strings.TrimSpace(gopodPersonaPrompt(host)) == "" {
				problems = append(problems, k+": "+host+"'s prompt is empty")
			}
		}
	}
	parts = append(parts, fmt.Sprintf("numpad: keys %d/9 routed", len(keys)))
	if len(keys) < 9 {
		problems = append(problems, fmt.Sprintf("the numpad reaches %d of 9 keys", len(keys)))
	}
	saved := gopodBrobotsSettings.DocBS
	gopodBrobotsSettings.DocBS.SlotPrompt = "" // no model: the fallback slots
	q, raw := "Tell me about the rig", "thinking___ One dolly, two crates, bro."
	asDoc := gopodAnswerAs(gopodBrobot1ESN, "DOC") // Doc answering: DocBS
	got := gopodShapeBrobotAnswer(gopodBrobot1ESN, q, raw)
	asDoc()
	plain := gopodShapeBrobotAnswer(gopodBrobot1ESN, q, raw) // Brobot 1 himself: never DocBS
	gopodBrobotsSettings.DocBS = saved
	if !strings.Contains(got, "One dolly") || len(got) <= len(plain)+40 {
		problems = append(problems, "Doc's BS: the beats aren't all there, in order")
	} else {
		parts = append(parts, "Doc's BS: beats in order")
	}
	if lines := gopodBrobotsSettings.BatteryWatch.Lines["Brobot 2"]; len(lines) == 0 {
		problems = append(problems, "battery: Brobot 2 has no dizzy line")
	} else {
		guard, warning, reply, _ := gopodBatteryLines("Brobot 2", 3.6, lines[0])
		if guard == "" || warning == "" || !strings.Contains(reply, lines[0]) {
			problems = append(problems, "battery: no guard warning, or the reply lost his line")
		} else {
			parts = append(parts, fmt.Sprintf("battery at 3.6 V: %s: %q -> Brobot 2: %q", guard, gopodCut(warning, 70), gopodCut(reply, 70)))
		}
	}
	if dip := gopodBrobotsSettings.BatteryWatch.DipVolts; dip > 0 {
		onCharger, _ := gopodBatteryDecide(false, 4.08, 4.08-dip-0.01, false, true, false)
		offCharger, _ := gopodBatteryDecide(false, 4.08, 4.08-dip-0.01, false, false, false)
		if onCharger || !offCharger {
			problems = append(problems, fmt.Sprintf("battery dip: on the charger says dizzy=%v, off it=%v (want false, true)", onCharger, offCharger))
		} else {
			parts = append(parts, "a voltage dip: dizzy off the charger, not on it")
		}
	}
	line := strings.Join(parts, " · ")
	if len(problems) > 0 {
		line += " - " + strings.Join(problems, "; ")
	}
	return len(problems) == 0, line
}

// ## EOF
