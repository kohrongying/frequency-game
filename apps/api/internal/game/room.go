// Package game holds Frequency's rules as pure functions: each command takes a
// room and returns a new one, leaving the original untouched. It does no I/O.
// The caller loads and saves the room, and passes in the time and the needle.
package game

import (
	"cmp"
	"maps"
	"slices"
)

type Phase string

const (
	Lobby    Phase = "lobby"
	Writing  Phase = "writing"
	Guessing Phase = "guessing"
	Reveal   Phase = "reveal"
	Finished Phase = "finished"
)

// Room mirrors rooms/{code} in the database. Phones can read Public, and their
// own entry in Cards. They can never read Secret.
type Room struct {
	Members map[string]bool `json:"members"`
	Secret  Secret          `json:"secret"`
	Cards   map[string]Card `json:"cards"`
	Public  Public          `json:"public"`
}

type Secret struct {
	Cards     map[string]Card `json:"cards"`
	TurnOrder []string        `json:"turnOrder"`
}

type Card struct {
	Low    string `json:"low"`
	High   string `json:"high"`
	Target int    `json:"target"`
	Answer string `json:"answer,omitempty"`
}

// Public is sent to every phone in the room. Never put an arrow in it before
// the reveal, or an answer before its turn.
type Public struct {
	Phase       Phase             `json:"phase"`
	PhaseID     int               `json:"phaseId"`
	Deadline    int64             `json:"deadline"` // Unix milliseconds, 0 when untimed
	HostUID     string            `json:"hostUid"`
	GroupScore  int               `json:"groupScore"`
	ScoredTurns int               `json:"scoredTurns"` // the best possible score is 10 times this
	Settings    Settings          `json:"settings"`
	Players     map[string]Player `json:"players"`
	Waiting     map[string]Player `json:"waiting,omitempty"` // joined mid-game
	Turn        *Turn             `json:"turn,omitempty"`
	Lock        *Lock             `json:"lock,omitempty"`
	Result      *Result           `json:"result,omitempty"`
}

type Settings struct {
	WriteSeconds int `json:"writeSeconds"`
	GuessSeconds int `json:"guessSeconds"`
}

type Player struct {
	Name     string `json:"name"`
	Left     bool   `json:"left,omitempty"` // gone, but named until the game ends
	Color    int    `json:"color"`
	Sent     bool   `json:"sent"`
	JoinedAt int64  `json:"joinedAt"`
}

type Turn struct {
	Index     int    `json:"index"`
	Total     int    `json:"total"`
	AuthorUID string `json:"authorUid"`
	Low       string `json:"low"`
	High      string `json:"high"`
	Answer    string `json:"answer"`
}

type Lock struct {
	EndsAt int64 `json:"endsAt"`
	Grab   int   `json:"grab"`
	Value  int   `json:"value"`
}

type Result struct {
	Target        int    `json:"target"`
	Guess         int    `json:"guess"`
	Points        int    `json:"points"`
	NextAuthorUID string `json:"nextAuthorUid,omitempty"`
}

// Needle mirrors live/{code}/needle, which phones write directly.
type Needle struct {
	Value   int    `json:"value"`
	By      string `json:"by"`
	Grab    int    `json:"grab"`
	PhaseID int    `json:"phaseId"`
}

// during returns the needle for a phase. One left over from an earlier phase
// has not been moved in this one, so it counts at its starting point.
func (n Needle) during(phaseID int) Needle {
	if n.PhaseID != phaseID {
		return Needle{Value: needleStart, PhaseID: phaseID}
	}
	return n
}

// clone copies the maps and slices that commands change in place. Turn, Lock and
// Result are always replaced whole, so sharing them is safe.
func (r Room) clone() Room {
	r.Members = maps.Clone(r.Members)
	r.Cards = maps.Clone(r.Cards)
	r.Secret.Cards = maps.Clone(r.Secret.Cards)
	r.Secret.TurnOrder = slices.Clone(r.Secret.TurnOrder)
	r.Public.Players = maps.Clone(r.Public.Players)
	r.Public.Waiting = maps.Clone(r.Public.Waiting)
	return r
}

// playersInOrder lists player IDs from the earliest to join to the latest.
func (r Room) playersInOrder() []string {
	return slices.SortedFunc(maps.Keys(r.Public.Players), func(a, b string) int {
		return cmp.Or(
			cmp.Compare(r.Public.Players[a].JoinedAt, r.Public.Players[b].JoinedAt),
			cmp.Compare(a, b),
		)
	})
}

// activePlayers lists the players who have not left, in the same order.
func (r Room) activePlayers() []string {
	return slices.DeleteFunc(r.playersInOrder(), func(uid string) bool {
		return r.Public.Players[uid].Left
	})
}
