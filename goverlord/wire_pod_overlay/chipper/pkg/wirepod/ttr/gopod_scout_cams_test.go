package wirepod_ttr

import (
	"bytes"
	"encoding/binary"
	"testing"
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
