# GeoGuess

A geo guesser game for [signalbot](https://github.com/robdevops/signalbot).
`/geo` posts a street-level photo, and players guess where it was taken by
sending a location or typed coordinates. When time is up, the bot names
the place and ranks players by how far off they were. A game is 5 rounds.

```
/geo                 start a game (rounds of GEO_ROUND, default 3 minutes)
/geo 90s | /geo 5m   rounds of that length (30s to 30m)
/geo europe          a game in a continent or countries (/geo AU,NZ)
/geo start           start the lobby now, once 2 have joined (starter only)
/geo wait            the lobby waits 30s longer (starter only; Signal)
/geo end, /geo stop  finish now, or call off the lobby (starter only)
/geo skip            skip this round without scoring (starter only)
/geo scores          this chat's totals over the last 7 days
```

## How to play

- **Join:** in a group, press ✅ under `/geo`'s answer (on
  Telegram, Discord and Slack), or react to it with any emoji (on Signal,
  and anywhere else too). The starter must join too. On Signal it starts
  30s after the last join, once at least 2 have joined; with buttons only
  the starter's ▶️ starts it. It is called off after 15 minutes
  without starting.
- **Lobby buttons:** on Telegram, Discord and Slack, the lobby's message
  has one row: `✅ N` for anyone, the starter too, to join, or,
  pressed again, to leave (a toggle; N is how many are in), then for the starter only `Rounds: 3`, which switches
  between what `/geo` opened with and double that (within 44 minutes a
  game; at the most, "Already the most."), `▶️` once 2 have joined
  (the press counts as their join), and `✖️`. The round length is
  what `/geo` (or `GEO_ROUND`) gives. The row updates with each join,
  leave and change. On Signal, type `/geo start`, `/geo end` or `/geo wait`.
- **Telegram:** the bot sees reactions only as the group's admin. With
  privacy mode on (the default), reply to the round's photo to guess.
- **DMs:** there is no lobby. The game starts at once: `/geo` says how
  many rounds of what length, and round 1's photo follows 2 seconds
  later. A round ends as soon as you guess.
- **Photos not ready:** the game starts once each round has its photo
  ("🔎 Fetching spots for 5 rounds…"); after 5 minutes it plays the
  rounds it found, or is called off with none.
- **Answer:** send a location (Signal: **+** → Location; Telegram:
  📎 → Location), or type coordinates such as `-37.81, 144.96`.
- **Points:** the nearest guess wins a round. Most round wins takes the
  game, with points shown alongside. A tie gets a tie-breaker round.
- **Early end:** a round ends once all players have guessed.
- **⏰ with 5 seconds left** on each round's photo (😱 on Telegram, which
  allows only some emoji as reactions; a counted guess gets 👀 there,
  📍 elsewhere).
- **No repeats:** none of the last 1,000 photos comes round again soon.
- **After:** for an hour, a reply to the game's messages that asks the
  bot gets "That game is over. Start another with /geo."

## Quick start

You need signalbot at `c57871e` or newer, and Go 1.27 or newer.

**The quick way**, with signalbot `29bba8b` or newer, on Linux amd64 or arm64:

```
sudo signalbot addon install geo
```

That downloads the nightly build of `main`, checks it against the release's
`SHA256SUMS`, puts it in `/opt/signalbot-addons`, and writes the server
in step 3, enabled, to `/etc/signalbot/mcp.d/geo.json`. Then set
`GEO_MAPILLARY_TOKEN` (step 2), point `MCP_CONFIG` at `/etc/signalbot/mcp.d` in signalbot's environment file
(`/etc/signalbot.env`), restart signalbot, and send `/geo`.
`sudo signalbot addon disable geo` turns it off, and `enable` on again; see
[Installing an addon](https://github.com/robdevops/signalbot/blob/main/docs/FILES_LINKS_TOOLS_MCP.md#installing-an-addon).

Or by hand:

1. **Build it:**

   ```
   git clone https://github.com/robdevops/GeoGuess.git
   cd GeoGuess
   CGO_ENABLED=0 go build -ldflags='-s -w' -o /tmp/geoguess . && sudo install -D -m 755 /tmp/geoguess /opt/signalbot-addons/geoguess
   ```

   Or skip building: download the nightly build of `main` (untested; each
   one replaces the last at
   [releases/tag/nightly](https://github.com/robdevops/GeoGuess/releases/tag/nightly),
   Linux amd64 and arm64):

   ```
   curl -fsSLO https://github.com/robdevops/GeoGuess/releases/download/nightly/geoguess-addon-linux-amd64.tar.gz
   curl -fsSLO https://github.com/robdevops/GeoGuess/releases/download/nightly/SHA256SUMS
   sha256sum -c --ignore-missing SHA256SUMS
   tar -xzf geoguess-addon-linux-amd64.tar.gz && sudo install -D -m 755 geoguess-addon-linux-amd64/geoguess /opt/signalbot-addons/geoguess
   ```

2. **Get a Mapillary token.** Register an app at
   [mapillary.com/dashboard/developers](https://www.mapillary.com/dashboard/developers)
   and copy its client token (`MLY|…`). Put it in signalbot's environment
   file (`/etc/signalbot.env`):

   ```
   GEO_MAPILLARY_TOKEN=MLY|…
   ```

   Without it, photos come from Panoramax only, in France unless
   `GEO_REGIONS` says otherwise.

3. **Add it to the MCP servers file** (`MCP_CONFIG`). It must be called
   `geo`. `chats: ["all"]` plays in every group; list group IDs to limit
   it, and add `"dms": true` to play in DMs too. `react` is for the 📍
   on a counted guess and the ⏰ with 5 seconds left (👀 and 😱 on
   Telegram).

   ```jsonc
   "geo": {
     "command": "/opt/signalbot-addons/geoguess",
     "chat_commands": {"geo": {"tool": "geo", "direct": true, "example": "/geo 3m", "timeout": "60s"}},
     "addon": {"chats": ["all"], "post": true, "react": true, "watch": true, "watch_max": "1h"}
   }
   ```

   With `MCP_CONFIG` a directory, such as `/etc/signalbot/mcp.d`, put it
   in a file of its own there, `geo.json`, as `{"mcpServers": {…}}`.

4. **Restart signalbot** and type `/geo` in the group.

Everything else has a sensible default. All the settings, the
permissions, and the Docker and systemd notes are in
[docs/DETAILS.md](docs/DETAILS.md#settings-in-full).

## Credits and privacy

Photos come from Mapillary and Panoramax, and place names from Nominatim.
Each round's results credit the photo's author, source and licence. Nothing
goes to the bot's model: commands and guesses never reach one. GeoGuess
never logs names or message text.

More: [docs/DETAILS.md](docs/DETAILS.md)
