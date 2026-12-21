// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_weather_run_test.go
package wirepod_ttr

import (
	"strings"
	"testing"
	"time"
)

// LOCKED: the golden weather run plays for any cast - the same steps in the card's order, Brobot A
// and Brobot B swapped for any persona, one alone or two with a hand-over.
func TestWeatherRunAnyCast(t *testing.T) {
	if gopodBubbleBrainAt() != 1 || len(gopodBrobotsSettings.BubbleScaffold.Order) != 3 {
		t.Fatalf("the bubble scaffold isn't read from the company rules: %v", gopodBrobotsSettings.BubbleScaffold.Order)
	}
	if len(gopodWeatherRunSteps()) < 10 {
		t.Fatalf("the run's steps aren't read from the card: %v", gopodWeatherRunSteps())
	}
	gopodWeatherCache.Lock()
	savedWx := gopodWeatherCache.places
	gopodWeatherCache.places = map[string]gopodWeatherCached{strings.ToLower(strings.TrimSpace(gopodBrobotsSettings.LiveWeather.Location)): {
		facts: gopodWeatherFacts{Name: "Windsor", State: "Ontario", Country: "CA", Description: "clear sky", TempC: 20, Local: time.Date(2026, 11, 3, 15, 49, 0, 0, time.UTC)},
		at:    time.Now(),
	}}
	gopodWeatherCache.Unlock()
	defer func() { gopodWeatherCache.Lock(); gopodWeatherCache.places = savedWx; gopodWeatherCache.Unlock() }()
	var turns []string
	ask, say, brain, show, open := gopodOllamaAsk, gopodWeatherRunSay, gopodWeatherRunBrain, gopodWeatherRunShow, gopodWeatherRunOpen
	defer func() {
		gopodOllamaAsk, gopodWeatherRunSay, gopodWeatherRunBrain, gopodWeatherRunShow, gopodWeatherRunOpen = ask, say, brain, show, open
	}()
	gopodWeatherRunOpen = func(who string, lines []string) { turns = append(turns, "opener "+who+": "+strings.Join(lines, " | ")) }
	picture := gopodBrobotsSettings.WeatherCard.Picture
	defer func() { gopodBrobotsSettings.WeatherCard.Picture = picture }()
	gopodBrobotsSettings.WeatherCard.Picture = false // pinned off: each speaker's turn is one bubble
	gopodWeatherRunBrain = func(to string, handoff bool) {
		if handoff {
			turns = append(turns, "hand-off: to "+to)
		}
		turns = append(turns, "intern: to "+to)
	}
	gopodWeatherRunShow = func(esn string) { turns = append(turns, "show: "+gopodBrobotName(esn)) }
	gopodOllamaAsk = func(prompt string, _ int, _ float64) string { return "Sweet sky out there!" }
	gopodWeatherRunSay = func(who string, lines []string) { turns = append(turns, who+": "+strings.Join(lines, " | ")) }
	inOrder := func(name, got string, parts ...string) {
		at := 0
		for _, p := range parts {
			i := strings.Index(got[at:], p)
			if i < 0 {
				t.Errorf("%s: %q missing or out of order in:\n%s", name, p, got)
				return
			}
			at += i + len(p)
		}
	}
	marks := gopodBrobotsSettings.AnswerShapes.Marks
	brainA := func(who string) string { return "hand-off: to " + who + "\nintern: to " + who } // in A's bubble, after his opening line

	turns = nil
	gopodWeatherRunPlay("CHALK", "", "CHALK, weather run")
	got := strings.Join(turns, "\n")
	inOrder("CHALK alone", got, "opener CHALK: ", brainA("CHALK"), "CHALK: ", marks["weather_report"], "Sweet sky", marks["weather_kit"])
	if strings.Contains(got, marks["handover"]) || strings.Contains(got, marks["weather_confirm"]) || len(turns) != 4 {
		t.Errorf("one alone handed over:\n%s", got)
	}

	turns = nil
	gopodWeatherRunPlay("CHALK", "PLAYHEAD", "CHALK and PLAYHEAD, what's the weather?")
	got = strings.Join(turns, "\n")
	inOrder("CHALK to PLAYHEAD", got, "opener CHALK: ", brainA("CHALK"), "CHALK: ", marks["weather_report"], "Sweet sky", gopodCallName("PLAYHEAD")+", "+strings.TrimSpace(marks["handover"]),
		"opener PLAYHEAD: Nice try", "intern: to PLAYHEAD", "PLAYHEAD: ", marks["weather_confirm"], "Sweet sky", marks["weather_kit"])
	if strings.Contains(got, "hand-off: to PLAYHEAD") || strings.Count(got, "intern: ") != 2 {
		t.Errorf("B's brain is the intern's line only, A's the hand-off too:\n%s", got)
	}

	turns = nil
	gopodWeatherRunPlay("DOC", "CHALK", "Doc and CHALK, weather")
	inOrder("DOC to CHALK", strings.Join(turns, "\n"), "opener DOC: ", "DOC: ", marks["weather_report"], "Sweet sky", "opener CHALK: Nice try", marks["weather_confirm"])

	// the Brobots play the same run: Brobot A's report shows his weather picture and sound, B answers
	turns = nil
	gopodWeatherRunPlay("Brobot 1", "Brobot 2", "And now, Brobots! What's the weather like today?")
	got = strings.Join(turns, "\n")
	inOrder("Brobot 1 to Brobot 2", got, "opener Brobot 1: ", brainA("Brobot 1"), "Brobot 1: ", marks["weather_report"], "Sweet sky",
		"opener Brobot 2: Nice try", "intern: to Brobot 2", "Brobot 2: ", marks["weather_confirm"], "Sweet sky", marks["weather_kit"])
	if strings.Count(got, "\nBrobot 1: ") != 1 || strings.Count(got, "\nBrobot 2: ") != 1 || strings.Contains(got, "show: ") {
		t.Errorf("each Brobot's turn is one bubble (his opener on top), no picture while it's pinned off:\n%s", got)
	}
	gopodBrobotsSettings.WeatherCard.Picture = true // on: his picture after his report
	turns = nil
	gopodWeatherRunPlay("Brobot 1", "Brobot 2", "And now, Brobots! What's the weather like today?")
	inOrder("picture on", strings.Join(turns, "\n"), marks["weather_report"], "show: Brobot 1", "Sweet sky")
	gopodBrobotsSettings.WeatherCard.Picture = false
	if !gopodIsWeatherAsk(gopodBrobot1ESN, "what's the weather like?") || gopodIsWeatherAsk(gopodBrobot1ESN, "how was your bingo experience?") {
		t.Error("a weather ask not told from another line")
	}

	if a, b, ok := gopodWeatherRunCast("CHALK", "CHALK and PLAYHEAD, what's the weather?"); !ok || a != "CHALK" || b != "PLAYHEAD" {
		t.Errorf("cast: %q %q %v", a, b, ok)
	}
	if _, _, ok := gopodWeatherRunCast("CHALK", "CHALK, what's the weather?"); ok {
		t.Error("one persona's plain weather ask isn't his own run")
	}
	for host, line := range map[string]string{"INTEL 404 PNFT": "weather?", "CHALK": "CHALK, what's the weather?", "KEYS": "What's the weather like?"} {
		if !gopodWeatherToBrobots(host, line) {
			t.Errorf("%s, %q: a plain weather ask goes to the Brobots", host, line)
		}
	}
	for host, line := range map[string]string{"CHALK": "CHALK and PLAYHEAD, what's the weather?", "PLAYHEAD": "PLAYHEAD, do the weather run", "INTEL 404 PNFT": "who gets the weather?", "Brobot 1": "weather?"} {
		if gopodWeatherToBrobots(host, line) {
			t.Errorf("%s, %q: plays as asked, not handed to the Brobots", host, line)
		}
	}
	if _, b, ok := gopodWeatherRunCast("CHALK", "CHALK, do the weather run"); !ok || b != "" {
		t.Errorf("weather run alone: %q %v", b, ok)
	}
}

// an ask about the weather chain gets who does what, not a weather run.
func TestWeatherAbout(t *testing.T) {
	if len(gopodBrobotsSettings.WeatherAbout.Words) == 0 {
		t.Fatal("weather_about.words is needed (weather_run.md)")
	}
	if gopodIsWeatherAsk(gopodBrobot1ESN, "who gets the weather?") || gopodIsWeatherAsk(gopodBrobot1ESN, "Brobot 1, who does the weather?") {
		t.Error("a who-question about the weather ran the weather")
	}
	if gopodIsWeatherAsk(gopodBrobot1ESN, "Who's responsible for the weather?") {
		t.Error("a who's-question about the weather ran the weather")
	}
	if !gopodIsWeatherAsk(gopodBrobot1ESN, "Brobot 1, what's the weather?") {
		t.Error("a weather ask isn't one")
	}
	if _, _, ok := gopodWeatherRunCast("Brobot 1", "who gets the weather, Brobot 2?"); ok {
		t.Error("a who-question started the weather run")
	}
}

// ## EOF
