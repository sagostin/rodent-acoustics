// Package auth implements the single-admin session: bcrypt check against
// the AdminUser row plus an HMAC-signed session cookie.
package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"rodentacoustics/api/internal/models"
)

const (
	cookieName = "ra_session"
	sessionTTL = 7 * 24 * time.Hour
)

// Service issues and checks admin sessions.
type Service struct {
	db     *gorm.DB
	secret []byte
	secure bool // Secure cookie flag (https in prod)
}

func NewService(db *gorm.DB, secret string, secure bool) (*Service, error) {
	if len(secret) < 16 {
		return nil, errors.New("SESSION_SECRET must be at least 16 characters")
	}
	return &Service{db: db, secret: []byte(secret), secure: secure}, nil
}

// Login verifies credentials; on success it sets the session cookie.
func (s *Service) Login(w http.ResponseWriter, email, password string) error {
	var u models.AdminUser
	if err := s.db.Where("email = ?", email).First(&u).Error; err != nil {
		return errors.New("invalid credentials")
	}
	if bcrypt.CompareHashAndPassword(u.PasswordHash, []byte(password)) != nil {
		return errors.New("invalid credentials")
	}
	raw, err := s.sign(u.ID)
	if err != nil {
		return err
	}
	http.SetCookie(w, &http.Cookie{
		Name:     cookieName,
		Value:    raw,
		Path:     "/",
		HttpOnly: true,
		Secure:   s.secure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(sessionTTL.Seconds()),
	})
	return nil
}

// Logout clears the session cookie.
func (s *Service) Logout(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name: cookieName, Value: "", Path: "/", HttpOnly: true,
		Secure: s.secure, SameSite: http.SameSiteLaxMode, MaxAge: -1,
	})
}

// CurrentUser returns the logged-in admin, or nil.
func (s *Service) CurrentUser(r *http.Request) *models.AdminUser {
	c, err := r.Cookie(cookieName)
	if err != nil {
		return nil
	}
	id, err := s.verify(c.Value)
	if err != nil {
		return nil
	}
	var u models.AdminUser
	if err := s.db.First(&u, id).Error; err != nil {
		return nil
	}
	return &u
}

// RequireAdmin is middleware guarding /admin endpoints.
func (s *Service) RequireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.CurrentUser(r) == nil {
			http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// Cookie format: "<userID>.<expiryUnix>.<nonce>.<hex hmac>"
func (s *Service) sign(userID uint) (string, error) {
	nonce := make([]byte, 16)
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}
	exp := time.Now().Add(sessionTTL).Unix()
	body := fmt.Sprintf("%d.%d.%s", userID, exp, base64.RawURLEncoding.EncodeToString(nonce))
	return body + "." + s.mac(body), nil
}

func (s *Service) verify(raw string) (uint, error) {
	parts := strings.Split(raw, ".")
	if len(parts) != 4 {
		return 0, errors.New("bad cookie")
	}
	body := strings.Join(parts[:3], ".")
	if !hmac.Equal([]byte(parts[3]), []byte(s.mac(body))) {
		return 0, errors.New("bad signature")
	}
	exp, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil || time.Now().Unix() > exp {
		return 0, errors.New("expired")
	}
	id, err := strconv.ParseUint(parts[0], 10, 64)
	if err != nil {
		return 0, errors.New("bad id")
	}
	return uint(id), nil
}

func (s *Service) mac(body string) string {
	h := hmac.New(sha256.New, s.secret)
	h.Write([]byte(body))
	return hex.EncodeToString(h.Sum(nil))
}
