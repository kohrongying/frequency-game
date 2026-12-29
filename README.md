# Frequency

A cooperative party game for phones, for up to 12 players.

Each player gets a pair of opposites, such as dry / wet, and a secret arrow somewhere
between them. They write an answer that belongs at that spot. The group then moves one
shared marker to where they think the answer sits. There is one group score and no winner.

Play it at [same-frequency.netlify.app](https://same-frequency.netlify.app).

## How it works

| Folder | What it is |
| --- | --- |
| `apps/web` | React app, hosted on Netlify |
| `apps/api` | Go API, on Cloud Run in Singapore. It deals arrows, scores and moves the game on |
| `firebase` | Realtime Database rules, which keep arrows secret, and the emulator tests |

Phones send commands to the API and get every update from the Realtime Database. The one
exception is the shared marker, which phones write straight to the database. Players are
signed in anonymously, so there are no accounts.

## Run it locally

You need Go 1.26, Node 22 or later, the `gcloud` CLI, and a Firebase project with anonymous
sign-in on, a Realtime Database, and the rules from this repo published (see below).

1. Copy `apps/api/.env.example` to `apps/api/.env.local`, and `apps/web/.env.example` to
   `apps/web/.env.local`. Fill in your project's values and follow the notes in each file.
2. Run `npm install` in `apps/web`.
3. Let the API use your project: `gcloud auth application-default login`
4. In separate terminals, run `make run` and `make web-dev`, then open http://localhost:5173.

In local development each browser tab is its own player, so you can play a whole game in one
browser. Paste the link into a new tab rather than duplicating one. In the published app it
is one player per browser.

### On a phone on the same Wi-Fi

Find your computer's address (on a Mac, `ipconfig getifaddr en0`) and use it for `<ip>`:

1. In `apps/api/.env.local`, set
   `ALLOWED_ORIGINS=http://localhost:5173,http://<ip>:5173`, then restart `make run`.
2. Instead of `make web-dev`, run this from `apps/web`:

   ```bash
   VITE_API_BASE_URL=http://<ip>:8080 npm run dev -- --host
   ```

3. Open `http://<ip>:5173` on the phone.

## Tests

| Command | What it checks |
| --- | --- |
| `make test` | Game engine: scoring, phases, and what phones may see |
| `make test-rules` | Database rules |
| `make test-api` | The API with real sign-ins and rules |
| `make test-game` | A full five-player game in Chrome |

The last three use the Firebase emulators. They need the Firebase CLI, Java 21 or later, and
`npm install` in `firebase`. `make test-game` also needs Google Chrome, and `npm install` in
`apps/web`.

## Deploy

Pushing to `main` deploys both apps:

- **Web:** Netlify, using `netlify.toml`. Its `VITE_*` variables are set in Netlify.
- **API:** `.github/workflows/deploy-api.yml`, when `apps/api` changes. Its environment
  variables are set on the Cloud Run service. `ALLOWED_ORIGINS` must list the web app's address.

Database rules are published by hand, from `firebase`:

```bash
firebase deploy --only database --project <project id>
```

A database has only one set of rules, so this replaces whatever is there.

## Still to do

- **Test on real phones.** Dragging has only been tested in desktop Chrome. On an iPhone and
  an Android phone, look for the page scrolling during a drag, and for layout problems as
  Safari's toolbar changes height.
- **Play a full game on the live site.** The full-game test has only run on the emulators.
- **Delete abandoned rooms.** A daily job should remove rooms idle for 24 hours. Until then,
  a room is deleted only when everyone leaves it.
- **Check the guessing time.** 30 seconds may be too short for a group. The lobby offers 20,
  30 and 45.

Not planned for this version: a second round, a TV view, player-written categories and a
word filter.
