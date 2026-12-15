// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_audio_levels.go
package wirepod_ttr

import (
	"context"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// gopodLoudnessFile: the operator's method on one sound - measured, turned to
// chat_audio.loudness_lufs, then held under chat_audio.normalize_db (half a dB lower for the
// limiter, so the true peak stays within it) - written to out (out may be in: it's replaced when
// done).
var gopodLoudnessFile = func(in, out string) error {
	ca := gopodBrobotsSettings.ChatAudio
	if ca.LoudnessLUFS == 0 {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	meter, _ := gopodAsOperator(exec.CommandContext(ctx, "ffmpeg", "-hide_banner", "-nostats", "-i", in, "-af", "ebur128", "-f", "null", "-")).CombinedOutput()
	gain := 0.0
	if m := gopodLoudnessIRE.FindAllSubmatch(meter, -1); len(m) > 0 {
		if lufs, err := strconv.ParseFloat(string(m[len(m)-1][1]), 64); err == nil && lufs > -60 {
			gain = ca.LoudnessLUFS - lufs
		}
	}
	if gain > 24 {
		gain = 24
	}
	limit := math.Pow(10, (ca.NormalizeDB-0.5)/20)
	if limit > 1 {
		limit = 1
	}
	if limit < 0.0625 {
		limit = 0.0625
	}
	if err := gopodMkdirAll(filepath.Dir(out), 0o755); err != nil {
		return err
	}
	tmp := out + ".tmp.wav"
	filter := fmt.Sprintf("volume=%.2fdB,alimiter=limit=%.4f:level=disabled:attack=5:release=50", gain, limit)
	if msg, err := gopodAsOperator(exec.CommandContext(ctx, "ffmpeg", "-hide_banner", "-loglevel", "error", "-y", "-i", in, "-af", filter, "-map_metadata", "-1", "-fflags", "+bitexact", "-flags:a", "+bitexact", "-c:a", "pcm_s16le", tmp)).CombinedOutput(); err != nil {
		os.Remove(tmp)
		return fmt.Errorf("ffmpeg: %v %s", err, strings.TrimSpace(string(msg)))
	}
	return os.Rename(tmp, out)
}

// gopodLoudnessIRE: the meter's integrated loudness line ("I: -18.6 LUFS").
var gopodLoudnessIRE = regexp.MustCompile(`I:\s+(-?[0-9.]+) LUFS`)

func gopodFileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// ## EOF
