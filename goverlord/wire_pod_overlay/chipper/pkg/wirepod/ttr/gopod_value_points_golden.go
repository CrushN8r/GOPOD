// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_value_points_golden.go
package wirepod_ttr

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// gopodValuePointsNow: every topic's value points now, by id.
func gopodValuePointsNow() map[string]string {
	out := map[string]string{}
	for _, p := range gopodTopicRegistry() {
		facts, err := gopodReadTopicFacts(p.File)
		if err != nil {
			continue
		}
		_, points := gopodSplitPoints(string(facts))
		if len(points) == 0 {
			if w := strings.TrimSpace(string(facts)); w != "" {
				out[p.Name+"#1"] = w
			}
			continue
		}
		for i, line := range points {
			out[fmt.Sprintf("%s#%d", p.Name, i+1)] = strings.TrimSpace(gopodPointLine.ReplaceAllString(line, ""))
		}
	}
	return out
}

// gopodSystemValuePoints: "system-value-points [<topic>]" - the value points read live from the
// cards (git keeps their history; there is no lock).
func gopodSystemValuePoints(text string) string {
	f := strings.Fields(text)
	if len(f) > 1 && strings.EqualFold(f[1], "lock") {
		return gopodSystemText("value_points_golden.no_lock")
	}
	now := gopodValuePointsNow()
	if len(f) > 1 {
		var ids []string
		for id := range now {
			if strings.HasPrefix(id, f[1]+"#") {
				ids = append(ids, id)
			}
		}
		sort.Strings(ids)
		if len(ids) == 0 {
			return gopodSystemText("value_points_golden.no_topic_system_topic_lists", "arg1", f[1])
		}
		out := []string{fmt.Sprintf("%s - %d value points:", f[1], len(ids))}
		for _, id := range ids {
			out = append(out, "  "+id+"  "+gopodShort(now[id], 140))
		}
		return gopodJoinLines(out)
	}
	head := gopodSystemText("value_points_golden.head", "points", strconv.Itoa(len(now)), "topics", strconv.Itoa(len(gopodTopicRegistry())))
	return gopodJoinLines([]string{head, gopodSystemText("value_points_golden.how")})
}

// ## EOF
