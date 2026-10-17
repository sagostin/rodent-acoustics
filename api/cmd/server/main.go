// Command server runs the Rodent Acoustics API.
package main

import (
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"

	"rodentacoustics/api/internal/auth"
	"rodentacoustics/api/internal/httpapi"
	"rodentacoustics/api/internal/models"
	"rodentacoustics/api/internal/notify"
	"rodentacoustics/api/internal/store"
	"rodentacoustics/api/internal/web"
)

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func main() {
	// .env is optional; real env wins. Dev keeps one root .env that both
	// compose and the API read (godotenv: first file wins on duplicates).
	_ = godotenv.Load(".env", "../.env")

	dsn := env("DATABASE_URL", "postgres://rodent:rodent@localhost:5432/rodent_acoustics?sslmode=disable")
	addr := env("LISTEN_ADDR", ":8080")
	secret := env("SESSION_SECRET", "")
	if secret == "" {
		log.Fatal("SESSION_SECRET is required (see .env.example)")
	}

	db, err := store.Open(dsn)
	if err != nil {
		log.Fatalf("store: %v", err)
	}
	if err := store.Seed(db, env("ADMIN_EMAIL", ""), env("ADMIN_PASSWORD", "")); err != nil {
		log.Fatalf("seed: %v", err)
	}

	authSvc, err := auth.NewService(db, secret, env("SECURE_COOKIES", "false") == "true")
	if err != nil {
		log.Fatalf("auth: %v", err)
	}

	srv := &httpapi.Server{
		DB:   db,
		Auth: authSvc,
	}
	// Booking notifications: SMTP when configured, server log otherwise.
	if smtpCfg, ok := notify.FromEnv(); ok {
		srv.NotifyBooking = func(b models.Booking) {
			if err := notify.SendBooking(smtpCfg, b); err != nil {
				log.Printf("booking #%d notify failed: %v", b.ID, err)
			}
		}
	} else {
		srv.NotifyBooking = func(b models.Booking) {
			log.Printf("booking #%d stored (SMTP_HOST unset, no email sent): %s on %s", b.ID, b.Crew, b.Date)
		}
	}

	r := httpapi.NewRouter(srv)
	// Everything the API doesn't claim is the SPA (frozen URL contract).
	r.NotFound(web.SPAHandler())

	log.Printf("rodent-acoustics api listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, r))
}
