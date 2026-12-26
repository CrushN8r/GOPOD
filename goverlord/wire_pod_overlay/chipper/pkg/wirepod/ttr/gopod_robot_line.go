package wirepod_ttr

import (
	"net/http"
	"os"
	"strings"
	"time"
)

// A Cozmo's or a Scout's line, spoken the one way GOPOD speaks a chat answer on it: whoever wears the
// robot (their persona card), their voice (made once, kept), the body's own sound (a Cozmo: the Cozmo
// effect; a Scout: the voice as it is). "{me}" in the text: the wearer's name.
//
//	/api-sdk/gopod_robot_line robot text - the wav back (a Cozmo's mouth shapes in X-Gopod-Mouth)
//	/api-sdk/gopod_robot_say  robot text - the robot says it now, the way it says a chat answer
func init() {
	http.HandleFunc("/api-sdk/gopod_robot_line", func(w http.ResponseWriter, r *http.Request) {
		robot, who, file, ok := gopodRobotLineFile(w, r)
		if !ok {
			return
		}
		var wav []byte
		var err error
		if gopodRobotKind(robot) == "cozmo" {
			wav, err = gopodCozmoVoice(file)
			w.Header().Set("X-Gopod-Mouth", gopodCozmoMouth(file))
		} else {
			wav, err = os.ReadFile(file)
		}
		if err != nil {
			http.Error(w, who+": "+err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "audio/wav")
		w.Write(wav)
	})
	// /api-sdk/gopod_robot_hold robot do - a Scout let go for its phone mode (do=release) or taken
	// back (do=capture): "released", "captured" (it answers) or "captured - not found yet".
	http.HandleFunc("/api-sdk/gopod_robot_hold", func(w http.ResponseWriter, r *http.Request) {
		robot, do := strings.TrimSpace(r.FormValue("robot")), r.FormValue("do")
		if gopodRobotKind(robot) != "scout" || gopodRobotWearer(robot) == "" || (do != "release" && do != "capture") {
			http.Error(w, "a Scout (Scout 1 or Scout 2) and do=release or do=capture", http.StatusBadRequest)
			return
		}
		switch {
		case do == "release":
			gopodScoutHold(robot, true)
			w.Write([]byte("released"))
		case gopodScoutHold(robot, false):
			w.Write([]byte("captured"))
		default:
			w.Write([]byte("captured - not found yet"))
		}
	})
	http.HandleFunc("/api-sdk/gopod_robot_say", func(w http.ResponseWriter, r *http.Request) {
		robot, who, file, ok := gopodRobotLineFile(w, r)
		if !ok {
			return
		}
		switch gopodRobotKind(robot) {
		case "cozmo":
			if intern, bridge := gopodCozmoFor(who); bridge != "" {
				gopodCozmoSay(intern, bridge, file, time.Now())
				w.Write([]byte("said"))
				return
			}
		case "scout":
			if guard, addr := gopodScoutFor(who); addr != "" {
				gopodScoutSay(guard, addr, file, time.Now())
				w.Write([]byte("said"))
				return
			}
		}
		http.Error(w, robot+" isn't found right now", http.StatusNotFound)
	})
}

// gopodRobotKind: "cozmo", "scout", "brobot" - the robot's kind, from its name ("Cozmo 1").
func gopodRobotKind(robot string) string {
	if f := strings.Fields(strings.ToLower(robot)); len(f) > 0 {
		return f[0]
	}
	return ""
}

// gopodRobotLineFile: the request's robot, its wearer and the wearer's voice file for the text (an
// error written back when there's none).
func gopodRobotLineFile(w http.ResponseWriter, r *http.Request) (string, string, string, bool) {
	robot, text := strings.TrimSpace(r.FormValue("robot")), strings.TrimSpace(r.FormValue("text"))
	who := gopodRobotWearer(robot)
	if body := gopodRobotKind(robot); who == "" || text == "" || (body != "cozmo" && body != "scout") {
		http.Error(w, "nobody wears "+robot+", or no text (a Cozmo or a Scout)", http.StatusNotFound)
		return "", "", "", false
	}
	text = strings.ReplaceAll(text, "{me}", who)
	page, _, ok := gopodReporterFile(who, text)
	if !ok {
		http.Error(w, who+"'s voice isn't ready", http.StatusServiceUnavailable)
		return "", "", "", false
	}
	return robot, who, gopodScoutFile(page), true
}
