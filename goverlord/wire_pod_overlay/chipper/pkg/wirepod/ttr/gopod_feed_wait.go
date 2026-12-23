// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_feed_wait.go
package wirepod_ttr

import (
	"os"
	"strings"
	"time"
)

// gopodFeedLastID: the newest feed line's id.
func gopodFeedLastID() int {
	gopodChatFeed.Lock()
	defer gopodChatFeed.Unlock()
	if n := len(gopodChatFeed.events); n > 0 {
		return gopodChatFeed.events[n-1].ID
	}
	return 0
}

// gopodPagePlayedUpTo: how far the page has played this boot's feed.
func gopodPagePlayedUpTo() int {
	gopodChatFeed.Lock()
	defer gopodChatFeed.Unlock()
	return gopodPagePlayedTo
}

// gopodWaitPage: until the page has played id (or max).
func gopodWaitPage(id int, max time.Duration) {
	if gopodRunCheckSilent() {
		return
	}
	for end := time.Now().Add(max); time.Now().Before(end); time.Sleep(250 * time.Millisecond) {
		if gopodPagePlayedUpTo() >= id {
			return
		}
	}
}

// gopodWaitQuiet: until the feed has had no new line for quiet and the page has played it all (or max).
func gopodWaitQuiet(quiet, max time.Duration) {
	last, since := gopodFeedLastID(), time.Now()
	for end := time.Now().Add(max); time.Now().Before(end); time.Sleep(500 * time.Millisecond) {
		if id := gopodFeedLastID(); id != last {
			last, since = id, time.Now()
			continue
		}
		if time.Since(since) >= quiet && (gopodRunCheckSilent() || gopodPagePlayedUpTo() >= last) {
			return
		}
	}
}

// gopodPersonaNick: a persona's nickname (its card), else its call name.
func gopodPersonaNick(who string) string {
	if n := strings.TrimSpace(gopodBrobotsSettings.HostPersonas[who].Nickname); n != "" {
		return n
	}
	return gopodCallName(who)
}

// gopodAssignedTo: who a job folder's head card assigns the job to ("- **assigned to:** Brobot 1,
// DOC") - the company assigns, the persona cards stay in their own folder.
func gopodAssignedTo(headCard string) []string {
	data, err := os.ReadFile(headCard)
	if err != nil {
		return nil
	}
	var out []string
	for _, line := range strings.Split(string(data), "\n") {
		t := strings.TrimSpace(line)
		if t == "---" {
			break
		}
		if k, v, ok := gopodTopicHeadKV(t); ok && k == "assigned to" {
			for _, n := range strings.Split(v, ",") {
				if n = strings.TrimSpace(n); n != "" {
					out = append(out, n)
				}
			}
		}
	}
	return out
}

// gopodIsPersonaCard: a persona's own card - its head has a nickname - wherever it sits.
func gopodIsPersonaCard(path string) bool {
	head, _ := gopodPersonaProfileReadFile(path)
	return strings.TrimSpace(head["nickname"]) != ""
}

// ## EOF
