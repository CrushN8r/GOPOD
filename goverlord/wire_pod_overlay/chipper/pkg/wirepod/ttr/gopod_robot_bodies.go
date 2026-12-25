// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_robot_bodies.go
package wirepod_ttr

import (
	"sort"
	"strconv"
	"strings"
	"time"
)

// The robot bodies: every persona knows its own (its card's "- robot:" and "- can do:") and everyone
// else's. What each kind of body has is robot-bodies.md, a section each; a new kind is a section there.

const (
	gopodRobotBodiesCard = "robot-bodies.md"
	gopodNoRobot         = "none" // a card's "robot: none, voice only"
)

// gopodRobotOf: the robot who has today, from its card ("Cozmo 1"), its kind ("Cozmo") and what it can do; "" with none.
func gopodRobotOf(who string) (robot, body, can string) {
	head, _ := gopodPersonaProfileRead(gopodPersonaProfileFile(who))
	robot = strings.TrimSpace(head["robot"])
	if robot == "" || strings.HasPrefix(strings.ToLower(robot), gopodNoRobot) {
		return "", "", strings.TrimSpace(head["can do"])
	}
	return robot, strings.Fields(robot)[0], strings.TrimSpace(head["can do"])
}

// gopodRobotWearer: who has this robot today ("Cozmo 1" -> GIT REPO), "" when nobody does.
func gopodRobotWearer(robot string) string {
	var who []string
	for _, p := range gopodPersonaProfileHosts(gopodBrobotsSettings) {
		if r, _, _ := gopodRobotOf(p); strings.EqualFold(r, robot) {
			who = append(who, p)
		}
	}
	if len(who) == 0 {
		return ""
	}
	sort.Strings(who)
	return who[0]
}

// gopodRobotHere: who's robot answers right now.
func gopodRobotHere(who, body string) bool {
	if body == "Cozmo" {
		intern, _ := gopodCozmoFor(who)
		return intern != ""
	}
	if body == "Scout" {
		guard, _ := gopodScoutFor(who)
		return guard != ""
	}
	on := who
	if hp := gopodBrobotsSettings.HostPersonas[who]; hp.Body != "" {
		on = hp.Body
	}
	return gopodNetworkUp(gopodBrobotESN(on))
}

// gopodRobotBodyParts: what a kind of body has.
func gopodRobotBodyParts(body string) string {
	_, sections := gopodPersonaProfileRead(gopodTopicTreeFind(gopodRobotBodiesCard))
	return strings.Join(sections[body], ", ")
}

// gopodRobotBody: who's own line: the robot it has today (brain_chain.body_line, or body_none_line for a
// voice) and its numpad key (body_key).
func gopodRobotBody(who string) string {
	bc := gopodBrobotsSettings.BrainChain
	if strings.TrimSpace(who) == "" {
		return ""
	}
	robot, body, can := gopodRobotOf(who)
	line := bc.BodyNoneLine
	if robot != "" {
		if !gopodRobotHere(who, body) {
			robot += bc.BodyAway
		}
		line = strings.NewReplacer("{robot}", robot, "{body}", body, "{parts}", gopodRobotBodyParts(body), "{can}", can).Replace(bc.BodyLine)
	}
	if key := gopodNumpadKeyToday(who); key != "" {
		line += strings.ReplaceAll(bc.BodyKey, "{key}", key)
	}
	return line
}

// gopodNumpadKeyToday: the numpad key on who's card, as it's said: "KP7", "KP3 (NumLock off)".
func gopodNumpadKeyToday(who string) string {
	keys, _ := gopodNumpadCardKeys(who)
	var out []string
	for _, k := range keys {
		said := k.Key
		if k.Off {
			said += " (NumLock off)"
		}
		out = append(out, said)
	}
	return strings.Join(out, " and ")
}

// gopodRobotBodies: who has which robot and key today (brain_chain.bodies_line).
func gopodRobotBodies() string {
	bc := gopodBrobotsSettings.BrainChain
	var out []string
	for _, who := range gopodPersonaProfileHosts(gopodBrobotsSettings) {
		var has []string
		if robot, body, _ := gopodRobotOf(who); robot != "" {
			if !gopodRobotHere(who, body) {
				robot += bc.BodyAway
			}
			has = append(has, robot)
		}
		if key := gopodNumpadKeyToday(who); key != "" {
			has = append(has, key)
		}
		if len(has) > 0 {
			out = append(out, gopodCallName(who)+" has "+strings.Join(has, " and "))
		}
	}
	if len(out) == 0 {
		return ""
	}
	sort.Strings(out)
	return strings.ReplaceAll(bc.BodiesLine, "{bodies}", strings.Join(out, ", "))
}

// gopodRobotsPanel: the live robots panel (brain_chain.robots_line) - each robot, who has it today,
// and body_away when it doesn't answer right now.
func gopodRobotsPanel() string {
	bc := gopodBrobotsSettings.BrainChain
	who, away, state := map[string][]string{}, map[string]bool{}, map[string]string{}
	for _, p := range gopodPersonaProfileHosts(gopodBrobotsSettings) {
		if robot, body, _ := gopodRobotOf(p); robot != "" {
			who[robot] = append(who[robot], gopodCallName(p))
			away[robot] = away[robot] || !gopodRobotHere(p, body)
			if s := gopodRollState(p, robot, body); s != "" {
				state[robot] = s
			}
		}
	}
	var out []string
	for robot, ps := range who {
		sort.Strings(ps)
		line := robot + " (" + strings.Join(ps, ", ") + ")"
		if away[robot] {
			line += bc.BodyAway
		} else if state[robot] != "" {
			line += strings.ReplaceAll(bc.RollState, "{state}", state[robot])
		}
		out = append(out, line)
	}
	sort.Strings(out)
	return strings.ReplaceAll(bc.RobotsLine, "{robots}", strings.Join(out, ", "))
}

// gopodRollState: the roll call's part for one robot - its battery, its box's heat, what it senses
// (brain_chain.roll_battery, roll_box, senses_ahead, senses_sees); "" with nothing read.
func gopodRollState(who, robot, body string) string {
	bc := gopodBrobotsSettings.BrainChain
	var has []string
	switch body {
	case "Cozmo":
		gopodCozmos.Lock()
		h := gopodCozmos.how[who]
		gopodCozmos.Unlock()
		if h.volts > 0 {
			b := strconv.FormatFloat(h.volts, 'f', 2, 64) + " V"
			if h.onCharger {
				b += ", on the charger"
			}
			has = append(has, strings.ReplaceAll(bc.RollBattery, "{battery}", b))
		}
		if v, ok := gopodT95Last.Load(who); ok {
			has = append(has, strings.ReplaceAll(bc.RollBox, "{c}", strconv.Itoa(int(v.(float64)+0.5))))
		}
	case "Scout":
		gopodScoutSenses.Lock()
		s, ok := gopodScoutSenses.got[who]
		gopodScoutSenses.Unlock()
		if ok && time.Since(s.At) <= gopodSecondsToDuration(gopodBrobotsSettings.Scouts.SenseFreshSeconds) {
			if s.CM != nil {
				has = append(has, strings.ReplaceAll(bc.SensesAhead, "{cm}", strconv.Itoa(*s.CM)))
			}
			if s.Sees != "" {
				has = append(has, strings.ReplaceAll(bc.SensesSees, "{thing}", s.Sees))
			}
		}
	default:
		if esn := gopodBrobotESN(robot); esn != "" {
			gopodBatteryLast.Lock()
			text := gopodBatteryLast.text[esn]
			gopodBatteryLast.Unlock()
			if text != "" && !strings.HasPrefix(text, "unknown") {
				has = append(has, strings.ReplaceAll(bc.RollBattery, "{battery}", text))
			}
		}
	}
	return strings.Join(has, ", ")
}

// gopodRobotBodyFact: asked about its own body ("what robot body do you have?"), the FACT is its own
// body line; about the numpad's keys, who has which; "" when it isn't such a question.
func gopodRobotBodyFact(self, question string) string {
	bc := gopodBrobotsSettings.BrainChain
	if strings.TrimSpace(self) == "" || gopodIsIntro(question) {
		return ""
	}
	if gopodAsksAny(question, bc.RobotsWords) { // "which robots are online?": the live robots panel
		return gopodRobotsPanel()
	}
	for _, w := range strings.Split(bc.KeyWords, ",") { // "which key is Git Repo on?": who has which
		if w = strings.ToLower(strings.TrimSpace(w)); w != "" && strings.Contains(strings.ToLower(question), w) {
			return gopodRobotBodies()
		}
	}
	q := gopodSelfWords(question, "")
	asks := func(words string) bool {
		for _, w := range strings.Split(words, ",") {
			if q[strings.ToLower(strings.TrimSpace(w))] {
				return true
			}
		}
		return false
	}
	if !asks(bc.SelfWords) || !asks(bc.BodyWords) {
		return ""
	}
	return strings.TrimSpace(strings.TrimPrefix(gopodRobotBody(self), "BODY:"))
}

// ## EOF
