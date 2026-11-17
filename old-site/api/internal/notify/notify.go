// Package notify sends booking-request emails over SMTP. Configuration comes
// from SMTP_* / BOOKING_NOTIFY_EMAIL env vars (see .env.example). When
// SMTP_HOST is unset the site keeps working — submissions are stored in the
// database and main logs them instead.
package notify

import (
	"fmt"
	"net"
	"net/smtp"
	"os"
	"strings"
	"time"

	"rodentacoustics/api/internal/models"
)

// Config holds SMTP connection details plus the notification recipient.
type Config struct {
	Host string
	Port string
	User string
	Pass string
	From string // defaults to User, then To
	To   string // booking@rodentacoustics.ca
}

// FromEnv reads SMTP_HOST, SMTP_PORT, SMTP_USER, SMTP_PASS, SMTP_FROM and
// BOOKING_NOTIFY_EMAIL. ok is false when SMTP_HOST is unset (dev default).
func FromEnv() (cfg Config, ok bool) {
	cfg = Config{
		Host: os.Getenv("SMTP_HOST"),
		Port: os.Getenv("SMTP_PORT"),
		User: os.Getenv("SMTP_USER"),
		Pass: os.Getenv("SMTP_PASS"),
		From: os.Getenv("SMTP_FROM"),
		To:   os.Getenv("BOOKING_NOTIFY_EMAIL"),
	}
	if cfg.Host == "" {
		return cfg, false
	}
	if cfg.Port == "" {
		cfg.Port = "587"
	}
	if cfg.To == "" {
		cfg.To = "booking@rodentacoustics.ca"
	}
	if cfg.From == "" {
		if cfg.User != "" {
			cfg.From = cfg.User
		} else {
			cfg.From = cfg.To
		}
	}
	return cfg, true
}

// BookingMessage builds the plaintext email for a booking request. Kept
// separate for tests.
func BookingMessage(cfg Config, b models.Booking) []byte {
	var body strings.Builder
	fmt.Fprintf(&body, "Booking request #%d\n", b.ID)
	fmt.Fprintf(&body, "Received: %s\n\n", b.CreatedAt.Format(time.RFC3339))
	fmt.Fprintf(&body, "Crew / event: %s\n", b.Crew)
	fmt.Fprintf(&body, "Date:         %s\n", b.Date)
	fmt.Fprintf(&body, "Crowd:        %s\n", b.Crowd)
	fmt.Fprintf(&body, "Power:        %s\n", b.Power)
	if b.Message != "" {
		fmt.Fprintf(&body, "\nMessage:\n%s\n", b.Message)
	}

	var msg strings.Builder
	fmt.Fprintf(&msg, "From: %s\r\n", cfg.From)
	fmt.Fprintf(&msg, "To: %s\r\n", cfg.To)
	fmt.Fprintf(&msg, "Subject: Booking request: %s — %s\r\n", b.Crew, b.Date)
	msg.WriteString("Content-Type: text/plain; charset=utf-8\r\n")
	msg.WriteString("\r\n")
	msg.WriteString(body.String())
	return []byte(msg.String())
}

// SendBooking delivers the booking notification. PlainAuth is used only when
// credentials are configured; smtp.SendMail upgrades to STARTTLS when the
// server offers it (port 587), which is the expected setup.
func SendBooking(cfg Config, b models.Booking) error {
	addr := net.JoinHostPort(cfg.Host, cfg.Port)
	var auth smtp.Auth
	if cfg.User != "" {
		auth = smtp.PlainAuth("", cfg.User, cfg.Pass, cfg.Host)
	}
	return smtp.SendMail(addr, auth, cfg.From, []string{cfg.To}, BookingMessage(cfg, b))
}
