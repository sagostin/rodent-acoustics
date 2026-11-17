// Package httpapi wires the chi router: public endpoints, auth, and the
// admin CRUD group. Handlers stay thin over the store.
package httpapi

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"gorm.io/gorm"

	"rodentacoustics/api/internal/auth"
	"rodentacoustics/api/internal/models"
	"rodentacoustics/api/internal/serial"
)

// Server holds the dependencies handlers need.
type Server struct {
	DB   *gorm.DB
	Auth *auth.Service
	// NotifyBooking is called asynchronously after a booking is stored.
	// The default implementation is a no-op; main wires SMTP.
	NotifyBooking func(models.Booking)
}

// NewRouter builds the /api/v1 route tree.
func NewRouter(s *Server) chi.Router {
	r := chi.NewRouter()
	r.Use(middleware.RequestID, middleware.Recoverer, middleware.Logger)

	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/health", func(w http.ResponseWriter, _ *http.Request) {
			writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
		})

		r.Get("/units", s.listUnits)
		r.Get("/units/{boxID}", s.getUnit)
		r.Get("/models", s.listModels)
		r.Get("/models/{slug}", s.getModel)
		r.Get("/serial/verify", s.verifySerial)
		r.Get("/fund", s.getFund)
		r.Get("/service", s.getService)
		r.Get("/log", s.listLogPosts)
		r.Get("/log/{slug}", s.getLogPost)
		r.Get("/content", s.listContent)
		r.Get("/stacks", s.listStacks)
		r.Get("/stacks/{slug}", s.getStack)
		r.Get("/service-intervals", s.listServiceIntervals)
		r.Get("/faq", s.listFaq)
		r.Get("/files/{key}", s.serveFile)
		r.Post("/bookings", s.createBooking)

		r.Post("/auth/login", s.login)
		r.Post("/auth/logout", s.logout)
		r.Get("/auth/me", s.me)

		r.Route("/admin", func(r chi.Router) {
			r.Use(s.Auth.RequireAdmin)
			r.Get("/plates/sheet.svg", s.allPlatesSheet)
			r.Get("/bookings", s.listBookings)
			r.Patch("/bookings/{id}", s.updateBooking)

			r.Post("/units", s.createUnit)
			r.Post("/units/mint-serial", s.mintSerial)
			r.Patch("/units/{boxID}", s.updateUnit)
			r.Delete("/units/{boxID}", s.deleteUnit)
			r.Get("/units/{boxID}/qr.svg", s.unitQR)
			r.Get("/units/{boxID}/plate-qr.svg", s.unitPlateQR)
			r.Get("/units/{boxID}/plate-qr-inverted.svg", s.unitPlateQRInverted)
			r.Get("/units/{boxID}/plate-spec.svg", s.unitPlateSpec)
			r.Get("/units/{boxID}/stencil.svg", s.unitStencil)

			r.Post("/models", s.createModel)
			r.Patch("/models/{slug}", s.updateModel)
			r.Delete("/models/{slug}", s.deleteModel)

			r.Post("/service-entries", s.createServiceEntry)
			r.Patch("/service-entries/{number}", s.updateServiceEntry)
			r.Delete("/service-entries/{number}", s.deleteServiceEntry)

			r.Post("/ledger-entries", s.createLedgerEntry)
			r.Patch("/ledger-entries/{id}", s.updateLedgerEntry)
			r.Delete("/ledger-entries/{id}", s.deleteLedgerEntry)

			r.Get("/fund-goals", s.listFundGoals)
			r.Post("/fund-goals", s.createFundGoal)
			r.Patch("/fund-goals/{id}", s.updateFundGoal)
			r.Delete("/fund-goals/{id}", s.deleteFundGoal)

			r.Get("/log-posts", s.listAllLogPosts)
			r.Post("/log-posts", s.createLogPost)
			r.Patch("/log-posts/{slug}", s.updateLogPost)
			r.Delete("/log-posts/{slug}", s.deleteLogPost)

			r.Get("/content", s.listContent)
			r.Put("/content/{key}", s.upsertContent)
			r.Delete("/content/{key}", s.deleteContent)

			r.Post("/stacks", s.createStack)
			r.Patch("/stacks/{slug}", s.updateStack)
			r.Delete("/stacks/{slug}", s.deleteStack)

			r.Get("/service-intervals", s.listServiceIntervals)
			r.Post("/service-intervals", s.createServiceInterval)
			r.Patch("/service-intervals/{id}", s.updateServiceInterval)
			r.Delete("/service-intervals/{id}", s.deleteServiceInterval)

			r.Get("/faq", s.listFaq)
			r.Post("/faq", s.createFaq)
			r.Patch("/faq/{id}", s.updateFaq)
			r.Delete("/faq/{id}", s.deleteFaq)

			r.Get("/files", s.listFiles)
			r.Post("/files", s.uploadFile)
			r.Delete("/files/{key}", s.deleteFile)
		})
	})
	return r
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func (s *Server) listUnits(w http.ResponseWriter, _ *http.Request) {
	var units []models.Unit
	if err := s.DB.Preload("Model").Order("production_no").Find(&units).Error; err != nil {
		writeError(w, http.StatusInternalServerError, "db error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"units": units})
}

func (s *Server) getUnit(w http.ResponseWriter, r *http.Request) {
	var u models.Unit
	err := s.DB.Preload("Model").
		Where("lower(box_id) = ?", strings.ToLower(chi.URLParam(r, "boxID"))).
		First(&u).Error
	if err != nil {
		writeError(w, http.StatusNotFound, "no such box")
		return
	}
	writeJSON(w, http.StatusOK, u)
}

func (s *Server) listModels(w http.ResponseWriter, _ *http.Request) {
	var list []models.Model
	if err := s.DB.Preload("Units").Order("series, sort, slug").Find(&list).Error; err != nil {
		writeError(w, http.StatusInternalServerError, "db error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"models": list})
}

func (s *Server) getModel(w http.ResponseWriter, r *http.Request) {
	var m models.Model
	err := s.DB.Preload("Units").
		Where("lower(slug) = ?", strings.ToLower(chi.URLParam(r, "slug"))).
		First(&m).Error
	if err != nil {
		writeError(w, http.StatusNotFound, "no such model")
		return
	}
	writeJSON(w, http.StatusOK, m)
}

// verifySerial mirrors the states the /scan page shows: format → check →
// unknown → ok. Client-side JS does the same for instant feedback.
func (s *Server) verifySerial(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("s")
	p, ok := serial.Parse(q)
	if !ok {
		writeJSON(w, http.StatusOK, map[string]any{"state": "format"})
		return
	}
	want, _ := serial.CheckDigit(q)
	if want != p.Check {
		writeJSON(w, http.StatusOK, map[string]any{"state": "check", "expected": want})
		return
	}
	var u models.Unit
	if err := s.DB.Preload("Model").Where("serial = ?", strings.ToUpper(q)).First(&u).Error; err != nil {
		writeJSON(w, http.StatusOK, map[string]any{"state": "unknown"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"state": "ok", "unit": u})
}

func (s *Server) getFund(w http.ResponseWriter, _ *http.Request) {
	var entries []models.LedgerEntry
	if err := s.DB.Preload("Unit").Preload("ServiceEntry").
		Order("month desc, id desc").Find(&entries).Error; err != nil {
		writeError(w, http.StatusInternalServerError, "db error")
		return
	}
	var total int64
	s.DB.Model(&models.LedgerEntry{}).Select("coalesce(sum(cost_cents),0)").Scan(&total)
	var goal *models.FundGoal
	var g models.FundGoal
	if err := s.DB.Where("active").First(&g).Error; err == nil {
		goal = &g
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"entries": entries, "totalSpentCents": total, "goal": goal,
	})
}

func (s *Server) getService(w http.ResponseWriter, _ *http.Request) {
	var units []models.Unit
	if err := s.DB.Preload("Model").Order("production_no").Find(&units).Error; err != nil {
		writeError(w, http.StatusInternalServerError, "db error")
		return
	}
	var repairs []models.ServiceEntry
	if err := s.DB.Preload("Unit").Order("number").Find(&repairs).Error; err != nil {
		writeError(w, http.StatusInternalServerError, "db error")
		return
	}
	var intervals []models.ServiceInterval
	if err := s.DB.Order("sort, id").Find(&intervals).Error; err != nil {
		writeError(w, http.StatusInternalServerError, "db error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"odometers": units, "repairs": repairs, "intervals": intervals,
	})
}

func (s *Server) listLogPosts(w http.ResponseWriter, _ *http.Request) {
	var posts []models.LogPost
	if err := s.DB.Where("published_at is not null").
		Order("published_at desc").Find(&posts).Error; err != nil {
		writeError(w, http.StatusInternalServerError, "db error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"posts": posts})
}

// getLogPost returns a single published post by slug. Drafts and missing
// slugs both 404 — drafts must never be reachable without the admin cookie.
func (s *Server) getLogPost(w http.ResponseWriter, r *http.Request) {
	slug := strings.TrimSpace(chi.URLParam(r, "slug"))
	if slug == "" {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	var p models.LogPost
	if err := s.DB.Where("slug = ?", slug).First(&p).Error; err != nil {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	if p.PublishedAt == nil {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	writeJSON(w, http.StatusOK, p)
}

func (s *Server) createBooking(w http.ResponseWriter, r *http.Request) {
	var b models.Booking
	if err := json.NewDecoder(r.Body).Decode(&b); err != nil {
		writeError(w, http.StatusBadRequest, "bad request")
		return
	}
	b.Crew = strings.TrimSpace(b.Crew)
	if b.Crew == "" || b.Date == "" {
		writeError(w, http.StatusBadRequest, "crew and date are required")
		return
	}
	b.ID = 0
	b.Status = "new"
	if err := s.DB.Create(&b).Error; err != nil {
		writeError(w, http.StatusInternalServerError, "db error")
		return
	}
	if s.NotifyBooking != nil {
		go s.NotifyBooking(b)
	}
	writeJSON(w, http.StatusCreated, map[string]any{"id": b.ID})
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "bad request")
		return
	}
	if err := s.Auth.Login(w, strings.TrimSpace(body.Email), body.Password); err != nil {
		writeError(w, http.StatusUnauthorized, "invalid credentials")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) logout(w http.ResponseWriter, _ *http.Request) {
	s.Auth.Logout(w)
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) me(w http.ResponseWriter, r *http.Request) {
	u := s.Auth.CurrentUser(r)
	if u == nil {
		writeError(w, http.StatusUnauthorized, "not logged in")
		return
	}
	writeJSON(w, http.StatusOK, u)
}

func (s *Server) listBookings(w http.ResponseWriter, _ *http.Request) {
	var bookings []models.Booking
	if err := s.DB.Order("created_at desc").Find(&bookings).Error; err != nil {
		writeError(w, http.StatusInternalServerError, "db error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"bookings": bookings})
}
