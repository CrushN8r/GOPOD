// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_weather_run.go
package wirepod_ttr

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/kercre123/wire-pod/chipper/pkg/logger"
)

// The golden weather run, any cast: the same run (ops_manual/jobs/weather_run.md, "The run, as it
// plays" - its steps, their order, their words), with Brobot A and Brobot B played by any persona,
// one alone or two with a hand-over. One player for every cast: the Brobots too - a weather line to
// both (gopodTypedInputAll) or to one of them (StreamingKGSim) plays it here.

const gopodWeatherRunCard = "weather_run.md"

// gopodWeatherRunStep: one step of the run - who says it ("A", "B", or "" for the brain bubbles)
// and the card's words.
type gopodWeatherRunStep struct {
	Who  string
	Text string
}

var gopodWeatherRunStepRE = regexp.MustCompile(`^\d+\.\s+(.*)$`)

// gopodWeatherRunSteps: the run's steps, read from the card each time (an edit there is the run).
func gopodWeatherRunSteps() []gopodWeatherRunStep {
	path := ""
	_ = filepath.WalkDir(gopodTopicRoot(), func(p string, d fs.DirEntry, err error) error {
		if err == nil && path == "" && !d.IsDir() && d.Name() == gopodWeatherRunCard {
			path = p
		}
		return nil
	})
	data, err := os.ReadFile(path)
	if err != nil {
		logger.Println("GOPOD_CHECK the weather run's card (" + gopodWeatherRunCard + ") isn't there")
		return nil
	}
	var out []gopodWeatherRunStep
	in := false
	for _, l := range strings.Split(string(data), "\n") {
		t := strings.TrimSpace(l)
		if strings.HasPrefix(t, "## ") {
			if in {
				break
			}
			in = strings.HasPrefix(strings.ToLower(t), "## the run, as it plays")
			continue
		}
		m := gopodWeatherRunStepRE.FindStringSubmatch(t)
		if !in || m == nil {
			continue
		}
		who, text, ok := strings.Cut(m[1], ":")
		switch strings.TrimSpace(who) {
		case "Brobot A":
			out = append(out, gopodWeatherRunStep{"A", strings.TrimSpace(text)})
		case "Brobot B":
			out = append(out, gopodWeatherRunStep{"B", strings.TrimSpace(text)})
		default:
			if ok {
				out = append(out, gopodWeatherRunStep{"", strings.TrimSpace(text)})
			}
		}
	}
	return out
}

// gopodWeatherRunKind: what a step is, by its own words on the card (answer_shapes.marks for the
// report, the confirm, the kit and the hand-over).
func gopodWeatherRunKind(s gopodWeatherRunStep) string {
	marks := gopodBrobotsSettings.AnswerShapes.Marks
	has := func(key string) bool {
		m := strings.TrimSpace(marks[key])
		return m != "" && strings.Contains(s.Text, m)
	}
	switch {
	case s.Who == "":
		return "brain"
	case strings.Contains(s.Text, "[model]"):
		return "model"
	case has("weather_report"):
		return "report"
	case has("weather_confirm"):
		return "confirm"
	case has("weather_kit"):
		return "kit"
	case has("handover"):
		return "handover"
	case strings.HasPrefix(s.Text, "Good ["):
		return "greeting"
	case strings.Contains(s.Text, "reminds me"):
		return "reminder"
	}
	return "line"
}

// gopodIsWeatherAsk: a line asking the weather - its word, or the native weather ask.
func gopodIsWeatherAsk(esn, text string) bool {
	if gopodWeatherAbout(text) {
		return false
	}
	return gopodHasWholeWords(strings.ToLower(text), "weather") || gopodNativeTakeIs(gopodBrobotName(esn), "weather", text)
}

// gopodWeatherAbout: an ask about the weather chain ("who gets the weather?") - its first word,
// past the persona it's to, is one of weather_about.words.
func gopodWeatherAbout(text string) bool {
	words := strings.Fields(gopodAddressStrip(strings.ToLower(text)))
	if len(words) == 0 {
		return false
	}
	first := strings.Trim(words[0], ",.!?'\"")
	first = strings.TrimSuffix(strings.TrimSuffix(first, "'s"), "’s") // "who's" asks who
	for _, w := range gopodBrobotsSettings.WeatherAbout.Words {
		if strings.EqualFold(strings.TrimSpace(w), first) {
			return true
		}
	}
	return false
}

// gopodWeatherRunCast: the cast a line asks for - A, the persona it's to, and B, another persona it
// names ("" = A alone); ok when it's the weather run: "weather run" said, or "weather" with a second
// persona named.
func gopodWeatherRunCast(host, text string) (a, b string, ok bool) {
	lower := strings.ToLower(text)
	if !gopodHasWholeWords(lower, "weather") || gopodWeatherAbout(text) {
		return "", "", false
	}
	for _, who := range gopodNamedInOrder(text) {
		if who != host && gopodAnswerer(who) != host {
			b = who
			break
		}
	}
	if b == "" && !strings.Contains(lower, "weather run") {
		return "", "", false
	}
	return host, b, true
}

// gopodWeatherToBrobots: a plain weather ask to a persona who isn't a Brobot ("INTEL 404, weather?")
// goes to the Brobots - their run, Brobot 1 then Brobot 2. A cast named ("CHALK and PLAYHEAD,
// what's the weather?") or "weather run" plays as asked; a who-question about the weather stays.
func gopodWeatherToBrobots(host, text string) bool {
	if gopodIsBrobotBody(host) || gopodIsBrobotBody(gopodBrobotsSettings.HostPersonas[host].Body) {
		return false
	}
	if !gopodHasWholeWords(strings.ToLower(text), "weather") || gopodWeatherAbout(text) {
		return false
	}
	_, _, cast := gopodWeatherRunCast(host, text)
	return !cast
}

// gopodNamedInOrder: every persona a line names (host_personas keys), in the order they're said.
func gopodNamedInOrder(text string) []string {
	q := " " + strings.Join(gopodLookupTokens(text), " ") + " "
	at := map[string]int{}
	for who, hp := range gopodBrobotsSettings.HostPersonas {
		for _, n := range []string{who, hp.Name, hp.Nickname, hp.CallName} {
			w := strings.Join(gopodLookupTokens(n), " ")
			if w == "" {
				continue
			}
			if i := strings.Index(q, " "+w+" "); i >= 0 {
				if old, seen := at[who]; !seen || i < old {
					at[who] = i
				}
			}
		}
	}
	var out []string
	for who := range at {
		out = append(out, who)
	}
	sort.Slice(out, func(i, j int) bool { return at[out[i]] < at[out[j]] })
	return out
}

// gopodWeatherRunESN: the robot a persona speaks from ("" for a voice-only persona) - his units and
// clock are the weather line's.
func gopodWeatherRunESN(who string) string {
	body := who
	if b := strings.TrimSpace(gopodBrobotsSettings.HostPersonas[who].Body); b != "" {
		body = b
	}
	if gopodIsBrobotBody(body) {
		return gopodBrobotESN(body)
	}
	return ""
}

// gopodWeatherRunSay: who says these lines, one turn - a persona on a Brobot by the robot, as that
// persona; anyone else in his own voice. A variable, so a test can listen.
var gopodWeatherRunSay = func(who string, lines []string) {
	if esn := gopodWeatherRunESN(who); esn != "" {
		gopodRecordSayBy(gopodBrobotName(esn), strings.Join(lines, "\n"), who)
		return
	}
	gopodSayLinesInBubble(who, lines, true)
}

// gopodWeatherRunOpen: his opening line opens his bubble - said by his robot, then shown as the
// bubble's top line (the opener, as "Got it!" is), so his brain and the rest of his turn land in the
// same bubble; anyone else says it in his own voice. A variable, so a test can listen.
var gopodWeatherRunOpen = func(who string, lines []string) {
	line := strings.Join(lines, " ")
	if esn := gopodWeatherRunESN(who); esn != "" {
		brobot := gopodBrobotName(esn)
		defer gopodAnswerAs(esn, who)()
		gopodRobotSpeak(esn, brobot, line, false)
		GopodChatFeedAddTo(gopodBrobotsSettings.TopicPictures.Role, brobot, gopodOpenerMark+line)
		return
	}
	gopodSayLinesInBubble(who, lines, true)
}

// gopodBubbleBrainAt: how many of his lines come before his brain bubble - the company rules'
// bubble scaffold (bubble_scaffold.order: opening > brain > lines); 1 with no scaffold.
func gopodBubbleBrainAt() int {
	for i, part := range gopodBrobotsSettings.BubbleScaffold.Order {
		if strings.TrimSpace(part) == "brain" {
			return i
		}
	}
	return 1
}

// gopodWeatherRunBrain: a speaker's brain bubble (managers.takes, kind weather) - in A's, the
// manager hands it to the intern, then the intern's ready line; in B's, the intern's line only (she's
// already there). Said in his bubble right after its opening line, before his report. A variable, so
// a test can listen.
var gopodWeatherRunBrain = func(to string, handoff bool) {
	esn := gopodWeatherRunESN(to)
	brobot, title := gopodBrobotName(esn), gopodNoticeTitle(esn)
	if title != "" {
		gopodBubbleNotice(brobot, title, "") // his brain bubble opens - the company's lines land in it
	}
	for _, t := range gopodBrobotsSettings.Managers.Takes {
		if t.Kind == "weather" && t.Host != "" {
			if handoff && t.From != "" {
				gopodHandoff(t.Via, t.From, to) // the Gomad hands it to his intern
				if l := strings.TrimSpace(gopodBrobotsSettings.WeatherLines["lookup_notice"]); l != "" {
					gopodReporterSayTo(t.From, to, l, true, true) // the intern's job: the fetch
				}
			}
			gopodWeatherInternReady(t.Host, to) // the display intern has it ready to say
			vp := gopodBrobotsSettings.BubbleNotices.ValuePoints
			if l := gopodNoticeFill(vp.GotItAgain, map[string]string{"helper": gopodNoticeHelper(t.Host)}); l != "" && title != "" && gopodBubbleStep("thanks") {
				GopodChatFeedAddTo(gopodBrobotsSettings.TopicPictures.Role, brobot,
					gopodNoticeSayMark+strings.ReplaceAll(title, "|", " ")+"|"+strings.ReplaceAll(l, "|", " "))
				gopodRobotSpeak(esn, brobot, l, false)
				gopodNoticeSaid(esn)
			}
			return
		}
	}
}

// gopodWeatherRunShow: his report is said - the page shows his weather picture and plays its sound
// (gopodWeatherLineSaid). A variable, so a test can listen.
var gopodWeatherRunShow = gopodWeatherLineSaid

// gopodWeatherRunFill: a step's card words for who, his partner named - "Brobot A"/"Brobot B" are
// the cast's names, [title] and [nickname] his own pick for the one he speaks to.
func gopodWeatherRunFill(text, who, a, b string) string {
	text = strings.NewReplacer("Brobot A", gopodCallName(a), "Brobot B", gopodCallName(b)).Replace(text)
	text = strings.NewReplacer("[title]", "{title}", "[nickname]", "{nickname}").Replace(text)
	if strings.Contains(text, "{") {
		text = gopodNicknameFill(who, text)
	}
	return strings.TrimSpace(gopodWeatherRunSlotRE.ReplaceAllString(text, ""))
}

var gopodWeatherRunSlotRE = regexp.MustCompile(`\s*\[[^\]]*\]`)

// gopodWeatherRunPlay plays the golden weather run with a (and b, or alone): each step in the
// card's order, each line the code says from its own setting, the [model] lines from the model in
// the speaker's persona. Alone: A's steps without the hand-over, then the Weather Kit link and the
// reminder in A's voice.
func gopodWeatherRunPlay(a, b, question string) {
	seq := gopodStopSeq.Load()
	place := gopodWeatherPlace(question)
	logger.Println("GOPOD_WEATHER_RUN " + a + " / " + b + ": " + question)
	gopodRememberAsk(question) // a follow-up ("the deep part of that?") digs into the weather
	who := func(s gopodWeatherRunStep) string {
		if s.Who == "B" && b != "" {
			return b
		}
		return a
	}
	var turn []string
	speaker, report, take := "", "", ""
	brained := map[string]bool{} // whose brain bubble is said (where the bubble scaffold puts it)
	brainAt := gopodBubbleBrainAt()
	flush := func() {
		if speaker != "" && len(turn) > 0 {
			gopodWeatherRunSay(speaker, turn)
		}
		turn = nil
	}
	for _, s := range gopodWeatherRunSteps() {
		if gopodStopSeq.Load() != seq {
			logger.Println("GOPOD_WEATHER_RUN stopped")
			return
		}
		kind := gopodWeatherRunKind(s)
		if b == "" && (kind == "handover" || (s.Who == "B" && kind != "kit" && kind != "reminder")) {
			continue
		}
		if kind == "brain" {
			continue // each speaker's brain is said in his bubble, after his opening line (below)
		}
		w := who(s)
		esn := gopodWeatherRunESN(w)
		line := ""
		switch kind {
		case "greeting":
			line = gopodGreetingOpen(esn, question, time.Now())
			gopodGreetDue(w, time.Now()) // the golden run greets - it counts as his greeting
		case "report", "confirm":
			k := kind
			if k == "confirm" && b == "" {
				k = "report"
			}
			if line = gopodWeatherReportLine(esn, place, k); line == "" {
				line, _ = gopodWeatherSayAt(esn, place)
			}
			if kind == "report" {
				report = line
			}
		case "model":
			key, context := "weather_take", gopodWeatherNowWords(place)
			if context == "" {
				context = report
			}
			if s.Who == "B" {
				key, context = "weather_take_next", strings.ReplaceAll(gopodBrobotsSettings.ChainPrompts["weather_brother"], "{take}", take)
			}
			prompt := strings.TrimSpace(gopodPersonaPrompt(w) + "\n\n" + context + "\n\n" + gopodBrobotsSettings.ChainPrompts[key])
			line = strings.TrimSpace(gopodDropSpeakerLabels(gopodOllamaAsk(prompt, 80, 0.9)))
			if s.Who == "A" {
				take = line
			}
		case "kit":
			line = strings.TrimSpace(gopodBrobotsSettings.LiveWeather.FollowUpKitLine)
		case "reminder":
			line = gopodReminderLine(question)
		default:
			line = gopodWeatherRunFill(s.Text, w, a, b)
		}
		if strings.TrimSpace(line) == "" {
			continue
		}
		if w != speaker {
			flush()
			speaker = w
		}
		if !brained[w] && brainAt == 0 {
			brained[w] = true
			gopodWeatherRunBrain(w, w == a)
		}
		turn = append(turn, line)
		if !brained[w] && len(turn) >= brainAt {
			brained[w] = true
			gopodWeatherRunOpen(w, turn) // his opening line opens his bubble, then his brain in it
			turn = nil
			gopodWeatherRunBrain(w, w == a)
		}
		if kind == "report" {
			if esn != "" && gopodBrobotsSettings.WeatherCard.Picture {
				flush() // his weather picture (weather_card.picture), after his report
				gopodWeatherRunShow(esn)
			}
			if sky := gopodWeatherSkyLine(place); sky != "" {
				turn = append(turn, sky)
			}
		}
	}
	flush()
}

// ## EOF
