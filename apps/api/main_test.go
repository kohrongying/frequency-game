package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"frequency-api/internal/game"
)

// These tests run the whole API against the Firebase emulators: make test-api.

type harness struct {
	t   *testing.T
	url string
	ip  string
}

type phone struct {
	*harness
	uid, token string
}

func setup(t *testing.T) *harness {
	if os.Getenv("FIREBASE_AUTH_EMULATOR_HOST") == "" {
		t.Skip("needs the Firebase emulators, run make test-api")
	}
	t.Parallel()
	handler, err := newHandler(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	// A separate address for each test, so they do not share a join limit.
	return &harness{t, server.URL, fmt.Sprintf("10.%d.%d.%d", rand.IntN(256), rand.IntN(256), rand.IntN(256))}
}

func request(method, url, token string, header http.Header, body any) (int, []byte, http.Header) {
	raw, isRaw := body.(string)
	if !isRaw {
		b, _ := json.Marshal(body)
		raw = string(b)
	}
	req, err := http.NewRequest(method, url, strings.NewReader(raw))
	if err != nil {
		panic(err)
	}
	for k, v := range header {
		req.Header[k] = v
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		panic(err)
	}
	defer res.Body.Close()
	out, _ := io.ReadAll(res.Body)
	return res.StatusCode, out, res.Header
}

// phone signs in anonymously, as the web app does.
func (h *harness) phone() *phone {
	h.t.Helper()
	status, out, _ := request("POST", "http://"+os.Getenv("FIREBASE_AUTH_EMULATOR_HOST")+
		"/identitytoolkit.googleapis.com/v1/accounts:signUp?key=any", "", nil, map[string]bool{"returnSecureToken": true})
	var res struct{ IDToken, LocalID string }
	if err := json.Unmarshal(out, &res); err != nil || status != 200 {
		h.t.Fatalf("sign-in failed: %d %s", status, out)
	}
	return &phone{h, res.LocalID, res.IDToken}
}

type m = map[string]any

func (p *phone) send(method, path string, body any) (int, string) {
	status, out, _ := request(method, p.url+path, p.token, http.Header{"X-Forwarded-For": {"1.2.3.4, " + p.ip}}, body)
	return status, string(out)
}

func (p *phone) want(status int, method, path string, body any) string {
	p.t.Helper()
	got, out := p.send(method, path, body)
	if got != status {
		p.t.Fatalf("%s %s: got %d %s, want %d", method, path, got, out, status)
	}
	return out
}

func dbURL(path string) string {
	host, query, _ := strings.Cut(os.Getenv("FIREBASE_DATABASE_URL"), "?")
	return "http://" + host + "/" + path + ".json?" + query
}

// phoneDB reads or writes the database as a phone would, under the rules.
func (p *phone) phoneDB(method, path string, body any) (int, []byte) {
	status, out, _ := request(method, dbURL(path)+"&auth="+p.token, "", nil, body)
	return status, out
}

func (p *phone) move(code string, phaseID, value, grab int) int {
	status, _ := p.phoneDB("PUT", "live/"+code+"/needle", game.Needle{Value: value, By: p.uid, Grab: grab, PhaseID: phaseID})
	return status
}

func (h *harness) admin(method, path string, body any) []byte {
	h.t.Helper()
	status, out, _ := request(method, dbURL(path), "owner", nil, body)
	if status != 200 {
		h.t.Fatalf("admin %s %s: %d %s", method, path, status, out)
	}
	return out
}

func (h *harness) room(code string) game.Room {
	h.t.Helper()
	var r game.Room
	if err := json.Unmarshal(h.admin("GET", "rooms/"+code, nil), &r); err != nil {
		h.t.Fatal(err)
	}
	return r
}

// endTimer moves the current deadline into the past instead of waiting for it.
func (h *harness) endTimer(code string) {
	h.t.Helper()
	h.admin("PUT", "rooms/"+code+"/public/deadline", time.Now().UnixMilli()-2000)
}

// newRoom seats n phones in a room. The first is the host.
func (h *harness) newRoom(n int) (string, []*phone) {
	h.t.Helper()
	phones := make([]*phone, n)
	for i := range phones {
		phones[i] = h.phone()
	}
	var created struct{ Code string }
	json.Unmarshal([]byte(phones[0].want(201, "POST", "/rooms", m{"name": "P0"})), &created)
	var wg sync.WaitGroup
	for i, p := range phones[1:] {
		wg.Go(func() {
			if status, out := p.send("POST", "/rooms/"+created.Code+"/join", m{"name": fmt.Sprint("P", i+1)}); status != 204 {
				h.t.Errorf("join: %d %s", status, out)
			}
		})
	}
	wg.Wait()
	return created.Code, phones
}

func TestFullGame(t *testing.T) {
	h := setup(t)
	code, phones := h.newRoom(3)
	path := "/rooms/" + code
	host := phones[0]
	byUID := map[string]*phone{}
	for _, p := range phones {
		byUID[p.uid] = p
	}

	host.want(204, "PATCH", path+"/settings", m{"phaseId": 1, "writeSeconds": 60, "guessSeconds": 20})
	phones[1].want(403, "POST", path+"/start", m{"phaseId": 1})
	host.want(204, "POST", path+"/start", m{"phaseId": 1})

	// Every phone sees the public room and its own card, and nothing else.
	for _, p := range phones {
		for _, q := range phones {
			want := 401
			if p == q {
				want = 200
			}
			if got, out := p.phoneDB("GET", "rooms/"+code+"/cards/"+q.uid, nil); got != want {
				t.Fatalf("reading a card: got %d %s, want %d", got, out, want)
			}
		}
		if got, _ := p.phoneDB("GET", "rooms/"+code+"/secret", nil); got != 401 {
			t.Fatalf("reading secrets: got %d", got)
		}
		got, public := p.phoneDB("GET", "rooms/"+code+"/public", nil)
		if got != 200 || bytes.Contains(public, []byte("target")) {
			t.Fatalf("public room: %d %s", got, public)
		}
	}

	before := h.room(code).Cards[host.uid]
	host.want(204, "POST", path+"/refresh", m{"phaseId": 2})
	if after := h.room(code).Cards[host.uid]; after.Low == before.Low || after.Target != before.Target {
		t.Fatalf("refresh turned %+v into %+v", before, after)
	}
	host.want(400, "PUT", path+"/answer", m{"phaseId": 2, "answer": "number 9"})

	// Everyone sends at the same moment, and the last one starts the guessing.
	var wg sync.WaitGroup
	for _, p := range phones {
		wg.Go(func() {
			if status, out := p.send("PUT", path+"/answer", m{"phaseId": 2, "answer": "Zebra crossing"}); status != 204 {
				t.Errorf("answer: %d %s", status, out)
			}
		})
	}
	wg.Wait()

	total := 0
	for turn := range 3 {
		r := h.room(code)
		if r.Public.Phase != game.Guessing || r.Public.Turn.Index != turn {
			t.Fatalf("turn %d: %+v", turn, r.Public)
		}
		id := r.Public.PhaseID
		author := byUID[r.Public.Turn.AuthorUID]
		var guessers []*phone
		for _, p := range phones {
			if p != author {
				guessers = append(guessers, p)
			}
		}
		if got := author.move(code, id, 60, 1); got != 401 {
			t.Fatalf("author moved the marker: %d", got)
		}
		if got := guessers[0].move(code, id, 60, 1); got != 200 {
			t.Fatalf("guesser could not move the marker: %d", got)
		}

		if turn == 0 {
			// Moving voids a lock. Locking again and waiting ends the turn.
			author.want(403, "POST", path+"/lock", m{"phaseId": id})
			guessers[0].want(204, "POST", path+"/lock", m{"phaseId": id})
			guessers[1].move(code, id, 40, 2)
			time.Sleep(3100 * time.Millisecond)
			host.want(409, "POST", path+"/advance", m{"phaseId": id})
			host.want(409, "POST", path+"/advance", m{"phaseId": id, "early": true})
			guessers[1].want(204, "POST", path+"/lock", m{"phaseId": id})
			time.Sleep(3100 * time.Millisecond)
		} else {
			guessers[1].move(code, id, 40, 2)
			h.endTimer(code)
		}

		// Every phone calls advance at once, twice. The turn is scored once.
		for _, p := range append(phones, phones...) {
			wg.Go(func() {
				if status, out := p.send("POST", path+"/advance", m{"phaseId": id}); status != 204 {
					t.Errorf("advance: %d %s", status, out)
				}
			})
		}
		wg.Wait()
		r = h.room(code)
		target := r.Secret.Cards[author.uid].Target
		total += game.Score(40, target)
		want := game.Result{Target: target, Guess: 40, Points: game.Score(40, target)}
		if turn < 2 {
			want.NextAuthorUID = r.Secret.TurnOrder[turn+1]
		}
		if r.Public.PhaseID != id+1 || *r.Public.Result != want || r.Public.GroupScore != total {
			t.Fatalf("turn %d: %+v, result %+v, want %+v and a total of %d", turn, r.Public, *r.Public.Result, want, total)
		}
		if got := guessers[0].move(code, id, 90, 3); got != 401 {
			t.Fatalf("marker moved after the reveal: %d", got)
		}
		host.want(204, "POST", path+"/advance", m{"phaseId": id + 1, "early": true})
	}

	r := h.room(code)
	if r.Public.Phase != game.Finished || r.Public.ScoredTurns != 3 {
		t.Fatalf("game did not finish: %+v", r.Public)
	}
	host.want(204, "POST", path+"/again", m{"phaseId": r.Public.PhaseID})
	if r = h.room(code); r.Public.Phase != game.Lobby || len(r.Public.Players) != 3 || r.Cards != nil {
		t.Fatalf("room was not reset: %+v", r)
	}
}

func TestTwelveJoinAtOnce(t *testing.T) {
	h := setup(t)
	code, _ := h.newRoom(12)
	r := h.room(code)
	colors := map[int]bool{}
	for _, p := range r.Public.Players {
		colors[p.Color] = true
	}
	if len(r.Members) != 12 || len(colors) != 12 {
		t.Fatalf("%d members with %d colours", len(r.Members), len(colors))
	}
	h.phone().want(409, "POST", "/rooms/"+code+"/join", m{"name": "Late"})
}

func TestLeavingAndHandover(t *testing.T) {
	h := setup(t)
	code, phones := h.newRoom(3)
	path := "/rooms/" + code

	// An offline host loses hosting when another phone rejoins its own seat.
	h.admin("PUT", "presence/"+code+"/"+phones[0].uid, time.Now().UnixMilli()-31_000)
	phones[1].want(204, "POST", path+"/join", m{"name": "P1"})
	r := h.room(code)
	if r.Public.HostUID == phones[0].uid || len(r.Members) != 3 {
		t.Fatalf("hosting did not move: %+v", r.Public)
	}

	phones[0].want(204, "POST", path+"/leave", nil)
	if got, _ := phones[0].phoneDB("GET", "rooms/"+code+"/public", nil); got != 401 {
		t.Fatalf("someone who left can still read the room: %d", got)
	}
	phones[0].want(403, "POST", path+"/leave", nil)
	phones[1].want(204, "POST", path+"/leave", nil)
	phones[2].want(204, "POST", path+"/leave", nil)
	if out := h.admin("GET", "rooms/"+code, nil); strings.TrimSpace(string(out)) != "null" {
		t.Fatalf("the empty room was kept: %s", out)
	}
	phones[2].want(404, "POST", path+"/join", m{"name": "P2"})
}

func TestRefusals(t *testing.T) {
	h := setup(t)
	p := h.phone()
	for _, token := range []string{"", "made-up"} {
		if got, _, _ := request("POST", h.url+"/rooms", token, nil, m{"name": "X"}); got != 401 {
			t.Errorf("token %q: got %d", token, got)
		}
	}
	p.want(400, "POST", "/rooms", "{not json")
	p.want(400, "POST", "/rooms", m{"name": ""})
	p.want(413, "POST", "/rooms", m{"name": strings.Repeat("x", 101<<10)})
	for _, code := range []string{"ACEG", "aceg", "OOOO", "ACEGH", "..", "A%2FB"} {
		if status, _ := p.send("POST", "/rooms/"+code+"/leave", nil); status != 404 && status != 405 {
			t.Errorf("code %q: got %d", code, status)
		}
	}

	for origin, want := range map[string]string{"http://localhost:5173": "http://localhost:5173", "https://evil.example": ""} {
		status, _, header := request("OPTIONS", h.url+"/rooms", "", http.Header{"Origin": {origin}}, "")
		if got := header.Get("Access-Control-Allow-Origin"); status != 204 || got != want {
			t.Errorf("origin %s: got %d and %q", origin, status, got)
		}
	}
}

func TestJoinLimit(t *testing.T) {
	h := setup(t)
	p := h.phone()
	if left := 60 - time.Now().Second(); left < 15 {
		time.Sleep(time.Duration(left) * time.Second) // the count restarts each minute
	}
	for range 20 {
		p.want(404, "POST", "/rooms/ACEG/join", m{"name": "X"})
	}
	p.want(429, "POST", "/rooms/ACEG/join", m{"name": "X"})
}
