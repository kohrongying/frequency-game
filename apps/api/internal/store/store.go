// Package store keeps rooms in the Realtime Database. Every change to a room is
// one database transaction, so any number of API instances can serve it.
package store

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"math/big"
	"regexp"

	"firebase.google.com/go/v4/db"

	"frequency-api/internal/game"
)

var (
	ErrRoomNotFound = errors.New("no room with that code")
	ErrTooManyTries = errors.New("too many tries, wait a minute")

	errCodeTaken = errors.New("room code is taken")
)

// Room codes leave out B, D, F, I, N and O, which look or sound like others.
const codeLetters = "ACEGHJKLMPQRSTUVWXYZ"

var validCode = regexp.MustCompile("^[" + codeLetters + "]{4}$")

type Store struct {
	db *db.Client
}

func New(client *db.Client) *Store {
	return &Store{db: client}
}

// Create saves a new room under an unused code and returns the code.
func (s *Store) Create(ctx context.Context, room game.Room) (string, error) {
	for range 10 {
		code := newCode()
		err := s.db.NewRef("rooms/"+code).Transaction(ctx, func(node db.TransactionNode) (any, error) {
			var existing *game.Room
			if err := node.Unmarshal(&existing); err != nil {
				return nil, err
			}
			if existing != nil {
				return nil, errCodeTaken
			}
			return room, nil
		})
		if errors.Is(err, errCodeTaken) {
			continue
		}
		if err != nil {
			return "", err
		}
		// An earlier room with this code may have left these behind.
		return code, s.db.NewRef("").Update(ctx, map[string]any{"live/" + code: nil, "presence/" + code: nil})
	}
	return "", errCodeTaken
}

func newCode() string {
	code := make([]byte, 4)
	for i := range code {
		n, _ := rand.Int(rand.Reader, big.NewInt(int64(len(codeLetters)))) // never fails
		code[i] = codeLetters[n.Int64()]
	}
	return string(code)
}

// Update changes a room in one transaction, and deletes it once it is empty.
// change may run several times, whenever another command gets in first.
func (s *Store) Update(ctx context.Context, code string, change func(game.Room) (game.Room, error)) error {
	if !validCode.MatchString(code) {
		return ErrRoomNotFound
	}
	return s.db.NewRef("rooms/"+code).Transaction(ctx, func(node db.TransactionNode) (any, error) {
		var room *game.Room
		if err := node.Unmarshal(&room); err != nil {
			return nil, err
		}
		if room == nil {
			return nil, ErrRoomNotFound
		}
		changed, err := change(*room)
		if err != nil {
			return nil, err
		}
		if len(changed.Members) == 0 {
			return nil, nil
		}
		return changed, nil
	})
}

func (s *Store) Needle(ctx context.Context, code string) (game.Needle, error) {
	var needle game.Needle
	err := s.db.NewRef("live/"+code+"/needle").Get(ctx, &needle)
	return needle, err
}

// OfflineSince lists when each disconnected person was last seen.
func (s *Store) OfflineSince(ctx context.Context, code string) (map[string]int64, error) {
	if !validCode.MatchString(code) {
		return nil, ErrRoomNotFound
	}
	var presence map[string]any // true while connected, then a time
	if err := s.db.NewRef("presence/"+code).Get(ctx, &presence); err != nil {
		return nil, err
	}
	offline := map[string]int64{}
	for uid, v := range presence {
		if since, ok := v.(float64); ok {
			offline[uid] = int64(since)
		}
	}
	return offline, nil
}

// Limit counts one try against key and refuses more than most in a minute. The
// count is in the database so that it holds across instances.
func (s *Store) Limit(ctx context.Context, key string, most int, now int64) error {
	type window struct {
		Minute int64 `json:"minute"`
		Count  int   `json:"count"`
	}
	// Hashed because an IP address cannot be a database key, nor should it be kept.
	sum := sha256.Sum256([]byte(key))
	ref := s.db.NewRef("limits/" + hex.EncodeToString(sum[:16]))
	return ref.Transaction(ctx, func(node db.TransactionNode) (any, error) {
		var w window
		if err := node.Unmarshal(&w); err != nil {
			return nil, err
		}
		if minute := now / 60_000; w.Minute != minute {
			w = window{Minute: minute}
		}
		if w.Count >= most {
			return nil, ErrTooManyTries
		}
		w.Count++
		return w, nil
	})
}
