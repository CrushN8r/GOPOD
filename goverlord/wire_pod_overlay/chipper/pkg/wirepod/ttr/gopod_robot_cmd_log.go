// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_robot_cmd_log.go
package wirepod_ttr

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/fforchino/vector-go-sdk/pkg/vector"
	"github.com/fforchino/vector-go-sdk/pkg/vectorpb"
	"github.com/kercre123/wire-pod/chipper/pkg/logger"
)

// gopodRobotCmds: the robot commands going (a say, a move) and when the last one was sent or done -
// a Brobot still talking isn't quiet (the tour loop's quiet wait).
var gopodRobotCmds struct {
	sync.Mutex
	going int
	last  time.Time
}

func gopodRobotCmdMark(delta int) {
	gopodRobotCmds.Lock()
	defer gopodRobotCmds.Unlock()
	if gopodRobotCmds.going += delta; gopodRobotCmds.going < 0 {
		gopodRobotCmds.going = 0
	}
	gopodRobotCmds.last = time.Now()
}

// gopodRobotsBusy: a robot command going (one stuck a minute no longer counts), or one just done.
func gopodRobotsBusy() bool {
	gopodRobotCmds.Lock()
	defer gopodRobotCmds.Unlock()
	since := time.Since(gopodRobotCmds.last)
	return (gopodRobotCmds.going > 0 && since < time.Minute) || since < time.Second
}

func gopodRobotCmdSend(robot *vector.Vector, what string) time.Time {
	gopodRobotCmdMark(1)
	logger.Println("GOPOD_ROBOT_CMD " + gopodBrobotName(robot.Cfg.SerialNo) + " send " + what + gopodBatteryNote(robot.Cfg.SerialNo))
	return time.Now()
}

// gopodBatteryNote: the Brobot's last battery reading (battery watch) and how old it is, e.g.
func gopodBatteryNote(esn string) string {
	gopodBatteryLast.Lock()
	defer gopodBatteryLast.Unlock()
	text, at := gopodBatteryLast.text[esn], gopodBatteryLast.at[esn]
	if text == "" {
		return " [battery: no reading yet]"
	}
	return fmt.Sprintf(" [%s, %s ago]", text, time.Since(at).Round(time.Minute))
}

func gopodRobotCmdDone(robot *vector.Vector, what string, sent time.Time, err error) {
	gopodRobotCmdMark(-1)
	line := fmt.Sprintf("GOPOD_ROBOT_CMD %s done %s took=%dms", gopodBrobotName(robot.Cfg.SerialNo), what, time.Since(sent).Milliseconds())
	if err != nil {
		line += " err=" + err.Error()
	}
	line += gopodBatteryNote(robot.Cfg.SerialNo)
	logger.Println(line)
}

func gopodLogPlayAnimation(robot *vector.Vector, ctx context.Context, req *vectorpb.PlayAnimationRequest) (*vectorpb.PlayAnimationResponse, error) {
	what := "anim " + req.GetAnimation().GetName()
	esn := robot.Cfg.SerialNo
	gopodAnimationPlaying(esn, 1)
	defer gopodAnimationPlaying(esn, -1)
	sent := gopodRobotCmdSend(robot, what)
	resp, err := robot.Conn.PlayAnimation(ctx, req)
	gopodRobotCmdDone(robot, what, sent, err)
	return resp, err
}

// The animations playing on each robot (gopodAnimationWaitDone).
var gopodAnimations = struct {
	sync.Mutex
	playing map[string]int
}{playing: map[string]int{}}

func gopodAnimationPlaying(esn string, delta int) {
	gopodAnimations.Lock()
	defer gopodAnimations.Unlock()
	if gopodAnimations.playing[esn] += delta; gopodAnimations.playing[esn] < 0 {
		gopodAnimations.playing[esn] = 0 // a late done after the hang guard cleared it
	}
}

// gopodAnimationWaitDone: before a reply's next animation, wait until the robot has reported the
// one before it done (its PlayAnimation call has returned, failed or not) - never past
// chat_moves.animation_done_most_seconds, the hang guard.
func gopodAnimationWaitDone(esn string) {
	deadline := time.Now().Add(gopodSecondsToDuration(gopodBrobotsSettings.ChatMoves.AnimationDoneMostSeconds))
	waited := time.Now()
	for {
		gopodAnimations.Lock()
		playing := gopodAnimations.playing[esn]
		if playing > 0 && !time.Now().Before(deadline) {
			gopodAnimations.playing[esn] = 0
			gopodAnimations.Unlock()
			logger.Println("GOPOD_ANIMATION_WAIT " + gopodBrobotName(esn) + " no done within animation_done_most_seconds - flag cleared")
			break
		}
		gopodAnimations.Unlock()
		if playing <= 0 {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if w := time.Since(waited); w >= 100*time.Millisecond {
		logger.Println(fmt.Sprintf("GOPOD_ANIMATION_WAIT %s waited %dms for the last animation's done", gopodBrobotName(esn), w.Milliseconds()))
	}
}

// GopodAnimationWaitDone: gopodAnimationWaitDone for a song (gopod_run action=anim_wait) - how long
// it waited, in ms.
func GopodAnimationWaitDone(esn string) int64 {
	start := time.Now()
	gopodAnimationWaitDone(esn)
	return time.Since(start).Milliseconds()
}

// GopodVectorSay: the one way a Brobot speaks - chat, songs and scripted lines alike: his head up to at
// least level first (his face seen), then his own voice.
func GopodVectorSay(robot *vector.Vector, ctx context.Context, req *vectorpb.SayTextRequest) (*vectorpb.SayTextResponse, error) {
	return gopodLogSayText(robot, ctx, req)
}

// gopodVectorSpeakHead: radians - a Brobot speaks with his head at least level.
const gopodVectorSpeakHead = 0.0

var gopodVectorHeadChecked sync.Map // serial -> time.Time: his head checked for this speech (its sentences follow quickly)

// gopodVectorHeadUp: his head raised to level when it is lower (read from his own state; not read, left as it is).
func gopodVectorHeadUp(robot *vector.Vector) {
	esn := robot.Cfg.SerialNo
	if t, ok := gopodVectorHeadChecked.Load(esn); ok && time.Since(t.(time.Time)) < 5*time.Second {
		gopodVectorHeadChecked.Store(esn, time.Now())
		return
	}
	gopodVectorHeadChecked.Store(esn, time.Now())
	ctx, cancel := context.WithTimeout(context.Background(), 1500*time.Millisecond)
	defer cancel()
	strm, err := robot.Conn.EventStream(ctx, &vectorpb.EventRequest{ListType: &vectorpb.EventRequest_WhiteList{
		WhiteList: &vectorpb.FilterList{List: []string{"robot_state"}}}})
	if err != nil {
		return
	}
	for {
		resp, err := strm.Recv()
		if err != nil {
			return
		}
		if st := resp.GetEvent().GetRobotState(); st != nil {
			if st.GetHeadAngleRad() < gopodVectorSpeakHead-0.05 {
				what := fmt.Sprintf("head up to %.2f to speak (was %.2f)", gopodVectorSpeakHead, st.GetHeadAngleRad())
				sent := gopodRobotCmdSend(robot, what)
				_, err := robot.Conn.SetHeadAngle(context.Background(), &vectorpb.SetHeadAngleRequest{
					AngleRad: gopodVectorSpeakHead, MaxSpeedRadPerSec: 3, AccelRadPerSec2: 10, DurationSec: 0.3})
				gopodRobotCmdDone(robot, what, sent, err)
			}
			return
		}
	}
}

func gopodLogSayText(robot *vector.Vector, ctx context.Context, req *vectorpb.SayTextRequest) (*vectorpb.SayTextResponse, error) {
	gopodVectorHeadUp(robot)
	what := fmt.Sprintf("say %q", req.GetText())
	sent := gopodRobotCmdSend(robot, what)
	resp, err := robot.Conn.SayText(ctx, req)
	if err == nil && resp != nil {
		what += " state=" + resp.GetState().String()
	}
	gopodRobotCmdDone(robot, what, sent, err)
	return resp, err
}

func gopodLogMoveLift(robot *vector.Vector, ctx context.Context, req *vectorpb.MoveLiftRequest) (*vectorpb.MoveLiftResponse, error) {
	what := fmt.Sprintf("lift speed=%.2f", req.GetSpeedRadPerSec())
	sent := gopodRobotCmdSend(robot, what)
	resp, err := robot.Conn.MoveLift(ctx, req)
	gopodRobotCmdDone(robot, what, sent, err)
	return resp, err
}

func gopodLogMoveHead(robot *vector.Vector, ctx context.Context, req *vectorpb.MoveHeadRequest) (*vectorpb.MoveHeadResponse, error) {
	what := fmt.Sprintf("head speed=%.2f", req.GetSpeedRadPerSec())
	sent := gopodRobotCmdSend(robot, what)
	resp, err := robot.Conn.MoveHead(ctx, req)
	gopodRobotCmdDone(robot, what, sent, err)
	return resp, err
}

// gopodLogBControl is BControl with the request and the grant logged.
func gopodLogBControl(robot *vector.Vector, ctx context.Context, start, stop chan bool) {
	esn := robot.Cfg.SerialNo
	up := gopodNetworkUp(esn)
	if up {
		gopodRobotDown.Delete(esn) // each answer asks the robot again
	}
	sent := gopodRobotCmdSend(robot, "control")
	granted := make(chan bool)
	wait := gopodSecondsToDuration(gopodBrobotsSettings.RobotsOff.ControlWait)
	if !up && wait > 0 {
		wait = time.Millisecond // known off the network: no waiting for him
	}
	if GopodRobotsOff() || wait <= 0 {
		go func() {
			<-granted
			gopodRobotCmdDone(robot, "control granted", sent, nil)
			start <- true
		}()
		BControl(robot, ctx, granted, stop)
		return
	}
	// a robot that doesn't answer in robots_off.control_wait_seconds: this answer goes on as with
	// robots off for him - posted, in his page voice - with a silent note in his bubble, and the
	// queue moves on.
	inner := make(chan bool)
	go func() {
		select {
		case <-granted:
			gopodRobotCmdDone(robot, "control granted", sent, nil)
			start <- true
			gopodForwardStop(stop, inner)
		case <-time.After(wait):
			gopodRobotDown.Store(esn, true)
			brobot := gopodBrobotName(esn)
			logger.Println(fmt.Sprintf("GOPOD_ROBOT_CMD %s control not granted in %.0f s - this answer goes on without the robot", brobot, wait.Seconds()))
			s := gopodBrobotsSettings.RobotsOff
			if note := strings.TrimSpace(strings.ReplaceAll(s.DownNote, "{brobot}", brobot)); note != "" {
				gopodBubbleNotice(brobot, s.DownTitle, note)
			}
			start <- true
			go func() { <-granted }() // a late grant, not waited for
			gopodForwardStop(stop, inner)
		}
	}()
	BControl(robot, ctx, granted, inner)
}

// gopodForwardStop: the answer's release, passed to the control stream if it's still there to take
// it - a robot that never answered can't hold the answer's end.
func gopodForwardStop(stop, inner chan bool) {
	v := <-stop
	select {
	case inner <- v:
	case <-time.After(2 * time.Second):
	}
}

// gopodAnimationContext: the context for the native PlayAnimation calls (DoPlayAnimation/WI,
// kgsim_cmds.go).
func gopodAnimationContext() (context.Context, context.CancelFunc) {
	most := gopodSecondsToDuration(gopodBrobotsSettings.ChatMoves.AnimationDoneMostSeconds)
	if most <= 0 {
		return context.WithCancel(context.Background())
	}
	return context.WithTimeout(context.Background(), most)
}

// gopodLogBattery: one GOPOD_BATTERY line after each Brobot reply - volts, level, charging, on the
// charger.
func gopodLogBattery(robot *vector.Vector) {
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		name := gopodBrobotName(robot.Cfg.SerialNo)
		b, err := robot.Conn.BatteryState(ctx, &vectorpb.BatteryStateRequest{})
		if err != nil {
			logger.Println("GOPOD_BATTERY " + name + " unknown: " + err.Error())
			return
		}
		logger.Println(fmt.Sprintf("GOPOD_BATTERY %s volts=%.2f level=%s charging=%t on_charger=%t",
			name, b.GetBatteryVolts(), strings.TrimPrefix(b.GetBatteryLevel().String(), "BATTERY_LEVEL_"),
			b.GetIsCharging(), b.GetIsOnChargerPlatform()))
	}()
}

// gopodSoundOnPage: with sounds_on "page", a sound file is linked into the page's voice folder
// and put in the chat feed as a reporter-voice line, so the page plays it in its queue.
func gopodSoundOnPage(path string) bool {
	if gopodBrobotsSettings.SoundsOn != "page" {
		return false
	}
	GopodChatFeedAdd(gopodBrobotsSettings.ReporterVoices.Role, "/"+gopodBrobotsSettings.ReporterVoices.AudioFolder+"/"+filepath.Base(path))
	logger.Println("GOPOD_SOUND_PAGE " + filepath.Base(path))
	return true
}

func gopodSoundsToPage() {
	folder := gopodReporterAudioDir()
	files, _ := filepath.Glob(filepath.Join(gopodChipperRoot(), "sounds", "*.wav"))
	if found := gopodSongAudioFiles(); len(found) > 0 {
		files = append(files, found...)
	}
	for _, f := range gopodBrobotsSettings.PageSoundFiles {
		if !filepath.IsAbs(f) {
			f = filepath.Join(gopodChipperRoot(), f)
		}
		if _, err := os.Stat(f); err == nil {
			files = append(files, f)
		} else {
			logger.Println("GOPOD_SOUND_PAGE not found (private media not on this machine?): " + f)
		}
	}
	_ = gopodMkdirAll(folder, 0o755)
	for _, f := range files {
		if err := gopodSoundLink(f, filepath.Join(folder, filepath.Base(f))); err != nil {
			logger.Println("GOPOD_SOUND_PAGE link failed: " + err.Error())
		}
	}
	old, _ := filepath.Glob(filepath.Join(folder, "*.wav"))
	for _, entry := range old { // a link to a sound that's gone (a retired sound): taken away
		if _, err := os.Readlink(entry); err == nil {
			if _, err := os.Stat(entry); os.IsNotExist(err) {
				_ = os.Remove(entry)
			}
		}
	}
}

// gopodSoundLink: the page's entry for a sound is a link to its one source file (a song's own
// folder, the shared sounds folder) - never a copy, and never written through: an old copy or
// link is removed first, so the source stays untouched.
func gopodSoundLink(src, entry string) error {
	abs, err := filepath.Abs(src)
	if err != nil {
		return err
	}
	if cur, err := os.Readlink(entry); err == nil && cur == abs {
		return nil
	}
	if err := os.Remove(entry); err != nil && !os.IsNotExist(err) {
		return err
	}
	if err := os.Symlink(abs, entry); err != nil {
		return err
	}
	gopodOwn(entry)
	return nil
}
