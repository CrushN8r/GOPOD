# Weather - who does what
- **words:** weather, the weather, forecast, temperature, weather details, whether, location, offline, military time
- **ask:** Who gets the weather?
- **chain:** Goverlord > KEYS > PLAYHEAD > GIT REPO > CACHE PYC
- **owner:** Brobot 1
- **see also:** weather_run.md, duo-handoff.md, keynote-vale.md, playhead-zuminto.md, git-repo.md, cache-pyc.md, brobot-1.md, crushn8r_crewd_news_station.md, state_capitals
- **summary:** Who gets the weather: Goverlord hands it to KEYS, KEYS to PLAYHEAD, his intern Git Repo fetches it, Cache PYC displays it, and the Brobots perform it.
---

## The weather chain
1. Goverlord hands the weather to KEYS - KEYS holds the weather API key.
2. KEYS hands it to PLAYHEAD - the weather API, with the location and the time.
3. Getting the weather details is intern GIT REPO's assignment, from PLAYHEAD - watching the USB ports is his assignment too.
4. GIT REPO hands the weather details to intern CACHE PYC, to display.
5. CACHE PYC's assignment is to display the weather details - the details stay GIT REPO's responsibility.
6. The Brobots perform the weather run - Brobot 1 gives the report, Brobot 2 confirms it.

## Live weather (live_weather)
1. military_label: Hours Military Time
2. offline_text: It appears as though we're offline! Only thing left to do is step outside, then GOPOD Yourself!!

## The weather RUN, mapped to the API - the run's steps (weather_run.md) > the piece said > the call > its fields (live_weather.api_map[])
1. 1, 6 > [evening] > none > this computer's clock
2. 2 > {place} > geocode > name, state, country
3. 2 > {date} > weather > dt, timezone
4. 2, 7 > {temp} > weather > main.temp
5. 2 > {sky} > weather > weather.0.description
6. 2, 7 > {time} > weather > dt, timezone
7. 2 > {sky line} > weather > weather.0.description, dt, timezone
8. 3, 8 > {for the take} > weather > weather.0.description, dt, timezone

## The API's two calls, OpenWeatherMap (live_weather.api_calls)
1. geocode: api.openweathermap.org/geo/1.0/direct
2. weather: api.openweathermap.org/data/2.5/weather

## A question about the weather, not for it - an ask that starts with one of these words gets this card, not a weather run (weather_about)
1. words: who | which
