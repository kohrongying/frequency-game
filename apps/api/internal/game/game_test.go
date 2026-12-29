package game

import (
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"reflect"
	"slices"
	"strings"
	"testing"
)

const t0 = int64(1_800_000_000_000)

// Arrows and answers that cannot be mistaken for any other value in the room.
var (
	uids    = []string{"jo", "mei", "arjun", "theo"}
	targets = map[string]int{"jo": 78, "mei": 64, "arjun": 91, "theo": 13}
	answers = map[string]string{
		"jo": "Beach towel at sunset", "mei": "Crisps in a quiet cinema",
		"arjun": "Grandma's purse", "theo": "Lift music",
	}
)

func must(t *testing.T) func(Room, error) Room {
	return func(r Room, err error) Room {
		t.Helper()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		return r
	}
}

func wantErr(t *testing.T, want error) func(Room, error) {
	return func(_ Room, err error) {
		t.Helper()
		if !errors.Is(err, want) {
			t.Fatalf("got error %v, want %v", err, want)
		}
	}
}

func wantPhase(t *testing.T, r Room, phase Phase) {
	t.Helper()
	if r.Public.Phase != phase {
		t.Fatalf("phase is %s, want %s", r.Public.Phase, phase)
	}
}

func lobby(t *testing.T) Room {
	ok := must(t)
	r := ok(New("jo", "Jo", t0))
	for i, uid := range uids[1:] {
		r = ok(r.Join(uid, strings.ToUpper(uid), t0+int64(i)+1))
	}
	return r
}

// writing returns a started room with the known arrows above.
func writing(t *testing.T) Room {
	deck, err := LoadDeck()
	if err != nil {
		t.Fatal(err)
	}
	r := lobby(t)
	r = must(t)(r.Start("jo", r.Public.PhaseID, deck, rand.New(rand.NewPCG(1, 2)), t0))
	for uid, target := range targets {
		card := r.Secret.Cards[uid]
		card.Target = target
		r.setCard(uid, card)
	}
	return r
}

func answer(t *testing.T, r Room, who ...string) Room {
	for _, uid := range who {
		r = must(t)(r.Answer(uid, r.Public.PhaseID, answers[uid], t0+1000))
	}
	return r
}

func guessing(t *testing.T) Room {
	r := answer(t, writing(t), uids...)
	wantPhase(t, r, Guessing)
	return r
}

func needleAt(r Room, value int) Needle {
	return Needle{Value: value, By: "mei", Grab: 1, PhaseID: r.Public.PhaseID}
}

// timeout advances a room at the last moment every phase would allow.
func timeout(t *testing.T, r Room, n Needle) Room {
	t.Helper()
	return must(t)(r.Advance("jo", r.Public.PhaseID, false, n, r.Public.Deadline+2000))
}

func TestScore(t *testing.T) {
	for gap, want := range map[int]int{0: 10, 2: 10, 3: 9, 6: 8, 15: 5, 27: 1, 29: 1, 30: 0, 100: 0} {
		if got := Score(gap, 0); got != want {
			t.Errorf("gap %d above: got %d, want %d", gap, got, want)
		}
		if got := Score(0, gap); got != want {
			t.Errorf("gap %d below: got %d, want %d", gap, got, want)
		}
	}
}

func TestDeck(t *testing.T) {
	deck, err := LoadDeck()
	if err != nil {
		t.Fatal(err)
	}
	if len(deck) < maxPlayers {
		t.Fatalf("%d categories cannot cover %d players", len(deck), maxPlayers)
	}
	seen := map[string]bool{}
	for _, c := range deck {
		for _, end := range []string{c.Low, c.High} {
			if strings.TrimSpace(spacedWords(end)) == "" || seen[end] {
				t.Errorf("end word %q is empty or repeated", end)
			}
			seen[end] = true
		}
		if len(c.Low+c.High) > 21 {
			t.Errorf("%s / %s is too long for one line under the scale", c.Low, c.High)
		}
	}
}

func TestStartDealsDifferentCategoriesAndArrowsInRange(t *testing.T) {
	deck, _ := LoadDeck()
	ok := must(t)
	r := ok(New("p0", "P", t0))
	for i := 1; i < maxPlayers; i++ {
		r = ok(r.Join(fmt.Sprint("p", i), "P", t0+int64(i)))
	}
	rng := rand.New(rand.NewPCG(3, 4))
	lowest, highest := 100, 0
	for range 500 {
		started := ok(r.Start("p0", r.Public.PhaseID, deck, rng, t0))
		seen := map[string]bool{}
		for _, card := range started.Secret.Cards {
			seen[card.Low] = true
			lowest, highest = min(lowest, card.Target), max(highest, card.Target)
		}
		if len(seen) != maxPlayers {
			t.Fatalf("dealt %d different categories to %d players", len(seen), maxPlayers)
		}
		if !reflect.DeepEqual(started.Cards, started.Secret.Cards) {
			t.Fatal("players' cards differ from the secret ones")
		}
	}
	if lowest != 0 || highest != 100 {
		t.Fatalf("arrows ranged from %d to %d, want 0 to 100", lowest, highest)
	}
}

func TestLobbyRules(t *testing.T) {
	ok := must(t)
	deck, _ := LoadDeck()
	r := ok(New("jo", " Jo ", t0))
	if r.Public.Players["jo"].Name != "Jo" || r.Public.HostUID != "jo" {
		t.Fatalf("unexpected host: %+v", r.Public)
	}
	r = ok(r.Join("mei", "Mei", t0+1))
	wantPhase(t, ok(r.Start("jo", 1, deck, rand.New(rand.NewPCG(1, 2)), t0)), Writing) // two are enough
	wantErr(t, ErrBadName)(r.Join("x", "  ", t0))
	wantErr(t, ErrBadName)(r.Join("x", strings.Repeat("é", 21), t0))
	wantErr(t, ErrNotHost)(r.SetSettings("mei", 1, Settings{60, 20}))
	wantErr(t, ErrBadSettings)(r.SetSettings("jo", 1, Settings{60, 25}))
	if r = ok(r.SetSettings("jo", 1, Settings{120, 45})); r.Public.Settings != (Settings{120, 45}) {
		t.Fatalf("settings not saved: %+v", r.Public.Settings)
	}

	// Rejoining keeps the same seat, even in a full room.
	for i := 2; i < maxPlayers; i++ {
		r = ok(r.Join(fmt.Sprint("p", i), "P", t0+int64(i)))
	}
	wantErr(t, ErrRoomFull)(r.Join("late", "Late", t0))
	if again := ok(r.Join("mei", "Other", t0+99)); !reflect.DeepEqual(again, r) {
		t.Fatal("rejoining changed the room")
	}
	colors := map[int]bool{}
	for _, p := range r.Public.Players {
		colors[p.Color] = true
	}
	if len(colors) != maxPlayers {
		t.Fatalf("%d colours for %d players", len(colors), maxPlayers)
	}
}

func TestCheckAnswer(t *testing.T) {
	for _, tc := range []struct {
		answer string
		want   error
	}{
		{"Beach towel at sunset", nil},
		{"Laundry day", nil}, // contains "dry" but not as a word
		{"砂漠の朝", nil},
		{strings.Repeat("long ", 5000), nil},
		{"", ErrAnswerEmpty},
		{"About 78", ErrAnswerNumber},
		{"٧٨", ErrAnswerNumber},
		{"A dry martini", ErrAnswerEndWord},
		{"Not WET!", ErrAnswerEndWord},
	} {
		if got := checkAnswer(tc.answer, "Dry", "Wet"); got != tc.want {
			t.Errorf("%.30q: got %v, want %v", tc.answer, got, tc.want)
		}
	}
	if got := checkAnswer("It is rock-solid", "Wobbly", "Rock solid"); got != ErrAnswerEndWord {
		t.Errorf("two-word end: got %v", got)
	}
}

func TestAnswerTiming(t *testing.T) {
	r := writing(t)
	id, deadline := r.Public.PhaseID, r.Public.Deadline
	if deadline != t0+90_000 {
		t.Fatalf("deadline is %d", deadline)
	}
	must(t)(r.Answer("jo", id, "Towel", deadline+1500))
	wantErr(t, ErrTooLate)(r.Answer("jo", id, "Towel", deadline+1501))
	wantErr(t, ErrAnswerEmpty)(r.Answer("jo", id, "  \n", t0))
	wantErr(t, ErrStalePhase)(r.Answer("jo", id-1, "Towel", t0))
	wantErr(t, ErrNotPlayer)(r.Answer("stranger", id, "Towel", t0))
	wantErr(t, ErrTooEarly)(r.Advance("mei", id, false, Needle{}, deadline+1500))

	r = answer(t, r, "jo")
	r = must(t)(r.Answer("jo", id, "Changed my mind", t0+2000))
	if r.Cards["jo"].Answer != "Changed my mind" || r.Secret.Cards["jo"].Answer != "Changed my mind" {
		t.Fatal("answer was not replaced in both places")
	}
	wantPhase(t, r, Writing)
}

func TestPlayersWithoutAnAnswerAreSkipped(t *testing.T) {
	r := timeout(t, answer(t, writing(t), "theo", "mei"), Needle{})
	wantPhase(t, r, Guessing)
	if !slices.Equal(r.Secret.TurnOrder, []string{"mei", "theo"}) || r.Public.Turn.Total != 2 {
		t.Fatalf("turn order %v, total %d", r.Secret.TurnOrder, r.Public.Turn.Total)
	}
}

func TestNoAnswersReturnsToLobby(t *testing.T) {
	r := timeout(t, writing(t), Needle{})
	wantPhase(t, r, Lobby)
	if len(r.Cards) != 0 || len(r.Secret.Cards) != 0 {
		t.Fatal("cards were kept")
	}
}

func TestHostCanStartGuessingEarly(t *testing.T) {
	r := answer(t, writing(t), "mei")
	wantErr(t, ErrNotHost)(r.Advance("mei", r.Public.PhaseID, true, Needle{}, t0+2000))
	r = must(t)(r.Advance("jo", r.Public.PhaseID, true, Needle{}, t0+2000))
	wantPhase(t, r, Guessing)
}

func TestFullGame(t *testing.T) {
	r := guessing(t)
	gaps := []int{0, 6, 15, 30}
	totals := []int{10, 18, 23, 23}
	for i, uid := range uids {
		wantPhase(t, r, Guessing)
		if turn := r.Public.Turn; turn.AuthorUID != uid || turn.Index != i || turn.Total != 4 {
			t.Fatalf("turn %d: %+v", i, turn)
		}
		guess := targets[uid] - gaps[i]
		if guess < 0 {
			guess = targets[uid] + gaps[i]
		}
		r = timeout(t, r, needleAt(r, guess))
		wantPhase(t, r, Reveal)
		next := ""
		if i < 3 {
			next = uids[i+1]
		}
		want := Result{Target: targets[uid], Guess: guess, Points: Score(gaps[i], 0), NextAuthorUID: next}
		if *r.Public.Result != want || r.Public.GroupScore != totals[i] || r.Public.ScoredTurns != i+1 {
			t.Fatalf("turn %d: result %+v, total %d", i, *r.Public.Result, r.Public.GroupScore)
		}
		r = timeout(t, r, Needle{})
	}
	wantPhase(t, r, Finished)

	wantErr(t, ErrNotHost)(r.Again("mei", r.Public.PhaseID))
	r = must(t)(r.Again("jo", r.Public.PhaseID))
	wantPhase(t, r, Lobby)
	if r.Public.GroupScore != 0 || r.Public.ScoredTurns != 0 || r.Public.Players["mei"].Sent || r.Cards != nil {
		t.Fatalf("last game was not cleared: %+v", r)
	}
}

func TestUnmovedNeedleCountsAtFifty(t *testing.T) {
	r := guessing(t)
	stale := needleAt(r, 78)
	stale.PhaseID--
	r = timeout(t, r, stale)
	if r.Public.Result.Guess != 50 {
		t.Fatalf("guess is %d, want 50", r.Public.Result.Guess)
	}
}

func TestLateAndRepeatedAdvance(t *testing.T) {
	r := guessing(t)
	id := r.Public.PhaseID
	wantErr(t, ErrTooEarly)(r.Advance("mei", id, false, needleAt(r, 70), r.Public.Deadline-1))
	revealed := timeout(t, r, needleAt(r, 70))
	wantErr(t, ErrStalePhase)(revealed.Advance("mei", id, false, needleAt(r, 70), t0+1_000_000))
	wantErr(t, ErrTooEarly)(revealed.Advance("mei", id+1, false, Needle{}, revealed.Public.Deadline-1))
	must(t)(revealed.Advance("jo", id+1, true, Needle{}, t0+2000))
}

func TestLock(t *testing.T) {
	r := guessing(t)
	id, now := r.Public.PhaseID, t0+5000
	n := needleAt(r, 70)
	wantErr(t, ErrIsAuthor)(r.LockIn("jo", id, n, now))
	wantErr(t, ErrTooLate)(r.LockIn("mei", id, n, r.Public.Deadline))
	r = must(t)(r.LockIn("mei", id, n, now))
	if again := must(t)(r.LockIn("theo", id, n, now+1000)); again.Public.Lock.EndsAt != now+3000 {
		t.Fatal("a second tap restarted the countdown")
	}
	wantErr(t, ErrTooEarly)(r.Advance("mei", id, false, n, now+2999))

	// Moving voids the lock, and so does touching without moving.
	moved, touched := n, n
	moved.Value++
	touched.Grab++
	wantErr(t, ErrTooEarly)(r.Advance("mei", id, false, moved, now+3000))
	wantErr(t, ErrTooEarly)(r.Advance("mei", id, false, touched, now+3000))
	if relocked := must(t)(r.LockIn("theo", id, moved, now+3000)); relocked.Public.Lock.EndsAt != now+6000 {
		t.Fatal("could not lock again after a move")
	}

	r = must(t)(r.Advance("mei", id, false, n, now+3000))
	wantPhase(t, r, Reveal)
	if r.Public.Lock != nil || r.Public.Result.Guess != 70 {
		t.Fatalf("unexpected reveal: %+v", r.Public)
	}
}

func TestNobodyCanSkipATurn(t *testing.T) {
	r := guessing(t)
	for uid, want := range map[string]error{"jo": ErrTooEarly, "mei": ErrNotHost} {
		wantErr(t, want)(r.Advance(uid, r.Public.PhaseID, true, needleAt(r, 78), t0+2000))
	}
}

func TestRefreshCategory(t *testing.T) {
	deck, _ := LoadDeck()
	rng := rand.New(rand.NewPCG(5, 6))
	r := writing(t)
	id := r.Public.PhaseID
	for range 200 {
		before := r.Cards["mei"]
		r = must(t)(r.Refresh("mei", id, deck, rng, t0+1000))
		after := r.Cards["mei"]
		if after.Low == before.Low || after.Target != before.Target || r.Secret.Cards["mei"] != after {
			t.Fatalf("refreshed %+v to %+v", before, after)
		}
		held := map[string]bool{}
		for _, card := range r.Cards {
			held[card.Low] = true
		}
		if len(held) != len(uids) {
			t.Fatal("two players hold the same category")
		}
	}
	wantErr(t, ErrTooLate)(r.Refresh("mei", id, deck, rng, r.Public.Deadline))
	wantErr(t, ErrNotPlayer)(r.Refresh("stranger", id, deck, rng, t0+1000))
	wantErr(t, ErrAlreadySent)(answer(t, r, "mei").Refresh("mei", id, deck, rng, t0+1000))
	r = guessing(t)
	wantErr(t, ErrWrongPhase)(r.Refresh("mei", r.Public.PhaseID, deck, rng, t0+1000))
}

func TestJoinMidGameWaitsForLobby(t *testing.T) {
	r := must(t)(guessing(t).Join("lina", "Lina", t0+9000))
	id := r.Public.PhaseID
	if _, seated := r.Public.Players["lina"]; seated || r.Public.Waiting["lina"].Color != 4 {
		t.Fatalf("unexpected seat: %+v", r.Public)
	}
	wantErr(t, ErrNotPlayer)(r.LockIn("lina", id, needleAt(r, 70), t0+9000))
	wantErr(t, ErrNotPlayer)(r.Advance("lina", id, false, Needle{}, t0+999_999))
	for r.Public.Phase != Finished {
		r = timeout(t, r, Needle{})
	}
	r = must(t)(r.Again("jo", r.Public.PhaseID))
	if len(r.Public.Players) != 5 || r.Public.Waiting != nil {
		t.Fatalf("waiting player was not seated: %+v", r.Public)
	}
}

func TestLeave(t *testing.T) {
	now := t0 + 2000
	leave := func(r Room, who ...string) Room {
		t.Helper()
		for _, uid := range who {
			r = must(t)(r.Leave(uid, now))
			if r.Members[uid] {
				t.Fatalf("%s is still a member", uid)
			}
		}
		return r
	}
	wantErr(t, ErrNotPlayer)(lobby(t).Leave("stranger", now))

	// The lobby frees the seat, and a leaving host hands over to the next to join.
	r := leave(lobby(t), "jo")
	if _, seated := r.Public.Players["jo"]; seated || r.Public.HostUID != "mei" {
		t.Fatalf("unexpected lobby: %+v", r.Public)
	}

	// Writing stops waiting for someone who left, and plays an answer they sent.
	r = leave(answer(t, writing(t), "jo", "mei"), "mei", "theo")
	wantPhase(t, r, Writing)
	r = answer(t, r, "arjun")
	wantPhase(t, r, Guessing)
	if !slices.Equal(r.Secret.TurnOrder, []string{"jo", "mei", "arjun"}) {
		t.Fatalf("turn order %v", r.Secret.TurnOrder)
	}
	wantPhase(t, leave(answer(t, writing(t), "jo", "mei", "arjun"), "theo"), Guessing)

	// They can do nothing more, their clue still scores, and the next game is without them.
	wantErr(t, ErrNotPlayer)(r.LockIn("mei", r.Public.PhaseID, needleAt(r, 70), now))
	played := map[string]bool{}
	for r.Public.Phase != Finished {
		if r.Public.Phase == Reveal {
			played[r.Public.Turn.AuthorUID] = true
		}
		r = timeout(t, r, Needle{})
	}
	if !played["mei"] || len(played) != 3 || r.Public.ScoredTurns != 3 {
		t.Fatalf("played %v", played)
	}
	r = must(t)(r.Again("jo", r.Public.PhaseID))
	if len(r.Public.Players) != 2 {
		t.Fatalf("next game has %v", r.Public.Players)
	}

	// Coming back during the same game restores the seat.
	r = leave(answer(t, writing(t), "mei"), "mei")
	r = must(t)(r.Join("mei", "Other", now))
	if p := r.Public.Players["mei"]; p.Left || p.Name != "MEI" || !p.Sent || !r.Members["mei"] {
		t.Fatalf("seat not restored: %+v", p)
	}

	// If every player leaves, someone waiting takes over a fresh lobby.
	for _, start := range []Room{writing(t), guessing(t)} {
		r = leave(must(t)(start.Join("lina", "Lina", now)), uids...)
		wantPhase(t, r, Lobby)
		if len(r.Public.Players) != 1 || r.Public.HostUID != "lina" {
			t.Fatalf("unexpected lobby: %+v", r.Public)
		}
	}
	r = must(t)(guessing(t).Join("lina", "Lina", now))
	for r.Public.Phase != Finished {
		r = timeout(t, r, Needle{})
	}
	r = leave(r, uids...)
	wantPhase(t, r, Lobby)
	if r.Public.HostUID != "lina" {
		t.Fatalf("host is %s", r.Public.HostUID)
	}
	if r = leave(r, "lina"); len(r.Members) != 0 {
		t.Fatal("the room is not empty")
	}
}

func TestHandOver(t *testing.T) {
	r, now := lobby(t), t0+100_000
	for _, tc := range []struct {
		caller  string
		offline map[string]int64
		want    string
	}{
		{"theo", nil, "jo"},
		{"theo", map[string]int64{"jo": now - 29_999}, "jo"},
		{"theo", map[string]int64{"jo": now - 30_000}, "mei"},
		{"theo", map[string]int64{"jo": t0, "mei": now - 1}, "arjun"},
		{"mei", map[string]int64{"jo": t0, "mei": now - 1}, "mei"},
		{"jo", map[string]int64{"jo": t0}, "jo"},
	} {
		if got := r.HandOver(tc.caller, tc.offline, now).Public.HostUID; got != tc.want {
			t.Errorf("%s calls with %v offline: host is %s, want %s", tc.caller, tc.offline, got, tc.want)
		}
	}
}

func TestCommandsLeaveTheOriginalUntouched(t *testing.T) {
	snapshot := func(r Room) string { b, _ := json.Marshal(r); return string(b) }
	r := answer(t, writing(t), "jo", "mei", "arjun")
	before := snapshot(r)
	answer(t, r, "theo")
	must(t)(r.Join("lina", "Lina", t0))
	must(t)(r.Leave("theo", t0))
	deck, _ := LoadDeck()
	must(t)(r.Refresh("theo", r.Public.PhaseID, deck, rand.New(rand.NewPCG(1, 1)), t0))
	timeout(t, r, Needle{})
	if snapshot(r) != before {
		t.Fatal("a command changed the room in the writing phase")
	}
	r = timeout(t, guessing(t), Needle{})
	before = snapshot(r)
	timeout(t, r, Needle{})
	if snapshot(r) != before {
		t.Fatal("a command changed the room during a reveal")
	}
}

// leaves lists every value in a decoded JSON tree by its path.
func leaves(path string, v any, out map[string]any) {
	if m, ok := v.(map[string]any); ok {
		for k, child := range m {
			leaves(path+"/"+k, child, out)
		}
		return
	}
	out[path] = v
}

// TestPhoneVisibleData checks every value each phone can read before a reveal.
// Any new public field fails it until someone adds it to the list on purpose.
func TestPhoneVisibleData(t *testing.T) {
	check := func(r Room, turnAuthor string, sent ...string) {
		t.Helper()
		for _, viewer := range uids {
			// The same split as the database rules: public, and your own card.
			raw, err := json.Marshal(map[string]any{"public": r.Public, "card": r.Cards[viewer]})
			if err != nil {
				t.Fatal(err)
			}
			var decoded any
			if err := json.Unmarshal(raw, &decoded); err != nil {
				t.Fatal(err)
			}
			got := map[string]any{}
			leaves("", decoded, got)

			card := r.Secret.Cards[viewer]
			want := map[string]any{
				"/card/low": card.Low, "/card/high": card.High, "/card/target": float64(targets[viewer]),
				"/public/phase":                 string(r.Public.Phase),
				"/public/phaseId":               float64(r.Public.PhaseID),
				"/public/deadline":              float64(r.Public.Deadline),
				"/public/hostUid":               "jo",
				"/public/groupScore":            float64(r.Public.GroupScore),
				"/public/scoredTurns":           float64(r.Public.ScoredTurns),
				"/public/settings/writeSeconds": float64(90),
				"/public/settings/guessSeconds": float64(30),
			}
			if slices.Contains(sent, viewer) {
				want["/card/answer"] = answers[viewer]
			}
			for i, uid := range uids {
				p := "/public/players/" + uid
				want[p+"/name"] = r.Public.Players[uid].Name
				want[p+"/color"] = float64(i)
				want[p+"/sent"] = slices.Contains(sent, uid)
				want[p+"/joinedAt"] = float64(t0 + int64(i))
			}
			if turnAuthor != "" {
				shown := r.Secret.Cards[turnAuthor]
				want["/public/turn/index"] = float64(slices.Index(uids, turnAuthor))
				want["/public/turn/total"] = float64(4)
				want["/public/turn/authorUid"] = turnAuthor
				want["/public/turn/low"] = shown.Low
				want["/public/turn/high"] = shown.High
				want["/public/turn/answer"] = answers[turnAuthor]
			}
			if lock := r.Public.Lock; lock != nil {
				want["/public/lock/endsAt"] = float64(lock.EndsAt)
				want["/public/lock/grab"] = float64(lock.Grab)
				want["/public/lock/value"] = float64(lock.Value)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("%s, seen by %s:\n got %v\nwant %v", r.Public.Phase, viewer, got, want)
			}
		}
	}

	r := writing(t)
	check(r, "")
	r = answer(t, r, "jo", "mei")
	check(r, "", "jo", "mei")
	r = answer(t, r, "arjun", "theo")
	for _, author := range uids {
		check(r, author, uids...)
		guesser := uids[(slices.Index(uids, author)+1)%len(uids)]
		check(must(t)(r.LockIn(guesser, r.Public.PhaseID, needleAt(r, 40), t0+2000)), author, uids...)
		r = timeout(t, r, needleAt(r, 40))
		wantPhase(t, r, Reveal)
		if r.Public.Result.Target != targets[author] {
			t.Fatalf("reveal shows %d, want %s's arrow", r.Public.Result.Target, author)
		}
		r = timeout(t, r, Needle{})
	}
	wantPhase(t, r, Finished)
}
