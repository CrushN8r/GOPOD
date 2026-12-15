// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_song_story.go
package wirepod_ttr

import (
	"errors"
	"strings"
)

// gopodSongStory reads story.md: the text of each step, and each step's section.
func gopodSongStory(text string) (map[string]string, error) {
	texts := map[string]string{}
	step := ""
	inText := false
	for _, raw := range strings.Split(text, "\n") {
		line := strings.TrimSpace(raw)
		switch {
		case strings.HasPrefix(line, "## STEP "):
			step = strings.TrimSpace(strings.TrimPrefix(line, "## STEP "))
			if _, dup := texts[step]; dup {
				return nil, errors.New("story.md: step " + step + " twice")
			}
			texts[step] = ""
			inText = false
		case strings.HasPrefix(line, "#"):
			step, inText = "", false
		case step != "" && strings.HasPrefix(line, "> TEXT:"):
			texts[step] = strings.TrimSpace(strings.TrimPrefix(line, "> TEXT:"))
			inText = true
		case step != "" && strings.HasPrefix(line, ">") && texts[step] != "":
			texts[step] += " " + strings.TrimSpace(strings.TrimPrefix(line, ">"))
		case step != "" && inText && line != "":
			if texts[step] == "" {
				texts[step] = line
			} else {
				texts[step] += "\n" + line
			}
		default:
			inText = false
		}
	}
	return texts, nil
}

// ## EOF
