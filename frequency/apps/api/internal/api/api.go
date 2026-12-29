// Package api serves the game commands over HTTP. Phones get every update from
// the database, so commands answer only with success or an error.
package api

import (
	"context"
	cryptorand "crypto/rand"
	"encoding/json"
	"errors"
	"io"
	"math/rand/v2"
	"net/http"
	"strings"
	"time"

	"frequency-api/internal/game"
	"frequency-api/internal/store"
)

const (
	maxBody = 100 << 10

	// Friends on one Wi-Fi network share an IP address, so it gets more tries.
	joinsPerUser = 20
	joinsPerIP   = 100
)

// VerifyToken returns the user ID in a Firebase ID token.
type VerifyToken func(ctx context.Context, token string) (uid string, err error)

type server struct {
	store  *store.Store
	deck   []game.Category
	verify VerifyToken
}

// body holds the fields of every command. Each command reads only its own.
type body struct {
	PhaseID int    `json:"phaseId"`
	Name    string `json:"name"`
	Answer  string `json:"answer"`
	Early   bool   `json:"early"`
	game.Settings
}

type call struct {
	*http.Request
	uid  string
	code string
	now  int64
	body body
}

type command func(c call, r game.Room) (game.Room, error)

func New(s *store.Store, deck []game.Category, verify VerifyToken, allowedOrigins []string) http.Handler {
	srv := &server{store: s, deck: deck, verify: verify}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /rooms", srv.handle(srv.create))
	mux.HandleFunc("POST /rooms/{code}/join", srv.handle(srv.join))
	for pattern, cmd := range map[string]command{
		"POST /rooms/{code}/leave":     srv.leave,
		"PATCH /rooms/{code}/settings": srv.settings,
		"POST /rooms/{code}/start":     srv.start,
		"POST /rooms/{code}/refresh":   srv.refresh,
		"PUT /rooms/{code}/answer":     srv.answer,
		"POST /rooms/{code}/lock":      srv.lock,
		"POST /rooms/{code}/advance":   srv.advance,
		"POST /rooms/{code}/again":     srv.again,
	} {
		mux.HandleFunc(pattern, srv.handle(func(w http.ResponseWriter, c call) error {
			return srv.run(w, c, cmd)
		}))
	}
	return cors(allowedOrigins, mux)
}

// handle checks who is calling and reads the body before running a command.
func (s *server) handle(next func(http.ResponseWriter, call) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok {
			writeError(w, errUnauthorized)
			return
		}
		uid, err := s.verify(r.Context(), token)
		if err != nil {
			writeError(w, errUnauthorized)
			return
		}
		c := call{Request: r, uid: uid, code: r.PathValue("code"), now: time.Now().UnixMilli()}
		err = json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody)).Decode(&c.body)
		if err != nil && err != io.EOF {
			if _, tooBig := errors.AsType[*http.MaxBytesError](err); tooBig {
				err = errTooBig
			} else {
				err = errBadBody
			}
			writeError(w, err)
			return
		}
		if err := next(w, c); err != nil {
			writeError(w, err)
		}
	}
}

// run applies a command to its room, first passing hosting on if the host has gone.
func (s *server) run(w http.ResponseWriter, c call, cmd command) error {
	offline, err := s.store.OfflineSince(c.Context(), c.code)
	if err != nil {
		return err
	}
	err = s.store.Update(c.Context(), c.code, func(r game.Room) (game.Room, error) {
		return cmd(c, r.HandOver(c.uid, offline, c.now))
	})
	if err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *server) limit(c call) error {
	if err := s.store.Limit(c.Context(), "user "+c.uid, joinsPerUser, c.now); err != nil {
		return err
	}
	return s.store.Limit(c.Context(), "ip "+clientIP(c.Request), joinsPerIP, c.now)
}

func (s *server) create(w http.ResponseWriter, c call) error {
	if err := s.limit(c); err != nil {
		return err
	}
	room, err := game.New(c.uid, c.body.Name, c.now)
	if err != nil {
		return err
	}
	code, err := s.store.Create(c.Context(), room)
	if err != nil {
		return err
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	return json.NewEncoder(w).Encode(map[string]string{"code": code})
}

func (s *server) join(w http.ResponseWriter, c call) error {
	if err := s.limit(c); err != nil {
		return err
	}
	return s.run(w, c, func(c call, r game.Room) (game.Room, error) {
		return r.Join(c.uid, c.body.Name, c.now)
	})
}

func (s *server) leave(c call, r game.Room) (game.Room, error) {
	return r.Leave(c.uid, c.now)
}

func (s *server) settings(c call, r game.Room) (game.Room, error) {
	return r.SetSettings(c.uid, c.body.PhaseID, c.body.Settings)
}

func (s *server) start(c call, r game.Room) (game.Room, error) {
	return r.Start(c.uid, c.body.PhaseID, s.deck, newRand(), c.now)
}

func (s *server) refresh(c call, r game.Room) (game.Room, error) {
	return r.Refresh(c.uid, c.body.PhaseID, s.deck, newRand(), c.now)
}

func (s *server) answer(c call, r game.Room) (game.Room, error) {
	return r.Answer(c.uid, c.body.PhaseID, c.body.Answer, c.now)
}

func (s *server) lock(c call, r game.Room) (game.Room, error) {
	needle, err := s.store.Needle(c.Context(), c.code)
	if err != nil {
		return game.Room{}, err
	}
	return r.LockIn(c.uid, c.body.PhaseID, needle, c.now)
}

// advance is called by every phone as time runs out. The first call wins, and
// the rest succeed without changing anything.
func (s *server) advance(c call, r game.Room) (game.Room, error) {
	needle, err := s.store.Needle(c.Context(), c.code)
	if err != nil {
		return game.Room{}, err
	}
	next, err := r.Advance(c.uid, c.body.PhaseID, c.body.Early, needle, c.now)
	if errors.Is(err, game.ErrStalePhase) {
		return r, nil
	}
	return next, err
}

func (s *server) again(c call, r game.Room) (game.Room, error) {
	return r.Again(c.uid, c.body.PhaseID)
}

// newRand is seeded from the system's secure source, so arrows cannot be predicted.
func newRand() *rand.Rand {
	var seed [32]byte
	cryptorand.Read(seed[:])
	return rand.New(rand.NewChaCha8(seed))
}
