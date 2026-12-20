// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_animation_variety.go
package wirepod_ttr

import (
	"regexp"
	"strings"
)

// Every part of a chat reply starts with an animation, {{playAnimationWI||x}}, taken from the
// emotion word the model is asked to begin with ("happy...
var gopodAnimationVariety = []string{"thinking", "happy", "veryHappy", "happy"}
var gopodAnimationVarietyNext int

var gopodReplyEmotionCuePattern = regexp.MustCompile(`(?im)^[\s|0-9C]*(happy|veryHappy|sad|verySad|angry|frustrated|dartingEyes|confused|thinking|celebrate|love)\s*\.\.\.`)

func gopodVaryDefaultAnimation(commandPacket, rawReply string) string {
	if gopodReplyEmotionCuePattern.MatchString(rawReply) {
		return commandPacket
	}
	defaultCue := formatAnimationCommand("thinking")
	if !strings.HasPrefix(commandPacket, defaultCue) {
		return commandPacket
	}
	pick := gopodAnimationVariety[gopodAnimationVarietyNext%len(gopodAnimationVariety)]
	gopodAnimationVarietyNext++
	return formatAnimationCommand(pick) + strings.TrimPrefix(commandPacket, defaultCue)
}

// gopodKeepLeadIn runs clean on the text after a leading lead-in and puts the lead-in back, so the
// cleanup (which drops "...") can't remove the native pause.
func gopodKeepLeadIn(text string, clean func(string) string) string {
	trimmed := strings.TrimLeft(text, " \t")
	if gopodBrobotsSettings.AnimationLeadIn == "" || !strings.HasPrefix(trimmed, gopodBrobotsSettings.AnimationLeadIn) {
		return clean(text)
	}
	rest := clean(strings.TrimPrefix(trimmed, gopodBrobotsSettings.AnimationLeadIn))
	if rest == "" {
		return ""
	}
	return gopodBrobotsSettings.AnimationLeadIn + " " + rest
}

var gopodSprinkleNext int

func gopodSprinkleAnimations(actions []RobotAction) []RobotAction {
	sentences := 0
	for _, a := range actions {
		if a.Action == ActionSayText {
			sentences++
		}
	}
	if sentences < gopodBrobotsSettings.ExtraAnimations.MinSentences {
		return actions
	}
	var out []RobotAction
	said := 0
	for _, a := range actions {
		out = append(out, a)
		if a.Action != ActionSayText {
			continue
		}
		said++
		if gopodSprinkleAfter(said) && said < sentences {
			pick := gopodBrobotsSettings.ExtraAnimations.Animations[gopodSprinkleNext%len(gopodBrobotsSettings.ExtraAnimations.Animations)]
			gopodSprinkleNext++
			out = append(out, RobotAction{Action: ActionPlayAnimationWI, Parameter: pick})
		}
	}
	return out
}

// gopodSprinkleAfter: an extra animation goes after this sentence number
// (extra_animations.after_sentences).
func gopodSprinkleAfter(said int) bool {
	for _, n := range gopodBrobotsSettings.ExtraAnimations.AfterSentences {
		if n == said {
			return true
		}
	}
	return false
}

// ## EOF
