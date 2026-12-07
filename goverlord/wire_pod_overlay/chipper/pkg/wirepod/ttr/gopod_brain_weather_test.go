// goverlord/wire_pod_overlay/chipper/pkg/wirepod/ttr/gopod_brain_weather_test.go
package wirepod_ttr

import "testing"

// a weather question's brain leaves earlier weather out: no earlier report's numbers reach the model.
func TestBrainWeatherLeftOut(t *testing.T) {
	recs := []gopodBrainRecord{
		{Seq: 1, Question: "Next up, DOC! Introduce yourself to the group chat.", Answer: "I am DOC."},
		{Seq: 2, Question: "What's the weather like today?", Answer: "It's overcast at about ten degrees."},
		{Seq: 3, Question: "Tell me a joke", Answer: "Brobot Weather Report for Windsor. Temperature is 9 Celsius."},
	}
	got := gopodBrainWithoutWeather(recs)
	if len(got) != 1 || got[0].Seq != 1 {
		t.Errorf("weather left in: %+v", got)
	}
	if !gopodBrainIsWeather("And now, Brobots! What's the weather like today?") || gopodBrainIsWeather("Hey DOC, are you happy or grumpy?") {
		t.Error("a weather question not told from another")
	}
}
