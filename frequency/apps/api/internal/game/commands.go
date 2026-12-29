package game

import (
	"math/rand/v2"
	"slices"
	"strings"
	"unicode/utf8"
)

const (
	maxPlayers    = 12
	maxNameLength = 20
	needleStart   = 50

	revealMillis      = 15_000
	lockMillis        = 3_000
	answerGraceMillis = 1_500
	hostGraceMillis   = 30_000
)

var (
	writeOptions = []int{60, 90, 120}
	guessOptions = []int{20, 30, 45}
)

// New creates a room in the lobby with its host as the first player.
func New(uid, name string, now int64) (Room, error) {
	r := Room{Public: Public{
		Phase:    Lobby,
		PhaseID:  1,
		HostUID:  uid,
		Settings: Settings{WriteSeconds: 90, GuessSeconds: 30},
	}}
	return r.Join(uid, name, now)
}

// Join adds a player, or changes nothing if they already have a seat. Someone
// who left during this game gets their seat back. Anyone else who joins mid-game
// waits until the room is back in the lobby.
func (r Room) Join(uid, name string, now int64) (Room, error) {
	if r.Members[uid] {
		return r, nil
	}
	if player, ok := r.Public.Players[uid]; ok {
		r = r.clone()
		player.Left = false
		r.Public.Players[uid] = player
		r.Members[uid] = true
		return r, nil
	}
	name = strings.TrimSpace(name)
	if name == "" || utf8.RuneCountInString(name) > maxNameLength {
		return Room{}, ErrBadName
	}
	if len(r.Public.Players)+len(r.Public.Waiting) >= maxPlayers {
		return Room{}, ErrRoomFull
	}

	r = r.clone()
	if r.Members == nil {
		r.Members = map[string]bool{}
	}
	r.Members[uid] = true
	player := Player{Name: name, Color: r.freeColor(), JoinedAt: now}
	seats := &r.Public.Players
	if r.Public.Phase != Lobby {
		seats = &r.Public.Waiting
	}
	if *seats == nil {
		*seats = map[string]Player{}
	}
	(*seats)[uid] = player
	return r, nil
}

func (r Room) freeColor() int {
	used := map[int]bool{}
	for _, p := range r.Public.Players {
		used[p.Color] = true
	}
	for _, p := range r.Public.Waiting {
		used[p.Color] = true
	}
	color := 0
	for used[color] {
		color++
	}
	return color
}

func (r Room) SetSettings(uid string, phaseID int, s Settings) (Room, error) {
	if err := r.checkHost(uid, phaseID, Lobby); err != nil {
		return Room{}, err
	}
	if !slices.Contains(writeOptions, s.WriteSeconds) || !slices.Contains(guessOptions, s.GuessSeconds) {
		return Room{}, ErrBadSettings
	}
	r.Public.Settings = s
	return r, nil
}

// Start deals each player a different category and a random arrow.
func (r Room) Start(uid string, phaseID int, deck []Category, rng *rand.Rand, now int64) (Room, error) {
	if err := r.checkHost(uid, phaseID, Lobby); err != nil {
		return Room{}, err
	}

	r = r.clone()
	r.Cards = map[string]Card{}
	r.Secret = Secret{Cards: map[string]Card{}}
	picks := rng.Perm(len(deck))
	for i, id := range r.playersInOrder() {
		category := deck[picks[i]]
		r.setCard(id, Card{Low: category.Low, High: category.High, Target: rng.IntN(101)})
	}
	r.enter(Writing, now+int64(r.Public.Settings.WriteSeconds)*1000)
	return r, nil
}

// Refresh swaps a player's category for one nobody in the room holds. The arrow
// stays put, so refreshing cannot be used to fish for an easier spot.
func (r Room) Refresh(uid string, phaseID int, deck []Category, rng *rand.Rand, now int64) (Room, error) {
	if err := r.check(uid, phaseID, Writing); err != nil {
		return Room{}, err
	}
	if now >= r.Public.Deadline {
		return Room{}, ErrTooLate
	}
	if r.Public.Players[uid].Sent {
		return Room{}, ErrAlreadySent
	}

	held := map[string]bool{}
	for _, card := range r.Secret.Cards {
		held[card.Low] = true
	}
	free := slices.DeleteFunc(slices.Clone(deck), func(c Category) bool { return held[c.Low] })
	category := free[rng.IntN(len(free))]

	r = r.clone()
	card := r.Secret.Cards[uid]
	card.Low, card.High = category.Low, category.High
	r.setCard(uid, card)
	return r, nil
}

// Answer saves or replaces a player's answer. The last one ends the writing phase.
func (r Room) Answer(uid string, phaseID int, answer string, now int64) (Room, error) {
	if err := r.check(uid, phaseID, Writing); err != nil {
		return Room{}, err
	}
	if now > r.Public.Deadline+answerGraceMillis {
		return Room{}, ErrTooLate
	}
	card := r.Secret.Cards[uid]
	answer = strings.TrimSpace(answer)
	if err := checkAnswer(answer, card.Low, card.High); err != nil {
		return Room{}, err
	}

	r = r.clone()
	card.Answer = answer
	r.setCard(uid, card)
	player := r.Public.Players[uid]
	player.Sent = true
	r.Public.Players[uid] = player
	if r.allSent() {
		r.finishWriting(now)
	}
	return r, nil
}

// LockIn starts the group's countdown at the needle's current spot. Tapping
// again while that countdown still stands does not restart it.
func (r Room) LockIn(uid string, phaseID int, needle Needle, now int64) (Room, error) {
	if err := r.check(uid, phaseID, Guessing); err != nil {
		return Room{}, err
	}
	if uid == r.Public.Turn.AuthorUID {
		return Room{}, ErrIsAuthor
	}
	if now >= r.Public.Deadline {
		return Room{}, ErrTooLate
	}
	needle = needle.during(phaseID)
	if r.Public.Lock.holds(needle) {
		return r, nil
	}
	r.Public.Lock = &Lock{EndsAt: now + lockMillis, Grab: needle.Grab, Value: needle.Value}
	return r, nil
}

// holds reports whether the needle is untouched since the lock was made.
func (l *Lock) holds(n Needle) bool {
	return l != nil && l.Grab == n.Grab && l.Value == n.Value
}

// Advance moves a timed phase on once its time is up. Every phone calls it, so
// early must be set only when the host taps a button. It ends writing or a
// reveal before time. Guessing cannot be cut short this way, only locked in.
func (r Room) Advance(uid string, phaseID int, early bool, needle Needle, now int64) (Room, error) {
	if err := r.check(uid, phaseID, Writing, Guessing, Reveal); err != nil {
		return Room{}, err
	}
	if early && uid != r.Public.HostUID {
		return Room{}, ErrNotHost
	}

	r = r.clone()
	timeUp := now >= r.Public.Deadline
	switch r.Public.Phase {
	case Writing:
		// Wait for drafts that phones send as the timer runs out.
		if !early && now <= r.Public.Deadline+answerGraceMillis {
			return Room{}, ErrTooEarly
		}
		r.finishWriting(now)
	case Guessing:
		needle = needle.during(phaseID)
		lock := r.Public.Lock
		lockedIn := lock.holds(needle) && now >= lock.EndsAt
		if !timeUp && !lockedIn {
			return Room{}, ErrTooEarly
		}
		r.reveal(needle.Value, now)
	case Reveal:
		if !early && !timeUp {
			return Room{}, ErrTooEarly
		}
		r.startTurn(r.Public.Turn.Index+1, now)
	}
	return r, nil
}

// Leave takes someone out of the room. During a game, an answer they have sent is
// still played, but nobody waits for them and they are not in the next game.
// It works in every phase, so it needs no phaseId. The caller should delete a
// room that comes back with no members.
func (r Room) Leave(uid string, now int64) (Room, error) {
	if !r.Members[uid] {
		return Room{}, ErrNotPlayer
	}
	r = r.clone()
	delete(r.Members, uid)
	delete(r.Public.Waiting, uid)
	if player, ok := r.Public.Players[uid]; ok {
		player.Left = true
		r.Public.Players[uid] = player
	}

	switch active := r.activePlayers(); {
	case r.Public.Phase == Lobby || r.Public.Phase == Finished:
		delete(r.Public.Players, uid)
	case len(active) == 0:
		r.backToLobby() // only people waiting to join are still here
	case r.Public.Phase == Writing && r.allSent():
		r.finishWriting(now)
	}
	// The last player can leave a finished game while others wait to join.
	if r.Public.Phase == Finished && len(r.activePlayers()) == 0 {
		r.backToLobby()
	}
	if active := r.activePlayers(); uid == r.Public.HostUID && len(active) > 0 {
		r.Public.HostUID = active[0]
	}
	return r, nil
}

// HandOver passes hosting to the longest-present player once the host has been
// offline for 30 seconds. offlineSince holds only people who are disconnected.
// The caller of a command is taken to be online whatever it says.
func (r Room) HandOver(caller string, offlineSince map[string]int64, now int64) Room {
	since, offline := offlineSince[r.Public.HostUID]
	if !offline || caller == r.Public.HostUID || now-since < hostGraceMillis {
		return r
	}
	for _, uid := range r.activePlayers() {
		if _, offline := offlineSince[uid]; !offline || uid == caller {
			r.Public.HostUID = uid
			break
		}
	}
	return r
}

// Again returns a finished room to the lobby with the group total cleared.
func (r Room) Again(uid string, phaseID int) (Room, error) {
	if err := r.checkHost(uid, phaseID, Finished); err != nil {
		return Room{}, err
	}
	r = r.clone()
	r.backToLobby()
	return r, nil
}

func (r Room) check(uid string, phaseID int, phases ...Phase) error {
	if player, ok := r.Public.Players[uid]; !ok || player.Left {
		return ErrNotPlayer
	}
	if phaseID != r.Public.PhaseID {
		return ErrStalePhase
	}
	if !slices.Contains(phases, r.Public.Phase) {
		return ErrWrongPhase
	}
	return nil
}

func (r Room) checkHost(uid string, phaseID int, phase Phase) error {
	if err := r.check(uid, phaseID, phase); err != nil {
		return err
	}
	if uid != r.Public.HostUID {
		return ErrNotHost
	}
	return nil
}
