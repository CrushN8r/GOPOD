package wirepod_ttr

import (
	"errors"
	"fmt"
	"math/rand"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"unicode"

	"github.com/kercre123/wire-pod/chipper/pkg/logger"
	"github.com/kercre123/wire-pod/chipper/pkg/vars"
)

// These four resolve relative to gopodChipperRoot() (see gopod_paths.go), each individually
// overridable by its own env var.
var canonicalBrobotResponsePromptPath = gopodPathWithEnvOverride("GOPOD_BROBOT_RESPONSE_PROMPT_PATH", "wire-pod_response_prompt.txt")

// The shared Brobots prompt is clusters/brobots.md now (gopodBrobotsPromptBytes); this names it in
// the log.
var canonicalBrobotIdentityPromptPath = "brobots.md"
var canonicalGOPODCorePromptPath = gopodPathWithEnvOverride("GOPOD_CORE_PROMPT_PATH", "gopod_probes/foundation_packs/gopod_core.txt")

const (
	gopodCanonicalStartMarker = "|||0|||"
	gopodCanonicalChunkMarker = "|||C|||"
	gopodCanonicalEndMarker   = "|||1|||"
)

var (
	malformedGOPODPipeMarkerPattern  = regexp.MustCompile(`\|{2,3}(?:[A-Za-z][A-Za-z0-9_, -]*|[01C])\|{2,4}`)
	malformedGOPODChunkMarkerPattern = regexp.MustCompile(`\|{2,3}C\|{2,4}`)
	ansiEscapePattern                = regexp.MustCompile(`\x1b\[[0-9;?]*[ -/]*[@-~]`)
	htmlTagPattern                   = regexp.MustCompile(`<[^>\n]+>`)
	leakedNewVoiceRequestPattern     = regexp.MustCompile(`(?i)\bnewVoiceRequest\b`)
	markdownHeadingPattern           = regexp.MustCompile(`(?m)^\s{0,3}#{1,6}\s+`)
	markdownListPattern              = regexp.MustCompile(`(?m)^\s*[*+-]\s+`)
)

type gopodStreamResult struct {
	Raw            string
	MarkedPacket   string
	FilteredPacket string
	AudibleChunks  []string
	Fallback       bool
}

type brobotPhraseUnit struct {
	ActionParameter string
	Text            string
}

type scenarioPacketEntry struct {
	Name     string   `json:"name"`
	File     string   `json:"file"`
	Triggers []string `json:"triggers"`
}

type loadedScenarioPacket struct {
	Name    string
	File    string
	Content []byte
}

var brobotPhraseUnitPattern = regexp.MustCompile(`(?i)(^|\s)([A-Za-z][A-Za-z0-9_-]*)\s*\.\.\.`)

// gopodIsActionCueSpot: an animation word followed by "..." ("thinking...
func gopodIsActionCueSpot(text string, match []int) bool {
	if strings.TrimSpace(text[match[1]:]) == "" {
		return false
	}
	before := strings.TrimRight(text[:match[4]], " \t\r\n")
	if before == "" {
		return true
	}
	switch before[len(before)-1] {
	case '.', '!', '?', ':':
		return true
	}
	return false
}

func parseBrobotPhraseUnits(raw string) []brobotPhraseUnit {
	trimmed := strings.TrimSpace(normalizeBrobotRobotCopy(raw))
	if trimmed == "" {
		return nil
	}
	matches := brobotPhraseUnitPattern.FindAllStringSubmatchIndex(trimmed, -1)
	if len(matches) == 0 {
		return nil
	}
	// Phrase-chunks start only at allowlisted actionParameter + normalized ellipsis.
	type phraseBoundary struct {
		match               []int
		actionParameter     string
		consumedFirstPrefix bool
	}
	boundaries := make([]phraseBoundary, 0, len(matches))
	var units []brobotPhraseUnit
	for i, match := range matches {
		actionParameter := strings.TrimSpace(trimmed[match[4]:match[5]])
		if i == 0 {
			prefix := strings.TrimSpace(trimmed[:match[0]])
			if prefix != "" {
				if known, ok := knownAnimationParameter(prefix + " " + actionParameter); ok {
					boundaries = append(boundaries, phraseBoundary{
						match:               match,
						actionParameter:     known,
						consumedFirstPrefix: true,
					})
					continue
				}
			}
		}
		if known, ok := knownAnimationParameter(actionParameter); ok && gopodIsActionCueSpot(trimmed, match) {
			boundaries = append(boundaries, phraseBoundary{
				match:           match,
				actionParameter: known,
			})
			continue
		}
	}
	if len(boundaries) == 0 {
		return nil
	}
	if prefix := strings.TrimSpace(trimmed[:boundaries[0].match[0]]); prefix != "" && !boundaries[0].consumedFirstPrefix {
		units = append(units, brobotPhraseUnit{
			ActionParameter: "thinking",
			Text:            prefix,
		})
	}
	for i, boundary := range boundaries {
		match := boundary.match
		textStart := match[1]
		if boundary.consumedFirstPrefix {
			textStart = match[1]
		}
		textEnd := len(trimmed)
		if i+1 < len(boundaries) {
			textEnd = boundaries[i+1].match[0]
		}
		text := strings.TrimSpace(trimmed[textStart:textEnd])
		if text == "" {
			continue
		}
		units = append(units, brobotPhraseUnit{
			ActionParameter: boundary.actionParameter,
			Text:            text,
		})
	}
	return units
}

func normalizeActionParameter(rawAction string) string {
	if known, ok := knownAnimationParameter(rawAction); ok {
		return known
	}
	resolved := resolveAnimationParameter(rawAction)
	if resolved == "" {
		return "thinking"
	}
	return resolved
}

func knownAnimationParameter(rawAction string) (string, bool) {
	token := normalizeAnimationToken(rawAction)
	for _, animThing := range animationMap {
		if token == strings.ToLower(animThing[0]) {
			return animThing[0], true
		}
	}
	return "", false
}

func composeBrobotMarkedPacket(units []brobotPhraseUnit) string {
	if len(units) == 0 {
		return ""
	}
	chunks := make([]string, 0, len(units))
	for _, unit := range units {
		text := strings.TrimSpace(unit.Text)
		if text == "" {
			continue
		}
		chunks = append(chunks, formatAnimationCommand(normalizeActionParameter(unit.ActionParameter))+"... "+text)
	}
	if len(chunks) == 0 {
		return ""
	}
	return gopodCanonicalStartMarker + " " + strings.Join(chunks, " "+gopodCanonicalChunkMarker+" ") + " " + gopodCanonicalEndMarker
}

func composeBrobotMarkedPacketFromChunks(chunks []string) string {
	filteredChunks := make([]string, 0, len(chunks))
	for _, chunk := range chunks {
		if chunk = strings.TrimSpace(chunk); chunk != "" {
			filteredChunks = append(filteredChunks, chunk)
		}
	}
	if len(filteredChunks) == 0 {
		return ""
	}
	return gopodCanonicalStartMarker + " " + strings.Join(filteredChunks, " "+gopodCanonicalChunkMarker+" ") + " " + gopodCanonicalEndMarker
}

func composeBrobotRawMarkedPacket(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	return gopodCanonicalStartMarker + " " + raw + " " + gopodCanonicalEndMarker
}

func composeBrobotFilterPacket(units []brobotPhraseUnit) string {
	if len(units) == 0 {
		return ""
	}
	chunks := make([]string, 0, len(units))
	for _, unit := range units {
		text := strings.TrimSpace(unit.Text)
		if text == "" {
			continue
		}
		chunks = append(chunks, normalizeActionParameter(unit.ActionParameter)+"... "+text)
	}
	return strings.Join(chunks, " "+gopodCanonicalChunkMarker+" ")
}

func splitBrobotFilterPacket(packet string) []string {
	filteredChunks := make([]string, 0)
	for _, chunk := range strings.Split(packet, gopodCanonicalChunkMarker) {
		if chunk = strings.TrimSpace(chunk); chunk != "" {
			filteredChunks = append(filteredChunks, chunk)
		}
	}
	return filteredChunks
}

func hasCanonicalGOPODMarker(raw string) bool {
	return strings.Contains(raw, gopodCanonicalStartMarker) ||
		strings.Contains(raw, gopodCanonicalChunkMarker) ||
		strings.Contains(raw, gopodCanonicalEndMarker) ||
		malformedGOPODPipeMarkerPattern.MatchString(raw)
}

func stripCanonicalGOPODMarkers(input string) string {
	input = strings.ReplaceAll(input, gopodCanonicalStartMarker, "")
	input = strings.ReplaceAll(input, gopodCanonicalChunkMarker, "")
	input = strings.ReplaceAll(input, gopodCanonicalEndMarker, "")
	input = malformedGOPODPipeMarkerPattern.ReplaceAllString(input, "")
	return strings.TrimSpace(input)
}

func canonicalGOPODBody(raw string) string {
	body := raw
	if start := strings.Index(body, gopodCanonicalStartMarker); start >= 0 {
		body = body[start+len(gopodCanonicalStartMarker):]
	}
	if end := strings.Index(body, gopodCanonicalEndMarker); end >= 0 {
		body = body[:end]
	}
	return body
}

func splitCanonicalGOPODChunks(raw string) ([]string, bool) {
	if !hasCanonicalGOPODMarker(raw) {
		return nil, false
	}
	var chunks []string
	body := malformedGOPODChunkMarkerPattern.ReplaceAllString(canonicalGOPODBody(raw), gopodCanonicalChunkMarker)
	for _, rawChunk := range strings.Split(body, gopodCanonicalChunkMarker) {
		chunk := stripCanonicalGOPODMarkers(rawChunk)
		if chunk == "" {
			continue
		}
		chunk = robotSafeFilter(chunk)
		if chunk == "" {
			continue
		}
		chunks = append(chunks, chunk)
	}
	return chunks, true
}

func normalizeBrobotRobotCopy(raw string) string {
	return strings.ReplaceAll(raw, "…", "...")
}

func robotSafeFilter(raw string) string {
	filtered := normalizeBrobotRobotCopy(raw)
	filtered = ansiEscapePattern.ReplaceAllString(filtered, "")
	filtered = htmlTagPattern.ReplaceAllString(filtered, "")
	filtered = leakedNewVoiceRequestPattern.ReplaceAllString(filtered, "")
	filtered = markdownHeadingPattern.ReplaceAllString(filtered, "")
	filtered = markdownListPattern.ReplaceAllString(filtered, "")
	filtered = strings.ReplaceAll(filtered, "**", "")
	filtered = strings.ReplaceAll(filtered, "__", "")
	filtered = strings.ReplaceAll(filtered, "`", "")
	filtered = strings.ReplaceAll(filtered, "|", " ")
	filtered = strings.Join(strings.Fields(removeSpecialCharacters(filtered)), " ")
	for _, replacement := range []struct {
		old string
		new string
	}{
		{" .", "."},
		{" ?", "?"},
		{" !", "!"},
		{" ,", ","},
		{" ;", ";"},
		{" :", ":"},
	} {
		filtered = strings.ReplaceAll(filtered, replacement.old, replacement.new)
	}
	return filtered
}

func filteredPhraseUnitsFromRaw(raw string) []brobotPhraseUnit {
	var rawChunks []string
	if hasCanonicalGOPODMarker(raw) {
		body := malformedGOPODChunkMarkerPattern.ReplaceAllString(canonicalGOPODBody(raw), gopodCanonicalChunkMarker)
		rawChunks = strings.Split(body, gopodCanonicalChunkMarker)
	} else {
		rawChunks = []string{raw}
	}
	var units []brobotPhraseUnit
	for _, rawChunk := range rawChunks {
		chunk := stripCanonicalGOPODMarkers(rawChunk)
		filtered := robotSafeFilter(chunk)
		parsed := parseBrobotPhraseUnits(filtered)
		if len(parsed) > 0 {
			units = append(units, parsed...)
			continue
		}
		actionInput := ansiEscapePattern.ReplaceAllString(chunk, "")
		actions := GetActionsFromString(actionInput)
		actionParameter := "thinking"
		hasCommandAction := false
		for _, action := range actions {
			if action.Action == ActionPlayAnimationWI || action.Action == ActionPlayAnimation {
				actionParameter = action.Parameter
				hasCommandAction = true
				break
			}
		}
		speech := ""
		if hasCommandAction {
			speech = robotSafeFilter(robotSpeechFromActions(actions))
		}
		if speech == "" {
			speech = filtered
		}
		if hasCommandAction {
			speech = cleanRobotSpeechText(speech)
		}
		if speech == "" {
			continue
		}
		units = append(units, brobotPhraseUnit{
			ActionParameter: actionParameter,
			Text:            speech,
		})
	}
	return units
}

func commandPacketFromFilteredChunk(chunk string) string {
	units := parseBrobotPhraseUnits(chunk)
	if len(units) == 0 {
		text := cleanRobotSpeechText(robotSafeFilter(chunk))
		if text == "" {
			return ""
		}
		return formatAnimationCommand("thinking") + "... " + text
	}
	// "PIP said: thinking___ Think about ..." - only "PIP said:" was spoken, while the bubble lit the
	// whole line): every unit of the chunk, each with its own cue - not the first alone.
	var out []string
	for _, unit := range units {
		if text := cleanRobotSpeechText(robotSafeFilter(unit.Text)); text != "" {
			out = append(out, formatAnimationCommand(normalizeActionParameter(unit.ActionParameter))+"... "+text)
		}
	}
	return strings.Join(out, " ")
}

func joinResponseChunks(chunks []string) string {
	return strings.TrimSpace(strings.Join(chunks, " "))
}

// displayNewlineRunLimit caps how many consecutive newlines a log/debug display line can show.
const displayNewlineRunLimit = 2

func collapseNewlineRuns(s string, maxRun int) string {
	var b strings.Builder
	run := 0
	for _, r := range s {
		if r == '\n' {
			run++
			if run > maxRun {
				continue
			}
		} else {
			run = 0
		}
		b.WriteRune(r)
	}
	return b.String()
}

func emitRawLLMDebug(raw string) {
	logger.LogDebugUI("RAW_LLM_RESPONSE_MARKED:\n" + collapseNewlineRuns(raw, displayNewlineRunLimit))
}

func emitMarkedPacketDebug(markedPacket string) {
	logger.LogDebugUI("BROBOT_MARKED_PACKET:\n" + collapseNewlineRuns(markedPacket, displayNewlineRunLimit))
}

func emitFilterPacketDebug(filteredPacket string) {
	logger.LogDebugUI("BROBOT_FILTER_PACKET:\n" + collapseNewlineRuns(filteredPacket, displayNewlineRunLimit))
}

func emitFinalLLMDisplay(esn, raw string) {
	logger.LogUI("LLM response for " + esn + ": " + collapseNewlineRuns(raw, displayNewlineRunLimit))
	GopodChatFeedAddLive(esn, collapseNewlineRuns(raw, displayNewlineRunLimit))
}

func appendPromptSection(promptBytes []byte, sectionBytes []byte) []byte {
	if len(sectionBytes) == 0 {
		return promptBytes
	}
	if len(promptBytes) > 0 && promptBytes[len(promptBytes)-1] != '\n' {
		promptBytes = append(promptBytes, '\n')
	}
	return append(promptBytes, sectionBytes...)
}

func loadScenarioPacketForMessage(message string) (loadedScenarioPacket, bool) {
	packets := loadScenarioPacketsForMessage(message)
	if len(packets) == 0 {
		return loadedScenarioPacket{}, false
	}
	return packets[0], true
}

// gopodMaxScenarioPackets: how many topic packs one question can load.
const gopodMaxScenarioPackets = 3

// loadScenarioPacketsForMessage returns every pack whose trigger is in the message, in registry
// order, up to gopodMaxScenarioPackets.
func loadScenarioPacketsForMessage(message string) []loadedScenarioPacket {
	out := gopodLoadPacketsByWords(message)
	own := gopodGameQuestionTopic(message)
	if own == "" {
		return out
	}
	// A card's own ask (ask N) lands on its own card first.
	for i, p := range out {
		if p.Name == own {
			return append(append([]loadedScenarioPacket{p}, out[:i]...), out[i+1:]...)
		}
	}
	for _, p := range gopodTopicRegistry() {
		if p.Name == own {
			if data, err := gopodReadTopicFacts(p.File); err == nil {
				return append([]loadedScenarioPacket{{Name: p.Name, File: p.File, Content: data}}, out...)
			}
		}
	}
	return out
}

// gopodLoadPacketsByWords: the topics a message's words load, best first.
func gopodLoadPacketsByWords(message string) []loadedScenarioPacket {
	normalizedMessage := strings.ToLower(message)
	registry := gopodTopicRegistry()
	if gopodBrobotsSettings.Lightning.On {
		var out []loadedScenarioPacket
		for _, t := range gopodLightningTopics(message, registry) {
			packetBytes, err := gopodReadTopicFacts(t.entry.File)
			if err != nil {
				logger.Println("Unable to load scenario packet file: " + err.Error())
				continue
			}
			out = append(out, loadedScenarioPacket{Name: t.entry.Name, File: t.entry.File, Content: packetBytes})
		}
		return out
	}
	var out []loadedScenarioPacket
	for _, packet := range registry {
		if len(out) >= gopodMaxScenarioPackets {
			break
		}
		for _, trigger := range packet.Triggers {
			if !gopodTriggerOwnMatch(normalizedMessage, strings.ToLower(trigger), packet.Name, registry) {
				continue
			}
			packetBytes, err := gopodReadTopicFacts(packet.File)
			if err != nil {
				logger.Println("Unable to load scenario packet file: " + err.Error())
				break
			}
			out = append(out, loadedScenarioPacket{Name: packet.Name, File: packet.File, Content: packetBytes})
			break
		}
	}
	return out
}

// gopodTriggerOwnMatch: the trigger is in the text as whole words, somewhere not inside another
// topic's longer trigger - "chocolate bingo" is the food topic's, so its "bingo" doesn't also load
// the bingo topic; "bingo" alone still does.
func gopodTriggerOwnMatch(text, trigger, owner string, registry []scenarioPacketEntry) bool {
	for start := 0; trigger != ""; {
		i := strings.Index(text[start:], trigger)
		if i < 0 {
			return false
		}
		i += start
		end := i + len(trigger)
		start = i + 1
		if (i > 0 && gopodIsWordByte(text[i-1])) || (end < len(text) && gopodIsWordByte(text[end])) {
			continue
		}
		if !gopodInsideLongerTrigger(text, i, end, owner, registry) {
			return true
		}
	}
	return false
}

// gopodInsideLongerTrigger: text[i:end] sits inside a longer trigger of another topic, found there
// as whole words.
func gopodInsideLongerTrigger(text string, i, end int, owner string, registry []scenarioPacketEntry) bool {
	for _, packet := range registry {
		if packet.Name == owner {
			continue
		}
		for _, other := range packet.Triggers {
			other = strings.ToLower(strings.TrimSpace(other))
			if len(other) <= end-i {
				continue
			}
			for from := i - len(other) + (end - i); from <= i; from++ {
				if from < 0 || from+len(other) > len(text) || text[from:from+len(other)] != other {
					continue
				}
				oEnd := from + len(other)
				if (from == 0 || !gopodIsWordByte(text[from-1])) && (oEnd == len(text) || !gopodIsWordByte(text[oEnd])) {
					return true
				}
			}
		}
	}
	return false
}

// gopodHasWholeWords: phrase appears in text with no letter or digit right before or after it.
func gopodHasWholeWords(text, phrase string) bool {
	if phrase == "" {
		return false
	}
	for start := 0; ; {
		i := strings.Index(text[start:], phrase)
		if i < 0 {
			return false
		}
		i += start
		end := i + len(phrase)
		before := i == 0 || !gopodIsWordByte(text[i-1])
		after := end == len(text) || !gopodIsWordByte(text[end])
		if before && after {
			return true
		}
		start = i + 1
	}
}

func gopodIsWordByte(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9')
}

// gopodFillPromptTokens puts the settings' marker and placeholder word into the reply rules
// ($ANIMATION_MARKER; $PLACEHOLDER_WORD/_THOUGHT are still filled for an older prompt that names
// them).
func gopodFillPromptTokens(prompt string) string {
	return strings.NewReplacer(
		"$ANIMATION_MARKER", gopodAnimationMarker,
		"$PLACEHOLDER_WORD", gopodBrobotsSettings.PlaceholderWord,
		"$PLACEHOLDER_THOUGHT", gopodBrobotsSettings.PlaceholderThought,
	).Replace(prompt)
}

// gopodReplyShapeSection is the reply shape (wire-pod_response_prompt.txt) for one brother: the
// marker filled in, and $REPLY_EXAMPLE his own example lines (reply_examples in
// gopod_brobots_settings.json).
func gopodReplyShapeSection(brobot string) string {
	data, err := os.ReadFile(canonicalBrobotResponsePromptPath)
	if err != nil {
		return ""
	}
	return strings.ReplaceAll(gopodFillPromptTokens(string(data)), "$REPLY_EXAMPLE", gopodBrobotsSettings.ReplyExamples[brobot])
}

// gopodQuestionFacts is what this question needs to know: the topic packs its words trigger
// (gopod_probes/topic_clusters/company/ops_manual/4_go_for_it/) and the Bingo note.
func gopodQuestionFacts(userMessage string) string {
	return gopodQuestionFactsFor("", userMessage)
}

// gopodQuestionFactsFor is gopodQuestionFacts for one Brobot: the points it gives out are kept for
// his say line and his take (gopodGivenPoints).
func gopodQuestionFactsFor(esn, userMessage string) string {
	var facts []byte
	var given []string
	notice := map[string][]string{} // the value points notice's parts (gopodNoticeSet)
	var summaryGiven []string       // points a summary ask scored (never said word for word)
	gopodArranged.Delete(esn)       // a new ask: nothing arranged yet
	defer func() {
		gopodGivenSet(esn, given)
		gopodSummaryGivenSet(esn, summaryGiven)
		gopodNoticeSet(esn, userMessage, notice)
	}()
	if gopodIsIntro(userMessage) {
		if gopodIntroWeather(userMessage) {
			if note := gopodBrobotsSettings.LiveWeatherNote; note != "" {
				if line, _ := gopodWeatherSayAt(esn, gopodWeatherPlace(userMessage)); line != "" {
					notice["weather"] = append(notice["weather"], gopodNoticeFill(gopodBrobotsSettings.BubbleNotices.ValuePoints.Weather, map[string]string{"line": line}))
					return note + " " + line
				}
			}
		}
		if packets := loadScenarioPacketsForMessage(userMessage); len(packets) > 0 {
			if _, point := gopodCoverageRevealFor(packets[0].Name, packets[0].Content, userMessage); point != "" { // "introduce yourself!" wins who we are
				notice["points"] = append(notice["points"], gopodNoticePoint(packets[0].Name, packets[0].Content, point))
			}
		}
		return ""
	}
	if sf := gopodSummaryFacts(esn, userMessage); sf != "" {
		var titles []string
		for _, it := range gopodSummaryItemsFor(esn) {
			titles = append(titles, it.topic)
		}
		notice["summary"] = []string{gopodNoticeFill(gopodBrobotsSettings.BubbleNotices.ValuePoints.Summary, map[string]string{"topics": strings.Join(titles, ", ")})}
		return sf
	}
	weatherAsk := gopodIsWeatherAsk(esn, userMessage)
	topicAsk := gopodDropCallName(gopodAnswerer(gopodBrobotName(esn)), userMessage) // "Hey DOC, ..." isn't about Doc
	gopodRememberAsk(topicAsk)
	packets := gopodTopicPackets(topicAsk)
	if weatherAsk {
		packets = nil
	}
	packets = gopodExperiencePacks(topicAsk, packets)
	if weatherAsk {
		packets = nil // a weather take has no value point
	}
	if e := gopodExperienceAsked(topicAsk); e != nil && e.RunPack != "" && !gopodExperienceRan(e) && !weatherAsk {
		if card, ok := gopodTopicFileByName(e.RunPack); ok { // a song that hasn't played yet is teased, and the ask still scores
			if line := gopodCardPoint(card.Path, topicAsk); line != "" {
				notice["points"] = append(notice["points"], line)
			}
		}
	}
	songAsk := gopodExperienceAsked(topicAsk) != nil // a song's pre/post is whether it played, not a topic's coverage
	for _, packet := range packets {
		if note := gopodTopicPrePost(packet.Name, gopodTopicTouched(packet.Name)); note != "" && !songAsk {
			facts = appendPromptSection(facts, []byte(note))
		}
		if line, sf, ok := gopodTopicSummary(packet.Name, topicAsk); ok {
			if _, point := gopodCoverageRevealFor(packet.Name, packet.Content, topicAsk); point != "" {
				given = append(given, point)
				summaryGiven = append(summaryGiven, point)
			}
			facts = appendPromptSection(facts, []byte(sf))
			if t, found := gopodTopicFileByName(packet.Name); found && (gopodArrangedLine(esn) == "" || gopodHasWholeWords(strings.ToLower(topicAsk), strings.ToLower(strings.TrimSpace(t.Label)))) {
				if flat := gopodArrangeSummary(t.Summary); flat != "" {
					gopodArranged.Store(esn, flat) // a summary ask: its summary's first part, said first
					logger.Println("BROBOT_ARRANGE " + gopodBrobotName(esn) + " (summary): " + flat)
				}
			}
			notice["points"] = append(notice["points"], line)
			logger.Println("BROBOT_TOPIC_SUMMARY=" + packet.Name)
		} else {
			packFacts, point := gopodCoverageRevealFor(packet.Name, packet.Content, topicAsk)
			facts = appendPromptSection(facts, packFacts)
			if point != "" {
				given = append(given, point)
				notice["points"] = append(notice["points"], gopodNoticePoint(packet.Name, packet.Content, point))
			}
			logger.Println(fmt.Sprintf("BROBOT_SCENARIO_PACKET_LOADED=%s file=%s bytes=%d", packet.Name, packet.File, len(packet.Content)))
		}
	}
	if note := gopodBrobotsSettings.LiveWeatherNote; note != "" && (gopodHasWholeWords(strings.ToLower(userMessage), "weather") || gopodNativeTakeIs(gopodBrobotName(esn), "weather", userMessage)) {
		if line, live := gopodWeatherSayAt(esn, gopodWeatherPlace(userMessage)); line != "" {
			said := line
			if words := gopodWeatherNowWords(gopodWeatherPlace(userMessage)); live && words != "" {
				said = words // the sky and the time of day, no numbers to repeat
			}
			facts = appendPromptSection(facts, []byte(note+" "+said))
			notice["weather"] = append(notice["weather"], gopodNoticeFill(gopodBrobotsSettings.BubbleNotices.ValuePoints.Weather, map[string]string{"line": line}))
			logger.Println(fmt.Sprintf("BROBOT_LIVE_WEATHER=added live=%v", live))
		}
	}
	if _, note := gopodDizzy(gopodBrobotName(esn), userMessage); note != "" {
		facts = appendPromptSection(facts, []byte(note))
		logger.Println("BROBOT_DIZZY_ASK=" + gopodBrobotName(esn))
	}
	if searched := gopodSearchFacts(userMessage); searched != "" {
		facts = appendPromptSection(facts, []byte(searched))
		notice["search"] = append(notice["search"], gopodNoticeFill(gopodBrobotsSettings.BubbleNotices.ValuePoints.Search, map[string]string{"search": gopodSearchQuery(userMessage)}))
		logger.Println("BROBOT_SYSTEM_SEARCH=added")
	}
	if note := gopodManagerQRNote(); note != "" {
		facts = appendPromptSection(facts, []byte(note))
		logger.Println("BROBOT_QR_NOTE=added")
	}
	for _, note := range gopodExperienceFacts(esn, userMessage) {
		facts = appendPromptSection(facts, []byte(note))
		logger.Println("BROBOT_EXPERIENCE_NOTE=added " + note)
	}
	if len(facts) == 0 && strings.TrimSpace(userMessage) != "" && !gopodIsThanks(userMessage) {
		// lookups first: the flat look-up's card, before any riff
		if fact, looked := gopodLookupFact(gopodBrobotName(esn), userMessage); len(gopodLookup(userMessage)) > 0 && strings.TrimSpace(fact) != "" {
			hits := gopodLookup(userMessage)
			flat := ""
			if gopodArrangeFrom(hits) {
				if line := gopodCardPoint(hits[0].Path, topicAsk); line != "" {
					notice["points"] = append(notice["points"], line)
				}
				if flat = gopodArrangeCardLine(hits[0].Path, userMessage); flat == "" {
					flat = gopodArrange(fact)
				}
			}
			if flat != "" {
				// thinking process 3: the flat line, said first; the model only colours it
				gopodArranged.Store(esn, flat)
				facts = appendPromptSection(facts, []byte(gopodBrobotsSettings.Arrange.Note+" "+flat))
				logger.Println("BROBOT_ARRANGE " + gopodBrobotName(esn) + ": " + flat)
				return string(facts)
			}
			facts = appendPromptSection(facts, []byte(fact))
			logger.Println("BROBOT_LOOKUP_FACT=added " + strings.Join(looked, ", "))
			return string(facts)
		}
		facts = appendPromptSection(facts, []byte(gopodBrobotsSettings.OffTopicNote))
		logger.Println("BROBOT_OFF_TOPIC_NOTE=added")
	}
	return string(facts)
}

// Flavour lists.
var gopodSnippetLast = struct {
	sync.Mutex
	line map[int]string
}{line: map[int]string{}}

// gopodScriptedSnippet picks this Brobot's line for one place in the reply ("start" or "end"): the
// first entry that matches - its topic pack loaded, bingo_not_played, thanks (a thank-you),
// reply_mentions one of its words in reply, or any - and is his own or shared.
func gopodScriptedSnippet(esn, userMessage, at, reply string) string {
	if at == "start" && (gopodHasWholeWords(strings.ToLower(userMessage), "weather") || gopodNativeTakeIs(gopodBrobotName(esn), "weather", userMessage)) && !gopodManagerTookWeather() {
		kind := "report"
		if gopodIsFollowingUp(esn) {
			kind = "confirm"
		}
		if line := gopodWeatherReportLine(esn, gopodWeatherPlace(userMessage), kind); line != "" {
			if sky := gopodWeatherSkyLine(gopodWeatherPlace(userMessage)); kind == "report" && sky != "" {
				line += " " + sky
			}
			return line
		}
		if line, _ := gopodWeatherSayAt(esn, gopodWeatherPlace(userMessage)); line != "" {
			return line
		}
	}
	if line, _ := gopodDizzy(gopodBrobotName(esn), userMessage); at == "start" && line != "" {
		return line
	}
	if at == "start" && gopodBrobotsSettings.SystemSearch.ResultsRole == "" {
		if line := gopodSearchLine(userMessage); line != "" {
			return line
		}
	}
	if at == "start" && gopodSayLine(esn) != "" {
		return ""
	}
	loaded := map[string]bool{}
	for _, packet := range loadScenarioPacketsForMessage(userMessage) {
		loaded[packet.Name] = true
	}
	lowerReply := strings.ToLower(reply)
	for n, s := range gopodBrobotsSettings.ScriptedSnippets.Lines {
		where := s.At
		if where == "" {
			where = "start"
		}
		if where != at || (s.Brobot != "" && s.Brobot != gopodBrobotName(esn)) {
			continue
		}
		if s.When == "reminder" {
			if s.Chance > 0 && rand.Float64() >= s.Chance {
				continue
			}
			if line := gopodReminderLineFor(esn, userMessage); line != "" {
				return line
			}
			continue
		}
		match := loaded[s.When] || gopodExperienceWhen(s.When, userMessage) ||
			(s.When == "thanks" && gopodIsThanks(userMessage)) || s.When == "any"
		if s.When == "reply_mentions" {
			for _, w := range s.Words {
				match = match || gopodHasWholeWords(lowerReply, strings.ToLower(w))
			}
		}
		if match && (s.Chance <= 0 || rand.Float64() < s.Chance) {
			return gopodPickSnippetLine(n, s.Lines)
		}
	}
	return ""
}

// gopodPickSnippetLine picks one line of an entry, never the same one twice in a row.
func gopodPickSnippetLine(entry int, lines []string) string {
	gopodSnippetLast.Lock()
	defer gopodSnippetLast.Unlock()
	pick := lines[rand.Intn(len(lines))]
	for len(lines) > 1 && pick == gopodSnippetLast.line[entry] {
		pick = lines[rand.Intn(len(lines))]
	}
	gopodSnippetLast.line[entry] = pick
	return pick
}

// gopodDropSnippetCopy drops the LLM's own copy of a snippet, so it isn't said twice.
func gopodDropSnippetCopy(snippet, reply string) string {
	for _, s := range []string{snippet, strings.TrimRight(snippet, "!.?")} {
		reply = regexp.MustCompile(`(?i)`+regexp.QuoteMeta(s)+`[!.?]*`).ReplaceAllString(reply, "")
	}
	return strings.TrimSpace(regexp.MustCompile(`[ \t]{2,}`).ReplaceAllString(reply, " "))
}

// gopodStitchSnippet puts the snippet at the front of the reply, right after its cue word
// ("confused___ No - I'm on GOPOD! Ugh, TikTok..."), so the cue still plays first and the snippet
// is shown, spoken and remembered as his.
func gopodStitchSnippet(snippet, reply string) string {
	if snippet == "" {
		return reply
	}
	reply = gopodDropSnippetCopy(snippet, gopodPrepareReply(reply))
	if word, rest := gopodBareLeadingCue(reply); word != "" {
		reply = word + gopodAnimationMarker + " " + rest
	}
	if loc := gopodAnimationMarkerPattern.FindStringIndex(reply); loc != nil &&
		strings.TrimFunc(reply[:loc[0]], func(r rune) bool { return !unicode.IsLetter(r) }) == "" {
		return reply[:loc[1]] + snippet + gopodThoughtGap() + reply[loc[1]:]
	}
	return snippet + gopodThoughtGap() + reply
}

// gopodStitchEndSnippet puts the snippet at the end of the reply.
func gopodStitchEndSnippet(snippet, reply string) string {
	if snippet == "" {
		return reply
	}
	return gopodDropSnippetCopy(snippet, reply) + gopodThoughtGap() + snippet
}

// Thoughts as paragraphs.
func gopodThoughtGap() string {
	if gopodBrobotsSettings.LiveSplit.ThoughtLines {
		return "\n"
	}
	return " "
}

// gopodEmojiSwap: an emoji many screens can't draw (a box instead) swapped for one they can
// (emoji_swaps).
func gopodEmojiSwap(text string) string {
	for from, to := range gopodBrobotsSettings.EmojiSwaps {
		if from != "" {
			text = strings.ReplaceAll(text, from, to)
		}
	}
	return text
}

// gopodThoughtBreaks: a new line after an emoji that closes a thought - one followed by a new
// sentence (a capital or a quote).
var gopodThoughtEmojiRe = regexp.MustCompile(`((?:[\x{1FA00}-\x{1FAFF}\x{1F600}-\x{1F64F}\x{1F300}-\x{1F5FF}\x{1F680}-\x{1F6FF}\x{1F900}-\x{1F9FF}\x{2600}-\x{26FF}\x{2700}-\x{27BF}\x{2B50}\x{FE0F}\x{200D}])+)[ \t]+(\p{Lu}|["'\x{201C}])`)

func gopodThoughtBreaks(text string) string {
	if !gopodBrobotsSettings.LiveSplit.ThoughtLines {
		return text
	}
	for i := 0; i < 2; i++ {
		text = gopodThoughtEmojiRe.ReplaceAllString(text, "${1}\n${2}")
	}
	return text
}

// gopodBubbleSegments: a Brobot's bubble, one response segment to a line (thought_lines) - a segment
// ends at the first sentence end once it has live_split.segment_words words; a short sentence joins
// the next. Only the bubble's lines change: no pause pieces added, so speech and highlighting stay.
var gopodSegmentEndRe = regexp.MustCompile(`[.!?\x{2026}]["'\x{201D})]*([ \t]+)\x{2063}?(?:\p{Lu}|["'\x{201C}\d])`)

func gopodBubbleSegments(text string) string {
	n := gopodBrobotsSettings.LiveSplit.SegmentWords
	if !gopodBrobotsSettings.LiveSplit.ThoughtLines || n <= 0 {
		return text
	}
	var b strings.Builder
	from, last := 0, 0
	for _, m := range gopodSegmentEndRe.FindAllStringSubmatchIndex(text, -1) {
		seg := text[from:m[2]]
		if i := strings.LastIndex(seg, "\n"); i >= 0 {
			seg = seg[i+1:]
		}
		if len(strings.Fields(strings.ReplaceAll(seg, "\u2063", " "))) < n {
			continue
		}
		b.WriteString(text[last:m[2]])
		b.WriteString("\n")
		last, from = m[3], m[3]
	}
	b.WriteString(text[last:])
	return b.String()
}

// No web addresses or links in a reply.
var gopodWebLinkPattern = regexp.MustCompile(`(?i)(?:https?://|www\.)[^\s]+|\b[a-z0-9-]+(?:\.[a-z0-9-]+)*\.(?:com|net|org|ca|io|co|tv|app|ly|me|gg|us|uk|info|biz)\b(?:/[^\s]*)?`)
var gopodLinkTailPattern = regexp.MustCompile(`[.,!?;:)\]]+$`)

func gopodDropWebLinks(text string) string {
	keep := strings.ToLower(gopodBrobotsSettings.WebLinks.KeepWith)
	out := gopodWebLinkPattern.ReplaceAllStringFunc(text, func(link string) string {
		tail := gopodLinkTailPattern.FindString(link)
		host := regexp.MustCompile(`(?i)^(?:https?://)?(?:www\.)?`).ReplaceAllString(strings.TrimSuffix(link, tail), "")
		if i := strings.IndexAny(host, "/?#"); i >= 0 {
			host = host[:i]
		}
		if keep == "" || !strings.Contains(strings.ToLower(host), keep) {
			return tail
		}
		return host + tail
	})
	return regexp.MustCompile(`[ \t]{2,}`).ReplaceAllString(out, " ")
}

// gopodBrobotsPromptBytes: the shared Brobots prompt - clusters/brobots.md, its blocks joined with
// a blank line between them (the old prompt file, byte for byte).
func gopodBrobotsPromptBytes() ([]byte, error) {
	var blocks []string
	for _, b := range gopodBrobotsSettings.BrobotsPrompt.Blocks {
		blocks = append(blocks, strings.Join(b, "\n"))
	}
	if len(blocks) == 0 {
		return nil, errors.New("brobots_prompt has no blocks (brobots.md)")
	}
	return []byte(strings.Join(blocks, "\n\n") + "\n"), nil
}

func loadCanonicalBrobotPrompt(userMessage string) (string, int, bool) {
	responsePromptBytes, responseErr := os.ReadFile(canonicalBrobotResponsePromptPath)
	identityPromptBytes, identityErr := gopodBrobotsPromptBytes()
	corePromptBytes, coreErr := os.ReadFile(canonicalGOPODCorePromptPath)
	if responseErr == nil && identityErr == nil && coreErr == nil {
		promptBytes := make([]byte, 0, len(responsePromptBytes)+1+len(identityPromptBytes)+1+len(corePromptBytes))
		promptBytes = appendPromptSection(promptBytes, identityPromptBytes)
		promptBytes = appendPromptSection(promptBytes, corePromptBytes)
		return string(promptBytes), len(promptBytes), false
	}
	if responseErr != nil {
		logger.Println("Unable to load canonical Brobot response prompt file: " + responseErr.Error())
	}
	if identityErr != nil {
		logger.Println("Unable to load canonical Brobot identity prompt file: " + identityErr.Error())
	}
	if coreErr != nil {
		logger.Println("Unable to load GOPOD core prompt file: " + coreErr.Error())
	}
	if strings.TrimSpace(vars.APIConfig.Knowledge.OpenAIPrompt) != "" {
		prompt := strings.TrimSpace(vars.APIConfig.Knowledge.OpenAIPrompt)
		return prompt, len([]byte(prompt)), true
	}
	defaultPrompt := gopodBrobotsSettings.SystemSpeech.DefaultPrompt
	return defaultPrompt, len([]byte(defaultPrompt)), false
}

func gopodHelpLookup(text string) string {
	hl := gopodBrobotsSettings.HelpLookup
	low := strings.ToLower(text)
	asked := false
	for _, w := range hl.Words {
		if w = strings.ToLower(strings.TrimSpace(w)); w != "" && strings.Contains(low, w) {
			asked = true
			break
		}
	}
	if !asked || hl.Max <= 0 {
		return ""
	}
	// lookups first: an ask the game's own cards answer ("how do I start?") is the game's, not the
	// system menu's
	for _, c := range gopodLookup(text) {
		if gopodInFolderHolding(c.Path, "game") {
			return ""
		}
	}
	skip := map[string]bool{}
	for _, w := range hl.Skip {
		skip[strings.ToLower(w)] = true
	}
	var words []string
	for _, w := range strings.Fields(gopodLooseWords(text)) {
		if len(w) > 2 && !skip[w] {
			words = append(words, w)
		}
	}
	type item struct {
		cmd, about string
		group      int
	}
	var items []item
	tours := map[int][]string{} // group -> its tour sentences
	for g, mg := range gopodSystemMenuGroups() {
		tours[g] = mg.Tour
		for _, it := range mg.Items {
			items = append(items, item{strings.TrimSpace(it.Cmd), strings.TrimSpace(it.About), g})
		}
	}
	type scored struct {
		it    item
		score int
	}
	var best []scored
	for _, it := range items {
		if it.cmd == "" {
			continue
		}
		cmd, about := " "+gopodLooseWords(it.cmd)+" ", " "+gopodLooseWords(it.about)+" "
		root := strings.Join(strings.Fields(it.cmd)[:1], "")
		s := 0
		for _, w := range words {
			switch {
			case strings.Contains(cmd, " "+w+" "):
				s += 3
			case strings.Contains(about, " "+w+" "):
				s += 2
			}
			for _, sentence := range tours[it.group] {
				if strings.Contains(sentence, root) && strings.Contains(" "+gopodLooseWords(sentence)+" ", " "+w+" ") {
					s++
					break
				}
			}
		}
		if s > 0 {
			best = append(best, scored{it, s})
		}
	}
	if len(best) == 0 {
		return ""
	}
	sort.SliceStable(best, func(a, b int) bool { return best[a].score > best[b].score })
	if len(best) > hl.Max {
		best = best[:hl.Max]
	}
	lines := []string{hl.Header}
	for _, b := range best {
		lines = append(lines, strings.NewReplacer("{cmd}", b.it.cmd, "{about}", b.it.about).Replace(hl.Item))
	}
	return strings.Join(lines, "\n")
}

// gopodBrobotsPersonaFor: the shared Brobots prompt without the Brobots' own persona blocks
// (brobots_prompt.own_blocks, by number) - for DOC and PIP.
func gopodBrobotsPersonaFor(prompt string) string {
	bp := gopodBrobotsSettings.BrobotsPrompt
	for _, n := range bp.OwnBlocks {
		i, err := strconv.Atoi(strings.TrimSpace(n))
		if err != nil || i < 0 || i >= len(bp.Blocks) {
			continue
		}
		if block := strings.Join(bp.Blocks[i], "\n"); block != "" {
			prompt = strings.Replace(prompt, block, "", 1)
		}
	}
	return strings.TrimSpace(regexp.MustCompile(`\n{3,}`).ReplaceAllString(prompt, "\n\n"))
}
