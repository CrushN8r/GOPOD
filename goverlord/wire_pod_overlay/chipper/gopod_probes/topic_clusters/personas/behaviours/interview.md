# The interview
- **words:** interview, start lines, interview ready
- **ask:** How does the interview start?
- **chain:** Goverlord - the scripted interview's own words
- **see also:** game-runs, system/preshow
- **summary:** How the scripted interview starts: the interview-ready line, then PLAYHEAD and CHALK's opening lines.
---

## Interview script (interview_script)
1. llm_ready_text: We here, are Interview Ready

## Alright. Backstage just gave us the nod— it's that (interview_script.start_lines.0)
1. who: PLAYHEAD reporter
2. text: Alright. Backstage just gave us the nod— it's that time.

## The whole thing's written. It's ready. It's happen (interview_script.start_lines.1)
1. who: CHALK reporter
2. text: The whole thing's written. It's ready. It's happening.

## Interview... starts... now. (interview_script.start_lines.2)
1. who: PLAYHEAD reporter
2. text: Interview... starts... now.

## Interview build (interview_build)
1. default_ask: Tell us about {topic}.

## experience_moves, in order (experience_moves[])
1. If you're watching, tell Goverlord to start {run}!
2. If you're watching, tell Goverlord to start {run}, and see for yourself!
3. If you're watching, tell Goverlord to start {run} - we're ready when you are!
4. If you're watching, tell Goverlord to start {run}. Go on, we'll wait!
5. If you're watching, tell Goverlord to start {run}. You won't regret it!
