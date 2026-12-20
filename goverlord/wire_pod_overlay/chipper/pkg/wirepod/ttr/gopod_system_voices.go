// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_system_voices.go
package wirepod_ttr

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/kercre123/wire-pod/chipper/pkg/logger"
)

var gopodVoiceFileRE = regexp.MustCompile(`^[a-z]{2}_[a-z]+_(s\d+_)?[0-9a-f]{16}\.(wav|words\.json)$`)

// gopodVoiceAnyFileRE: every voice file the profiles and the archive look after - a made voice
// (pitched too, voice_tweaks) or a mic recording (op_mic_).
var gopodVoiceAnyFileRE = regexp.MustCompile(`^([a-z]{2}_[a-z]+_(s\d+_)?(p[+-]\d+_)?|op_mic_)[0-9a-f]{16}\.(wav|words\.json)$`)

func gopodVoicesBackupDir() string {
	return filepath.Join(gopodChipperRoot(), "webroot", "gopod_reporter_audio_backup")
}

// gopodVoicesNeeded: the scripted lines whose voice isn't made (or not timed by Vosk).
func gopodVoicesNeeded() []string {
	var out []string
	check := func(host, text string) {
		says := gopodSaysFor(host, text)
		if _, _, ok := gopodReporterCached(host, says); !ok {
			out = append(out, host+": "+gopodHeardShort(text))
		}
	}
	for _, l := range gopodReporterAllLines() {
		check(l.Host, l.Text)
	}
	for _, text := range gopodSystemLines() {
		if strings.TrimSpace(text) != "" {
			check(gopodBrobotsSettings.SignOff.SystemRole, text)
		}
	}
	return out
}

// gopodSystemVoicesRebuild: the answer to "system-voices-rebuild [go]".
func gopodSystemVoicesRebuild(text string) string {
	force := len(strings.Fields(text)) > 1 && strings.EqualFold(strings.Fields(text)[1], "go")
	var out []string
	problems, checked := gopodSystemCheckProblems()
	needed := gopodVoicesNeeded()
	if len(needed) > 0 {
		out = append(out, fmt.Sprintf("%d scripted lines need a voice (new, edited, or re-timing):", len(needed)))
		for i, n := range needed {
			if i == 8 {
				out = append(out, fmt.Sprintf("  ... %d more", len(needed)-8))
				break
			}
			out = append(out, "  "+n)
		}
	} else {
		out = append(out, "Every scripted line has its voice.")
	}
	if len(problems) > 0 && !force {
		out = append(out, gopodSystemText("system_voices.rebuild_paused", "problems", strconv.Itoa(len(problems)), "checked", strconv.Itoa(checked)))
		for i, p := range problems {
			if i == 8 {
				out = append(out, fmt.Sprintf("  ... %d more (system-check)", len(problems)-8))
				break
			}
			out = append(out, "  "+p)
		}
		out = append(out, "Fix them, or type \"system-voices-rebuild go\" to rebuild anyway.")
		return gopodJoinLines(out)
	}
	dir := gopodReporterAudioDir()
	entries, err := os.ReadDir(dir)
	if err != nil {
		return gopodSystemText("system_voices.system_voices_rebuild_the_voice", "error", err.Error())
	}
	backup := filepath.Join(gopodVoicesBackupDir(), time.Now().Format("20060102_150405"))
	if err := gopodMkdirAll(backup, 0o755); err != nil {
		return gopodSystemText("system_voices.system_voices_rebuild_no_backup", "error", err.Error())
	}
	moved := 0
	for _, e := range entries {
		if e.IsDir() || !gopodVoiceFileRE.MatchString(e.Name()) {
			continue
		}
		if os.Rename(filepath.Join(dir, e.Name()), filepath.Join(backup, e.Name())) == nil && strings.HasSuffix(e.Name(), ".wav") {
			moved++
		}
	}
	logger.Println(fmt.Sprintf("GOPOD_VOICES_REBUILD backed up %d voices to %s", moved, backup))
	out = append(out, gopodSystemText("system_voices.rebuild_ready", "moved", strconv.Itoa(moved)))
	return gopodJoinLines(out)
}

// gopodVoicesAtStart: the start's generation check is making the scripted lines.
var gopodVoicesAtStart atomic.Bool

// Voice kinds and keeping: each voice is noted as it's made - system (Goverlord's voice), scripted
// (made by the start's check or a playing script) or live (the Operator's lines, the managers'
// answers) - in voice_kinds.json beside the voices.
func gopodVoiceKindsPath() string {
	return filepath.Join(gopodReporterAudioDir(), "voice_kinds.json")
}

// gopodVoiceMade: a new playable voice - its profile (gopod_voice_profiles.go, its kind among the
// rest), its backup copy gone.
func gopodVoiceMade(host, file, text string) {
	name := filepath.Base(file)
	kind := "live"
	switch {
	case host == gopodBrobotsSettings.SignOff.SystemRole && host != "":
		kind = "system"
	case host == gopodOperatorVoiceHost:
		kind = "live"
	case gopodVoicesAtStart.Load():
		kind = "scripted"
	}
	gopodVoiceProfileMade(name, kind, host, gopodReporterVoice(host), text)
	backups, _ := filepath.Glob(filepath.Join(gopodVoicesBackupDir(), "*", name))
	for _, b := range backups {
		os.Remove(b)
		os.Remove(strings.TrimSuffix(b, ".wav") + ".words.json")
		if left, _ := os.ReadDir(filepath.Dir(b)); len(left) == 0 {
			os.Remove(filepath.Dir(b))
		}
	}
}

// gopodVoicesArchive: at the start, every voice not in use and not said for its kind's keep days
// moves to the archive with its word times.
func gopodVoicesArchive() {
	rv := gopodBrobotsSettings.ReporterVoices
	dir := gopodReporterAudioDir()
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	gopodReporterInUse.Lock()
	inUse := map[string]bool{}
	for k := range gopodReporterInUse.files {
		inUse[k] = true
	}
	gopodReporterInUse.Unlock()
	kinds := gopodVoiceProfileKinds()
	lastUsed := gopodVoiceProfileLastUsed()
	recent := gopodVoiceProfileRecentPlays(int(rv.LiveKeepDays + 0.999))
	keep := map[string]float64{"system": rv.OperatorKeepDays, "scripted": rv.ScriptedKeepDays, "live": rv.LiveKeepDays}
	texts, popular := gopodVoiceProfileTexts(), gopodAskedPopularAnswers()
	moved := 0
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".wav") || !gopodVoiceAnyFileRE.MatchString(name) || inUse[name] {
			continue
		}
		kind := kinds[name]
		if kind == "" {
			switch {
			case strings.HasPrefix(name, rv.SystemVoice+"_") && rv.SystemVoice != "":
				kind = "system"
			case strings.HasPrefix(name, rv.OperatorVoice+"_") && rv.OperatorVoice != "":
				kind = "live"
			default:
				kind = "scripted"
			}
		}
		days := keep[kind]
		if kind == "live" && days > 0 {
			// A live voice stays only while it's in use: played more than once in the last
			// live_keep_days days, checked at every start - or while it says a popular question's answer.
			if recent[name] >= rv.LiveMinPlays || gopodAskedKeepsVoice(popular, texts[name]) {
				continue
			}
			if os.Remove(filepath.Join(dir, name)) == nil {
				moved++
				gopodVoiceArchived(name)
				os.Remove(filepath.Join(dir, strings.TrimSuffix(name, ".wav")+".words.json"))
			}
			continue
		}
		info, err := e.Info()
		last := info.ModTime()
		if err == nil && lastUsed[name].After(last) {
			last = lastUsed[name]
		}
		if days <= 0 || err != nil || time.Since(last) < gopodSecondsToDuration(days*86400) {
			continue
		}
		if os.Remove(filepath.Join(dir, name)) == nil {
			moved++
			gopodVoiceArchived(name)
			os.Remove(filepath.Join(dir, strings.TrimSuffix(name, ".wav")+".words.json"))
		}
	}
	logger.Println(fmt.Sprintf("GOPOD_REPORTER_VOICES deleted %d voices past their keep days, kept %d in use", moved, len(inUse)))
}

// ## EOF
