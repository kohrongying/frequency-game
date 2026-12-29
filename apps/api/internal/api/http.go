package api

import (
	"encoding/json"
	"errors"
	"log"
	"net"
	"net/http"
	"slices"
	"strings"

	"frequency-api/internal/game"
	"frequency-api/internal/store"
)

var (
	errUnauthorized = errors.New("sign in again")
	errBadBody      = errors.New("the request is not valid JSON")
	errTooBig       = errors.New("that is too long to send")
)

var statuses = map[error]int{
	errUnauthorized: http.StatusUnauthorized,
	errBadBody:      http.StatusBadRequest,
	errTooBig:       http.StatusRequestEntityTooLarge,

	store.ErrRoomNotFound: http.StatusNotFound,
	store.ErrTooManyTries: http.StatusTooManyRequests,

	game.ErrBadName:       http.StatusBadRequest,
	game.ErrBadSettings:   http.StatusBadRequest,
	game.ErrAnswerEmpty:   http.StatusBadRequest,
	game.ErrAnswerNumber:  http.StatusBadRequest,
	game.ErrAnswerEndWord: http.StatusBadRequest,

	game.ErrNotHost:   http.StatusForbidden,
	game.ErrNotPlayer: http.StatusForbidden,
	game.ErrIsAuthor:  http.StatusForbidden,

	game.ErrStalePhase:  http.StatusConflict,
	game.ErrWrongPhase:  http.StatusConflict,
	game.ErrTooEarly:    http.StatusConflict,
	game.ErrTooLate:     http.StatusConflict,
	game.ErrAlreadySent: http.StatusConflict,
	game.ErrRoomFull:    http.StatusConflict,
}

// writeError sends a known error's message, which phones can show as it is.
// Anything else is logged and hidden.
func writeError(w http.ResponseWriter, err error) {
	status, message := http.StatusInternalServerError, "something went wrong, try again"
	for known, s := range statuses {
		if errors.Is(err, known) {
			status, message = s, known.Error()
		}
	}
	if status == http.StatusInternalServerError {
		log.Printf("error: %v", err)
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": message})
}

func cors(allowed []string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Vary", "Origin")
		if origin := r.Header.Get("Origin"); slices.Contains(allowed, origin) {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Methods", "POST, PUT, PATCH")
			w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
			w.Header().Set("Access-Control-Max-Age", "600")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// clientIP takes the last forwarded address, which Cloud Run adds itself. The
// ones before it come from the caller and could be made up.
func clientIP(r *http.Request) string {
	if forwarded := r.Header.Values("X-Forwarded-For"); len(forwarded) > 0 {
		ips := strings.Split(forwarded[len(forwarded)-1], ",")
		return strings.TrimSpace(ips[len(ips)-1])
	}
	host, _, _ := net.SplitHostPort(r.RemoteAddr)
	return host
}
