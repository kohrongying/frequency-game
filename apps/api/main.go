package main

import (
	"cmp"
	"context"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	firebase "firebase.google.com/go/v4"

	"frequency-api/internal/api"
	"frequency-api/internal/game"
	"frequency-api/internal/store"
)

func main() {
	handler, err := newHandler(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	server := &http.Server{
		Addr:              ":" + cmp.Or(os.Getenv("PORT"), "8080"),
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
	}
	log.Printf("frequency-api listening on %s", server.Addr)
	log.Fatal(server.ListenAndServe())
}

// newHandler connects to Firebase with Application Default Credentials, or to
// the emulators when the environment points at them.
func newHandler(ctx context.Context) (http.Handler, error) {
	app, err := firebase.NewApp(ctx, &firebase.Config{
		ProjectID:   os.Getenv("FIREBASE_PROJECT_ID"),
		DatabaseURL: os.Getenv("FIREBASE_DATABASE_URL"),
	})
	if err != nil {
		return nil, err
	}
	database, err := app.Database(ctx)
	if err != nil {
		return nil, err
	}
	auth, err := app.Auth(ctx)
	if err != nil {
		return nil, err
	}
	deck, err := game.LoadDeck()
	if err != nil {
		return nil, err
	}
	verify := func(ctx context.Context, token string) (string, error) {
		t, err := auth.VerifyIDToken(ctx, token)
		if err != nil {
			return "", err
		}
		return t.UID, nil
	}
	origins := strings.Split(os.Getenv("ALLOWED_ORIGINS"), ",")
	return api.New(store.New(database), deck, verify, origins), nil
}
