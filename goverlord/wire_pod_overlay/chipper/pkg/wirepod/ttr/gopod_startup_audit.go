// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_startup_audit.go
package wirepod_ttr

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/kercre123/wire-pod/chipper/pkg/logger"
)

// The start-up audit (PLAYHEAD's job, startup_audit in the game's words): while the LLM warms, the
// game loads the playing field and asks itself every card's own game questions - the self-reinforcing
// part. What misses goes in the session folder; worse than the soft lock (locks/
// card_ranking_soft_lock.json), the guard says so.

// gopodRankCount: each card's game questions ("ask N" lines) through the facts look-up - how many find
// their own card first (or tie for first with it on different subjects - the "which one?" line asks), the
// ones that don't (where they land), and the ones tied for first.
func gopodRankCount() (found, total int, misses, ties []string) {
	defer gopodFlatCheckFresh()() // a new session: what earlier asks covered changes which cards an ask picks
	chapters, always, _ := gopodReadChaptersFolder()
	pathOf := map[string]string{}
	for _, tf := range always {
		pathOf[tf.Name] = filepath.Clean(strings.SplitN(tf.Path, "#", 2)[0])
	}
	for _, c := range chapters {
		for _, tf := range c.Topics {
			pathOf[tf.Name] = filepath.Clean(strings.SplitN(tf.Path, "#", 2)[0])
		}
	}
	rel := func(p string) string { r, _ := filepath.Rel(gopodRepoRoot(), p); return r }
	for _, q := range gopodBrobotsSettings.GameQuestions {
		want := pathOf[q.Topic]
		if want == "" {
			continue
		}
		total++
		hits := gopodLookupRank(q.Ask)
		ownTied := false // its own card tied first, on different subjects: the "which one?" line asks - a pass
		if len(hits) > 1 && hits[1].score == hits[0].score {
			var names []string
			for _, h := range hits {
				if h.score == hits[0].score {
					names = append(names, rel(h.card.Path))
					ownTied = ownTied || filepath.Clean(h.card.Path) == want
				}
			}
			ties = append(ties, q.Ask+"\t"+strings.Join(names, " = "))
			ownTied = ownTied && gopodBrobotsSettings.VagueAsks.OnTie && len(gopodLookupTieLabels(q.Ask)) >= 2
		}
		if ownTied {
			found++
			continue
		}
		got := gopodLookupChoose(hits, false)
		if len(got) > 0 && filepath.Clean(got[0].Path) == want {
			found++
			continue
		}
		landed := "(none)"
		if len(got) > 0 {
			landed = rel(got[0].Path)
		}
		misses = append(misses, fmt.Sprintf("%s\t%s\t-> %s", rel(want), q.Ask, landed))
	}
	sort.Strings(misses)
	return
}

// gopodRankLockMisses: the soft lock's misses (-1: no lock).
func gopodRankLockMisses() int {
	data, err := os.ReadFile(filepath.Join(gopodChipperRoot(), "gopod_probes", "locks", "card_ranking_soft_lock.json"))
	if err != nil {
		return -1
	}
	var lock struct {
		Misses int `json:"misses"`
	}
	if json.Unmarshal(data, &lock) != nil {
		return -1
	}
	return lock.Misses
}

// gopodStartupAudit: the audit, once per session start (never in a test).
func gopodStartupAudit() {
	if !gopodBrobotsSettings.StartupAudit.On || testing.Testing() {
		return
	}
	gopodStartupAuditIn(gopodSessionLogDir())
}

// gopodStartupAuditIn: the audit, its list written in dir ("" = only the log line); returns the line.
func gopodStartupAuditIn(dir string) string {
	sa := gopodBrobotsSettings.StartupAudit
	start := time.Now()
	found, total, misses, ties := gopodRankCount()
	var noWords []string
	for _, c := range gopodLookupCards() {
		if len(c.Words) == 0 {
			r, _ := filepath.Rel(gopodRepoRoot(), c.Path)
			noWords = append(noWords, r)
		}
	}
	sort.Strings(noWords)
	lock := gopodRankLockMisses()
	line := strings.NewReplacer("{found}", strconv.Itoa(found), "{total}", strconv.Itoa(total),
		"{misses}", strconv.Itoa(len(misses)), "{ties}", strconv.Itoa(len(ties)), "{no_words}", strconv.Itoa(len(noWords))).Replace(sa.SummaryText)
	logger.Println("GOPOD_AUDIT " + sa.Who + ": " + line + " (" + time.Since(start).Round(time.Millisecond).String() + ")")
	if dir != "" && sa.File != "" {
		var b strings.Builder
		b.WriteString("# " + sa.Who + "'s start-up audit\n\n" + line + "\n\n## Game questions that miss their card\n")
		for _, m := range misses {
			b.WriteString("- " + strings.ReplaceAll(m, "\t", " | ") + "\n")
		}
		b.WriteString("\n## Tied for first\n")
		for _, t := range ties {
			b.WriteString("- " + strings.ReplaceAll(t, "\t", " | ") + "\n")
		}
		b.WriteString("\n## Cards with no words line\n")
		for _, n := range noWords {
			b.WriteString("- " + n + "\n")
		}
		path := filepath.Join(dir, sa.File)
		if err := gopodWriteFile(path, []byte(b.String()), 0o644); err != nil {
			logger.Println("GOPOD_AUDIT " + err.Error())
		} else {
			_, uid, gid := gopodRecordRoot()
			gopodRecordChown(uid, gid, path)
		}
	}
	if lock >= 0 && len(misses) > lock && sa.WorseText != "" {
		worse := strings.NewReplacer("{more}", strconv.Itoa(len(misses)-lock), "{who}", sa.Who).Replace(sa.WorseText)
		go gopodGuardBuzz(gopodBrobot1ESN, worse)
	}
	return line
}

// ## EOF
