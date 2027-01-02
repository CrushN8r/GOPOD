package wirepod_ttr

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"
)

// TestScoutCamPictures: the scout-cams page's pictures come out whole - a Scout's, each after its
// length, and ffmpeg's (the RunCam), one after another, even split across reads.
func TestScoutCamPictures(t *testing.T) {
	a := []byte{0xff, 0xd8, 1, 2, 3, 0xff, 0xd9}
	b := []byte{0xff, 0xd8, 4, 5, 0xff, 0xd9}
	var sized bytes.Buffer
	for _, p := range [][]byte{a, b} {
		binary.Write(&sized, binary.LittleEndian, uint32(len(p)))
		sized.Write(p)
	}
	var plain bytes.Buffer
	plain.Write([]byte{9, 9}) // a part picture before the first start mark is dropped
	plain.Write(a)
	plain.Write(b)
	for name, c := range map[string]struct {
		in    *bytes.Buffer
		sized bool
	}{"sized": {&sized, true}, "plain": {&plain, false}} {
		var got [][]byte
		gopodScoutCamPictures(c.in, c.sized, func(p []byte) { got = append(got, p) })
		if len(got) != 2 || !bytes.Equal(got[0], a) || !bytes.Equal(got[1], b) {
			t.Errorf("%s: got %v, want the two pictures whole", name, got)
		}
	}
}

// TestScoutCamState: a camera is live only with a picture in the last live_within_seconds - else
// the page shows its placeholder with the camera's status line.
func TestScoutCamState(t *testing.T) {
	ask := func(robot string) map[string]any {
		rec := httptest.NewRecorder()
		gopodScoutCamState(rec, httptest.NewRequest("GET", "/api-sdk/gopod_scout_cam_state?scout="+url.QueryEscape(robot), nil))
		var got map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatalf("%s: %v", robot, err)
		}
		return got
	}
	if got := ask("No Such Cam"); got["live"] != false {
		t.Fatalf("a camera never started should show its placeholder: %v", got)
	}
	c := &gopodScoutCam{robot: "Test Cam", subs: map[chan []byte]bool{}, frame: []byte{1}, at: time.Now(), status: "sending"}
	gopodScoutCams.Lock()
	gopodScoutCams.cams["Test Cam"] = c
	gopodScoutCams.Unlock()
	defer func() {
		gopodScoutCams.Lock()
		delete(gopodScoutCams.cams, "Test Cam")
		gopodScoutCams.Unlock()
	}()
	if got := ask("Test Cam"); got["live"] != true || got["status"] != "sending" {
		t.Fatalf("a fresh picture is live: %v", got)
	}
	c.Lock()
	c.at, c.status = time.Now().Add(-time.Minute), "stopped"
	c.Unlock()
	if got := ask("Test Cam"); got["live"] != false || got["status"] != "stopped" {
		t.Fatalf("an old picture shows the placeholder and why: %v", got)
	}
}
