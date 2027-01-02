// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_scout_cams.go
package wirepod_ttr

// The scout-cams page (webroot/scout-cams.html): each Scout's camera and the RunCam live, and the
// selected one's latest picture through the Edge TPU with the objects' boxes. One reader per camera
// (a Scout: scouts.cams.view_tool; the RunCam: ffmpeg), shared by everyone watching; it stops when
// nobody has watched for scouts.cams.idle_stop_seconds. Read-only: nothing on a Scout moves or changes.

import (
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type gopodScoutCam struct {
	sync.Mutex
	robot   string
	frame   []byte
	at      time.Time // when the frame came
	seen    time.Time // when someone last watched
	running bool
	status  string
	subs    map[chan []byte]bool
}

var gopodScoutCams = struct {
	sync.Mutex
	cams map[string]*gopodScoutCam
}{cams: map[string]*gopodScoutCam{}}

type gopodScoutTPUResult struct {
	Scout   string   `json:"scout"`
	Name    string   `json:"name"`
	Live    bool     `json:"live"`
	Frame   string   `json:"frame"`
	Objects []string `json:"objects"`
	Status  string   `json:"status"`
	At      string   `json:"at"`
}

func init() {
	http.HandleFunc("/api-sdk/gopod_scout_cam", gopodScoutCamStream)
	http.HandleFunc("/api-sdk/gopod_scout_tpu", gopodScoutCamTPU)
	http.HandleFunc("/api-sdk/gopod_scout_cam_state", gopodScoutCamState)
	http.HandleFunc("/api-sdk/gopod_scout_cams", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(gopodScoutCamsPage())
	})
}

// gopodRunCam: the RunCam's id - the third camera, after the Scouts; its name on the page is the
// card's (scout_cams.runcam, system-texts.md), as are all the page's words.
const gopodRunCam = "RunCam"

// gopodScoutCamName: "Scout 1 (INTEL 404 PNFH)" - the Scout and its guard, from his card.
func gopodScoutCamName(robot string) string {
	if robot == gopodRunCam {
		return gopodSystemText("scout_cams.runcam")
	}
	if guard := gopodRobotWearer(robot); guard != "" {
		return robot + " (" + guard + ")"
	}
	return robot
}

// gopodScoutCamsPage: what the page needs - the Scouts, named, and its timing (scouts.cams).
func gopodScoutCamsPage() map[string]any {
	cams := gopodBrobotsSettings.Scouts.Cams
	var robots []string
	for robot := range gopodBrobotsSettings.Scouts.Hosts {
		robots = append(robots, robot)
	}
	sort.Strings(robots)
	var scouts []map[string]string
	if cams.RunCam.Device != "" {
		robots = append(robots, gopodRunCam)
	}
	for _, robot := range robots {
		scouts = append(scouts, map[string]string{"scout": robot, "name": gopodScoutCamName(robot)})
	}
	return map[string]any{"scouts": scouts, "live_fps": cams.LiveFPS, "fps_min": cams.FPSMin, "fps_max": cams.FPSMax,
		"tpu_every_seconds": cams.TPUEverySeconds, "state_every_seconds": cams.StateEverySeconds, "texts": GopodSystemTexts("scout_cams.")}
}

// gopodScoutCamAddr: a Scout's address from local_config, "" when it has none.
func gopodScoutCamAddr(robot string) string {
	key := gopodBrobotsSettings.Scouts.Hosts[robot]
	if key == "" {
		return ""
	}
	return gopodScoutLocalValues()[key]
}

// gopodScoutCamFor: the Scout's camera, marked watched - started if it isn't running.
func gopodScoutCamFor(robot string) (*gopodScoutCam, error) {
	_, scout := gopodBrobotsSettings.Scouts.Hosts[robot]
	if !scout && !(robot == gopodRunCam && gopodBrobotsSettings.Scouts.Cams.RunCam.Device != "") {
		return nil, fmt.Errorf("%s", gopodSystemText("scout_cams.no_camera", "camera", robot))
	}
	gopodScoutCams.Lock()
	c := gopodScoutCams.cams[robot]
	if c == nil {
		c = &gopodScoutCam{robot: robot, subs: map[chan []byte]bool{}}
		gopodScoutCams.cams[robot] = c
	}
	gopodScoutCams.Unlock()
	c.Lock()
	c.seen = time.Now()
	start := !c.running
	if start {
		c.running, c.status = true, gopodSystemText("scout_cams.starting")
	}
	c.Unlock()
	if start {
		go c.read()
	}
	return c, nil
}

func (c *gopodScoutCam) setStatus(s string) {
	c.Lock()
	c.status = s
	c.Unlock()
}

// gopodScoutCamCommand: what reads the camera - a Scout's view tool (each picture after its
// length: sized), or ffmpeg on the RunCam (whole pictures one after another).
func gopodScoutCamCommand(ctx context.Context, robot string) (*exec.Cmd, bool, error) {
	cams := gopodBrobotsSettings.Scouts.Cams
	if robot == gopodRunCam {
		rc := cams.RunCam
		found, _ := filepath.Glob(rc.Device)
		if len(found) == 0 {
			return nil, false, fmt.Errorf("%s", gopodSystemText("scout_cams.not_plugged_in"))
		}
		args := []string{"-hide_banner", "-loglevel", "error", "-f", "v4l2", "-input_format", "mjpeg",
			"-video_size", fmt.Sprintf("%dx%d", rc.Width, rc.Height), "-framerate", strconv.Itoa(rc.FPS), "-i", found[0]}
		if cams.VideoWidth > 0 && cams.VideoHeight > 0 {
			args = append(args, "-vf", fmt.Sprintf("scale=%d:%d", cams.VideoWidth, cams.VideoHeight))
		}
		args = append(args, "-q:v", "5", "-f", "image2pipe", "-c:v", "mjpeg", "pipe:1")
		return gopodAsOperator(exec.CommandContext(ctx, "ffmpeg", args...)), false, nil
	}
	addr := gopodScoutCamAddr(robot)
	if addr == "" {
		return nil, false, fmt.Errorf("%s", gopodSystemText("scout_cams.no_address", "camera", robot))
	}
	args := []string{filepath.Join(gopodChipperRoot(), cams.ViewTool), addr, "sized"}
	if cams.FromVideo && cams.VideoWidth > 0 && cams.VideoHeight > 0 {
		args = append(args, "h264", fmt.Sprintf("%dx%d", cams.VideoWidth, cams.VideoHeight))
	}
	return gopodAsOperator(exec.CommandContext(ctx, "python3", args...)), true, nil
}

// gopodScoutCamPictures: each picture from the reader, to keep. Sized: after its length; not:
// ffmpeg's own pictures, which hold no thumbnails, so the first end mark ends one.
func gopodScoutCamPictures(out io.Reader, sized bool, keep func([]byte)) {
	r := bufio.NewReaderSize(out, 1<<20)
	if sized {
		head := make([]byte, 4)
		for {
			if _, err := io.ReadFull(r, head); err != nil {
				return
			}
			n := binary.LittleEndian.Uint32(head)
			if n == 0 || n > 16<<20 {
				return
			}
			pic := make([]byte, n)
			if _, err := io.ReadFull(r, pic); err != nil {
				return
			}
			keep(pic)
		}
	}
	var buf []byte
	chunk := make([]byte, 1<<16)
	for {
		n, err := r.Read(chunk)
		buf = append(buf, chunk[:n]...)
		for {
			i := bytes.Index(buf, []byte{0xff, 0xd8})
			if i < 0 {
				break
			}
			j := bytes.Index(buf[i+2:], []byte{0xff, 0xd9})
			if j < 0 {
				buf = buf[i:]
				break
			}
			end := i + 2 + j + 2
			keep(append([]byte(nil), buf[i:end]...))
			buf = buf[end:]
		}
		if len(buf) > 16<<20 {
			buf = nil // no end mark in 16 MB: not a picture
		}
		if err != nil {
			return
		}
	}
}

// read: the camera's pictures from its reader; every one kept as the latest and sent to those
// watching.
func (c *gopodScoutCam) read() {
	defer func() {
		c.Lock()
		c.running = false
		c.Unlock()
	}()
	cams := gopodBrobotsSettings.Scouts.Cams
	idle := gopodSecondsToDuration(cams.IdleStopSeconds)
	if idle <= 0 {
		idle = 15 * time.Second
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	cmd, sized, err := gopodScoutCamCommand(ctx, c.robot)
	if err != nil {
		c.setStatus(err.Error())
		return
	}
	out, err := cmd.StdoutPipe()
	if err == nil {
		err = cmd.Start()
	}
	if err != nil {
		c.setStatus(gopodSystemText("scout_cams.did_not_start", "camera", c.robot, "error", err.Error()))
		return
	}
	defer cmd.Wait()
	go func() { // nobody watching: the camera stops
		for ctx.Err() == nil {
			time.Sleep(time.Second)
			c.Lock()
			quiet := time.Since(c.seen) > idle
			c.Unlock()
			if quiet {
				cancel()
			}
		}
	}()
	live := gopodSystemText("scout_cams.live")
	gopodScoutCamPictures(out, sized, func(pic []byte) {
		c.Lock()
		c.frame, c.at, c.status = pic, time.Now(), live
		for ch := range c.subs {
			select {
			case ch <- pic:
			default: // that viewer is still on the last one
			}
		}
		c.Unlock()
	})
	if ctx.Err() != nil {
		c.setStatus(gopodSystemText("scout_cams.nobody_watching"))
	} else {
		c.setStatus(gopodSystemText("scout_cams.stopped_sending", "camera", c.robot))
	}
}

// gopodScoutCamStream: a Scout's camera as a motion-JPEG stream, at most fps pictures a second
// (the page's choice; scouts.cams.live_fps when it has none).
func gopodScoutCamStream(w http.ResponseWriter, r *http.Request) {
	c, err := gopodScoutCamFor(r.FormValue("scout"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	ch := make(chan []byte, 1)
	c.Lock()
	c.subs[ch] = true
	c.Unlock()
	defer func() {
		c.Lock()
		delete(c.subs, ch)
		c.Unlock()
	}()
	gap := time.Duration(0)
	fps := gopodBrobotsSettings.Scouts.Cams.LiveFPS
	if asked, err := strconv.ParseFloat(r.FormValue("fps"), 64); err == nil && asked > 0 {
		fps = asked
	}
	if cams := gopodBrobotsSettings.Scouts.Cams; cams.FPSMax > 0 {
		fps = math.Max(cams.FPSMin, math.Min(cams.FPSMax, fps)) // the fps box's own range
	}
	if fps > 0 {
		gap = time.Duration(float64(time.Second) / fps)
	}
	const boundary = "gopodframe"
	w.Header().Set("Content-Type", "multipart/x-mixed-replace; boundary="+boundary)
	w.Header().Set("Cache-Control", "no-store")
	flusher, _ := w.(http.Flusher)
	var last time.Time
	for {
		select {
		case <-r.Context().Done():
			return
		case pic := <-ch:
			if time.Since(last) < gap {
				continue // held to live_fps
			}
			last = time.Now()
			c.Lock()
			c.seen = last
			c.Unlock()
			if _, err := fmt.Fprintf(w, "--%s\r\nContent-Type: image/jpeg\r\nContent-Length: %d\r\n\r\n", boundary, len(pic)); err != nil {
				return
			}
			if _, err := w.Write(append(pic, '\r', '\n')); err != nil {
				return
			}
			if flusher != nil {
				flusher.Flush()
			}
		case <-time.After(3 * time.Second):
			gopodScoutCamFor(c.robot) // still watched: a camera that stopped starts again
		}
	}
}

// gopodScoutCamState: is the camera sending (a picture in the last live_within_seconds), and its
// status line - the page shows the camera, or its placeholder with that line. It only asks: the
// camera is started by its stream.
func gopodScoutCamState(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	robot := r.FormValue("scout")
	res := map[string]any{"scout": robot, "live": false, "status": gopodSystemText("scout_cams.starting")}
	defer func() { json.NewEncoder(w).Encode(res) }()
	gopodScoutCams.Lock()
	c := gopodScoutCams.cams[robot]
	gopodScoutCams.Unlock()
	if c == nil {
		return
	}
	within := gopodSecondsToDuration(gopodBrobotsSettings.Scouts.Cams.LiveWithinSeconds)
	if within <= 0 {
		within = 3 * time.Second
	}
	c.Lock()
	res["live"] = c.frame != nil && time.Since(c.at) < within
	res["status"] = c.status
	c.Unlock()
}

// gopodScoutCamTPU: the Scout's latest picture through the Edge TPU - the copy with the objects'
// boxes, and what they are.
func gopodScoutCamTPU(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	robot := r.FormValue("scout")
	res := gopodScoutTPUResult{Scout: robot, Name: gopodScoutCamName(robot)}
	defer func() { json.NewEncoder(w).Encode(res) }()
	c, err := gopodScoutCamFor(robot)
	if err != nil {
		res.Status = err.Error()
		return
	}
	c.Lock()
	pic, at, status := c.frame, c.at, c.status
	c.Unlock()
	if pic == nil || time.Since(at) > 5*time.Second {
		res.Status = status
		return
	}
	gopodMkdirAll(gopodVisualDir(), 0o755)
	file := filepath.Join(gopodVisualDir(), "scout_cam_"+strings.ReplaceAll(strings.ToLower(robot), " ", "_")+".jpg")
	if err := gopodWriteFile(file, pic, 0o644); err != nil {
		res.Status = gopodSystemText("scout_cams.not_saved", "error", err.Error())
		return
	}
	res.Live, res.At = true, at.Format("15:04:05")
	stamp := fmt.Sprintf("?t=%d", time.Now().UnixNano())
	res.Frame = "/visual/" + filepath.Base(file) + stamp
	objects, err := gopodQuickLookRun(file, false)
	if err != nil {
		res.Status = gopodSystemText("scout_cams.tpu_error", "error", err.Error())
		return
	}
	res.Objects, res.Status = objects, gopodSystemText("scout_cams.tpu_ok")
	if _, boxes := gopodQuickLookPictures(file); gopodFileExists(boxes) {
		if b, e := os.Stat(boxes); e == nil && time.Since(b.ModTime()) < 5*time.Second {
			res.Frame = "/visual/" + filepath.Base(boxes) + stamp
		}
	}
}
