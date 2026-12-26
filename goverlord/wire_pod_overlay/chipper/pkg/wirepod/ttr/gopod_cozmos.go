package wirepod_ttr

import (
	"bytes"
	"context"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/kercre123/wire-pod/chipper/pkg/logger"
)

// The interns' Cozmos (settings: cozmos): each intern's own robot body. Each Cozmo is reached
// through its bridge - the machine on its Wi-Fi - where the stay-connected helper (cozmo_keep.py,
// the Cozmo's wake call) keeps it connected and awake. The interns' quiet check finds them; a
// found intern's voice plays on his Cozmo with the Cozmo effect (his page bubble keeps its timing,
// its page sound muted) - not found, his voice plays on the page as always.

var gopodCozmos = struct {
	sync.Mutex
	up     map[string]string        // intern -> bridge, found by the last check
	busy   map[string]*sync.Mutex   // intern -> one sound at a time on his Cozmo
	synced map[string]bool          // bridge -> its helper is this build's
	how    map[string]gopodCozmoHow // intern -> how his Cozmo is, by the checks
}{up: map[string]string{}, busy: map[string]*sync.Mutex{}, synced: map[string]bool{}, how: map[string]gopodCozmoHow{}}

// gopodCozmoChecking: a check is running (the watch starts the next one only after it ends).
var gopodCozmoChecking atomic.Bool

var gopodCozmoSSH = []string{"-o", "BatchMode=yes", "-o", "ConnectTimeout=6", "-o", "StrictHostKeyChecking=no", "-o", "UserKnownHostsFile=/dev/null", "-o", "LogLevel=ERROR"}

// gopodCozmoBridges: each intern's Cozmo bridge, read from local_config (intern -> bridge).
func gopodCozmoBridges() map[string]string {
	cz := gopodBrobotsSettings.Cozmos
	out := map[string]string{}
	if len(cz.Hosts) == 0 || strings.TrimSpace(cz.LocalConfig) == "" {
		return out
	}
	b, err := os.ReadFile(gopodHomePath(cz.LocalConfig))
	if err != nil {
		return out
	}
	vals := map[string]string{}
	for _, line := range strings.Split(string(b), "\n") {
		if m := gopodScoutLineRe.FindStringSubmatch(line); m != nil {
			vals[m[1]] = m[2]
		}
	}
	for robot, key := range cz.Hosts {
		if intern := gopodRobotWearer(robot); intern != "" && vals[key] != "" {
			out[intern] = vals[key]
		}
	}
	return out
}

// gopodCozmoRun: a command on a bridge, its output.
func gopodCozmoRun(bridge, remote string, stdin []byte, limit time.Duration) (string, error) {
	if testing.Testing() { // tests never reach a real Cozmo
		return "", errors.New("no Cozmos in tests")
	}
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	cmd := gopodAsOperator(exec.CommandContext(ctx, "ssh", append(append([]string{}, gopodCozmoSSH...), bridge, remote)...))
	if stdin != nil {
		cmd.Stdin = bytes.NewReader(stdin)
	}
	out, err := cmd.CombinedOutput()
	return strings.TrimSpace(string(out)), err
}

// gopodCozmoSync: the bridge's helper is this build's tool, running - copied over and (re)started
// when it differs or isn't running. Once per bridge per run, unless it stops.
func gopodCozmoSync(bridge string) {
	cz := gopodBrobotsSettings.Cozmos
	tool := filepath.Join(gopodChipperRoot(), cz.Tool)
	data, err := os.ReadFile(tool)
	if err != nil {
		return
	}
	sum := md5.Sum(data)
	want := hex.EncodeToString(sum[:])
	dir := strings.TrimSpace(cz.RemoteDir)
	name := filepath.Base(tool)
	// the helper's own line, as a pattern that can't match these commands' own text ("[c]ozmo_keep.py serve";
	// the start says "$m", not the word)
	seek := "'[" + name[:1] + "]" + name[1:] + " serve'"
	have, _ := gopodCozmoRun(bridge, "md5sum "+dir+"/"+name+" 2>/dev/null | cut -d' ' -f1", nil, 15*time.Second)
	if have != want {
		if _, err := gopodCozmoRun(bridge, "mkdir -p "+dir+" && cat > "+dir+"/"+name, data, 20*time.Second); err != nil {
			return
		}
		_, _ = gopodCozmoRun(bridge, "pkill -f "+seek, nil, 10*time.Second)
	}
	_, _ = gopodCozmoRun(bridge, "pgrep -f "+seek+" >/dev/null || (m=serve; cd "+dir+"; setsid nohup python3 "+name+" $m > keep.log 2>&1 < /dev/null &)", nil, 15*time.Second)
	gopodCozmos.Lock()
	gopodCozmos.synced[bridge] = true
	gopodCozmos.Unlock()
}

// gopodCozmoCheck: the interns' quiet check of their Cozmos - a helper that's connected to its
// Cozmo is found; each change is logged once.
func gopodCozmoCheck() {
	bridges := gopodCozmoBridges()
	cz := gopodBrobotsSettings.Cozmos
	name := filepath.Base(cz.Tool)
	found := map[string]string{}
	for intern, bridge := range bridges {
		gopodCozmos.Lock()
		synced := gopodCozmos.synced[bridge]
		gopodCozmos.Unlock()
		if !synced {
			gopodCozmoSync(bridge)
		}
		out, err := gopodCozmoRun(bridge, "python3 "+strings.TrimSpace(cz.RemoteDir)+"/"+name+" status; "+gopodT95TempCmd, nil, 15*time.Second)
		out = gopodT95Heat(intern, out)
		if strings.Contains(out, "COZMO_NO_HELPER") {
			gopodCozmos.Lock()
			gopodCozmos.synced[bridge] = false // started again next check
			gopodCozmos.Unlock()
		}
		if err == nil && strings.HasPrefix(out, "COZMO_UP") {
			found[intern] = bridge
		}
		if who, line := gopodCozmoReading(intern, out, time.Now()); line != "" {
			go gopodCozmoWarn(intern, who, line)
		}
	}
	gopodCozmos.Lock()
	defer gopodCozmos.Unlock()
	var interns []string
	for i := range bridges {
		interns = append(interns, i)
	}
	for i := range gopodCozmos.up {
		if _, ok := bridges[i]; !ok {
			interns = append(interns, i)
		}
	}
	sort.Strings(interns)
	for _, i := range interns {
		_, was := gopodCozmos.up[i]
		_, now := found[i]
		if was != now {
			state := "not found - his voice on the page"
			if now {
				state = "found - his voice on his Cozmo"
				if !gopodSongRunning() {
					go gopodCozmoLook("open") // waits for this check to finish
				}
			}
			logger.Println("GOPOD_COZMO " + i + ": " + state)
		}
	}
	gopodCozmos.up = found
}

// gopodCozmoFor: the intern (as the settings name him) and his Cozmo's bridge, when this voice is
// an intern whose Cozmo was found - else "".
func gopodCozmoFor(host string) (string, string) {
	gopodCozmos.Lock()
	defer gopodCozmos.Unlock()
	for i, bridge := range gopodCozmos.up {
		if strings.EqualFold(strings.TrimSpace(host), i) {
			return i, bridge
		}
	}
	return "", ""
}

// gopodCozmoLook: a show moment's look on every found Cozmo's eyes (settings: cozmos.looks, moment ->
// "look" or "look seconds" - the helper's looks; a moment left out changes nothing).
func gopodCozmoLook(moment string) {
	cz := gopodBrobotsSettings.Cozmos
	look := strings.TrimSpace(cz.Looks[moment])
	if look == "" {
		return
	}
	gopodCozmos.Lock()
	defer gopodCozmos.Unlock()
	for intern, bridge := range gopodCozmos.up {
		go func(intern, bridge string) {
			out, _ := gopodCozmoRun(bridge, "python3 "+strings.TrimSpace(cz.RemoteDir)+"/"+filepath.Base(cz.Tool)+" look "+look, nil, 15*time.Second)
			logger.Println("GOPOD_COZMO " + intern + " eyes " + moment + ": " + out)
		}(intern, bridge)
	}
}

// gopodCozmoMouth: the mouth's shapes through a voice file (the voice worker's letters, in its .words.json) - "" when it has none.
func gopodCozmoMouth(file string) string {
	var made struct {
		Mouth string `json:"mouth"`
	}
	b, err := os.ReadFile(strings.TrimSuffix(file, ".wav") + ".words.json")
	if err != nil || json.Unmarshal(b, &made) != nil || strings.Trim(made.Mouth, "RMFAEOLT") != "" {
		return ""
	}
	return made.Mouth
}

// gopodCozmoVoice: a voice file with the Cozmo effect (settings: cozmos pitch_cents, fx_chain) - the
// same length, so the bubble's timing holds; 22,050 Hz mono, as the Cozmo plays it.
func gopodCozmoVoice(file string) ([]byte, error) {
	cz := gopodBrobotsSettings.Cozmos
	// sox runs as the operator: it makes the file itself (a file root made first, it couldn't write)
	tmp := filepath.Join(os.TempDir(), "gopod_cozmo_"+strconv.FormatInt(time.Now().UnixNano(), 36)+".wav")
	defer os.Remove(tmp)
	args := []string{file, "-r", "22050", "-c", "1", "-b", "16", tmp, "pitch", strconv.FormatFloat(cz.PitchCents, 'f', -1, 64)}
	args = append(args, strings.Fields(cz.FxChain)...)
	args = append(args, "norm", "-1")
	if out, err := gopodAsOperator(exec.Command("sox", args...)).CombinedOutput(); err != nil {
		return nil, errors.New(err.Error() + " " + strings.TrimSpace(string(out)))
	}
	return os.ReadFile(tmp)
}

func init() {
	// A Cozmo's line in its wearer's voice: who wears the robot (his persona card), his voice (made once,
	// kept), the Cozmo effect. The wav back, its mouth shapes in X-Gopod-Mouth.
	http.HandleFunc("/api-sdk/gopod_cozmo_line", func(w http.ResponseWriter, r *http.Request) {
		robot, text := strings.TrimSpace(r.FormValue("robot")), strings.TrimSpace(r.FormValue("text"))
		who := gopodRobotWearer(robot)
		if who == "" || text == "" {
			http.Error(w, "nobody wears "+robot+", or no text", http.StatusNotFound)
			return
		}
		page, _, ok := gopodReporterFile(who, text)
		if !ok {
			http.Error(w, who+"'s voice isn't ready", http.StatusServiceUnavailable)
			return
		}
		file := gopodScoutFile(page)
		wav, err := gopodCozmoVoice(file)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("X-Gopod-Mouth", gopodCozmoMouth(file))
		w.Header().Set("Content-Type", "audio/wav")
		w.Write(wav)
	})
}

// gopodCozmoSay plays a voice file on his Cozmo so it's heard at "at" (when the page plays it): the
// Cozmo effect on the page's voice, then the helper plays it.
func gopodCozmoSay(intern, bridge, file string, at time.Time) {
	cz := gopodBrobotsSettings.Cozmos
	wav, err := gopodCozmoVoice(file)
	if err != nil {
		logger.Println("GOPOD_COZMO " + intern + ": no Cozmo voice (" + err.Error() + ")")
		return
	}
	if wait := time.Until(at.Add(-gopodSecondsToDuration(cz.LeadInSeconds))); wait > 0 {
		time.Sleep(wait)
	}
	gopodCozmos.Lock()
	m := gopodCozmos.busy[intern]
	if m == nil {
		m = &sync.Mutex{}
		gopodCozmos.busy[intern] = m
	}
	gopodCozmos.Unlock()
	m.Lock()
	defer m.Unlock()
	out, err := gopodCozmoRun(bridge, "python3 "+strings.TrimSpace(cz.RemoteDir)+"/"+filepath.Base(cz.Tool)+" play "+gopodCozmoMouth(file), wav, 3*time.Minute)
	if err != nil {
		logger.Println("GOPOD_COZMO " + intern + ": not played (" + err.Error() + ") " + out)
		return
	}
	logger.Println("GOPOD_COZMO " + intern + ": " + out)
}
