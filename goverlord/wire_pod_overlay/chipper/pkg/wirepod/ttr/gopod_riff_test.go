package wirepod_ttr

import (
	"strings"
	"testing"
)

// A riffed line is the system voice's live take when the model answers, the line itself when not;
// a line not in riff.lines is never asked.
func TestRiffLineLiveOrTheLine(t *testing.T) {
	saved, ask := gopodBrobotsSettings.Session.Riff, gopodOllamaAsk
	defer func() { gopodBrobotsSettings.Session.Riff, gopodOllamaAsk = saved, ask }()
	var prompts []string
	answer := ""
	gopodOllamaAsk = func(prompt string, _ int, _ float64) string { prompts = append(prompts, prompt); return answer }
	r := &gopodBrobotsSettings.Session.Riff
	r.Lines, r.Prompt, r.WaitSeconds = []string{"complete_text"}, "Riff: {line}", 2

	answer = "\"Fart Joke, done and dusted, sir.\""
	if got := gopodRiffLine("complete_text", "Fart Joke complete."); got != "Fart Joke, done and dusted, sir." {
		t.Errorf("riff: %q", got)
	}
	if len(prompts) != 1 || !strings.Contains(prompts[0], "Fart Joke complete.") {
		t.Errorf("prompt: %q", prompts)
	}
	answer = ""
	if got := gopodRiffLine("complete_text", "Fart Joke complete."); got != "Fart Joke complete." {
		t.Errorf("no answer: %q, want the line", got)
	}
	if got := gopodRiffLine("no_run_text", "Idle."); got != "Idle." || len(prompts) != 2 {
		t.Errorf("not riffed: %q, asks %d", got, len(prompts))
	}
}
