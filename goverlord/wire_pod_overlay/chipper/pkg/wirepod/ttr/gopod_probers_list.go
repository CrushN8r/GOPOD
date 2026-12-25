// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_probers_list.go
package wirepod_ttr

import (
	"math/rand"
	"strings"
	"sync"
)

// gopodProberLast: each topic's last invite, so the next one differs (gopodProberFor).
var gopodProberLast = struct {
	sync.Mutex
	was map[string]string
}{was: map[string]string{}}

// gopodProberFor: an invite to a topic, shuffled - the card's own asks (ask N, read each session)
// for its points not said yet; a card with none gets one made live, in the speaking Brobot's own
// shapes first (probers_make.persona_shapes), then the shared ones; never the same twice running;
// "" with none.
func gopodProberFor(topic, esn string) string {
	gopodCoverage.Lock()
	said := map[int]bool{}
	for n, v := range gopodCoverageSaid[topic] {
		said[n] = v
	}
	gopodCoverage.Unlock()
	var pool []string
	asked, seen := false, map[string]bool{}
	for _, q := range gopodBrobotsSettings.GameQuestions {
		if q.Topic != topic {
			continue
		}
		asked = true
		if a := strings.TrimSpace(q.Ask); !said[q.Point] && a != "" && !seen[a] {
			seen[a] = true
			pool = append(pool, a)
		}
	}
	if !asked {
		pool = gopodProbesLive(topic, esn)
	}
	if len(pool) == 0 {
		return ""
	}
	gopodProberLast.Lock()
	defer gopodProberLast.Unlock()
	rand.Shuffle(len(pool), func(a, b int) { pool[a], pool[b] = pool[b], pool[a] })
	pick := pool[0]
	if pick == gopodProberLast.was[topic] && len(pool) > 1 {
		pick = pool[1]
	}
	gopodProberLast.was[topic] = pick
	return pick
}

// gopodProbesLive: an invite for each of a topic's core value points not said yet, its shapes shuffled.
func gopodProbesLive(topic, esn string) []string {
	pm := gopodBrobotsSettings.ProbersMake
	chapters, _, _ := gopodReadChaptersFolder()
	for _, c := range chapters {
		for _, t := range c.Topics {
			if t.Name != topic {
				continue
			}
			pts, word, ok := gopodProbeTopic(t)
			if !ok {
				return nil
			}
			gopodCoverage.Lock()
			said := map[int]bool{}
			for n, v := range gopodCoverageSaid[topic] {
				said[n] = v
			}
			gopodCoverage.Unlock()
			mine := append([]string(nil), pm.PersonaShapes[gopodBrobotName(esn)]...)
			shared := append([]string(nil), pm.Shapes...)
			rand.Shuffle(len(mine), func(a, b int) { mine[a], mine[b] = mine[b], mine[a] })
			rand.Shuffle(len(shared), func(a, b int) { shared[a], shared[b] = shared[b], shared[a] })
			var out []string
			for i, p := range pts {
				if said[i+1] || !gopodCorePoint(topic, i+1) {
					continue
				}
				if q := gopodProbeFor(t, pts, i, p, word, append(mine, shared...)); q != "" {
					out = append(out, q)
				}
			}
			return out
		}
	}
	return nil
}

// ## EOF
