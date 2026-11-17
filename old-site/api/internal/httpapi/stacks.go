// Stack configs — typed rows for the public /stacks page and the admin
// panel. Order is by `sort` ascending.
package httpapi

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"

	"rodentacoustics/api/internal/models"
)

func (s *Server) listStacks(w http.ResponseWriter, _ *http.Request) {
	var rows []models.Stack
	if err := s.DB.Order("sort, id").Find(&rows).Error; err != nil {
		writeError(w, http.StatusInternalServerError, "db error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"stacks": rows})
}

func (s *Server) getStack(w http.ResponseWriter, r *http.Request) {
	var st models.Stack
	if err := s.DB.Where("lower(slug) = ?", strings.ToLower(chi.URLParam(r, "slug"))).First(&st).Error; err != nil {
		writeError(w, http.StatusNotFound, "no such stack")
		return
	}
	writeJSON(w, http.StatusOK, st)
}

func (s *Server) createStack(w http.ResponseWriter, r *http.Request) {
	var st models.Stack
	if !decode(w, r, &st) {
		return
	}
	st.Slug = strings.ToLower(strings.TrimSpace(st.Slug))
	if st.Slug == "" || st.Name == "" {
		writeError(w, http.StatusBadRequest, "slug and name are required")
		return
	}
	st.ID = 0
	if st.Sort == 0 {
		st.Sort = int(s.nextStackSort())
	}
	if err := s.DB.Create(&st).Error; err != nil {
		writeError(w, http.StatusBadRequest, "could not create stack (slug in use?)")
		return
	}
	writeJSON(w, http.StatusCreated, st)
}

func (s *Server) updateStack(w http.ResponseWriter, r *http.Request) {
	var existing models.Stack
	if err := s.DB.Where("lower(slug) = ?", strings.ToLower(chi.URLParam(r, "slug"))).First(&existing).Error; err != nil {
		writeError(w, http.StatusNotFound, "no such stack")
		return
	}
	// Patch — only set fields the admin actually sends. Decoding into the
	// existing model would zero the omitted ones.
	var patch struct {
		Name          *string `json:"name"`
		Tagline       *string `json:"tagline"`
		Description   *string `json:"description"`
		BoxesLine     *string `json:"boxesLine"`
		CrowdLine     *string `json:"crowdLine"`
		FootprintLine *string `json:"footprintLine"`
		PowerLine     *string `json:"powerLine"`
		LoadInHours   *string `json:"loadInHours"`
		Lifters       *string `json:"lifters"`
		Vehicle       *string `json:"vehicle"`
		NeedsLine     *string `json:"needsLine"`
		Highlight     *bool   `json:"highlight"`
		Sort          *int    `json:"sort"`
	}
	if err := json.NewDecoder(r.Body).Decode(&patch); err != nil {
		writeError(w, http.StatusBadRequest, "bad request")
		return
	}
	if patch.Name != nil {
		existing.Name = *patch.Name
	}
	if patch.Tagline != nil {
		existing.Tagline = *patch.Tagline
	}
	if patch.Description != nil {
		existing.Description = *patch.Description
	}
	if patch.BoxesLine != nil {
		existing.BoxesLine = *patch.BoxesLine
	}
	if patch.CrowdLine != nil {
		existing.CrowdLine = *patch.CrowdLine
	}
	if patch.FootprintLine != nil {
		existing.FootprintLine = *patch.FootprintLine
	}
	if patch.PowerLine != nil {
		existing.PowerLine = *patch.PowerLine
	}
	if patch.LoadInHours != nil {
		existing.LoadInHours = *patch.LoadInHours
	}
	if patch.Lifters != nil {
		existing.Lifters = *patch.Lifters
	}
	if patch.Vehicle != nil {
		existing.Vehicle = *patch.Vehicle
	}
	if patch.NeedsLine != nil {
		existing.NeedsLine = *patch.NeedsLine
	}
	if patch.Highlight != nil {
		existing.Highlight = *patch.Highlight
	}
	if patch.Sort != nil {
		existing.Sort = *patch.Sort
	}
	if err := s.DB.Save(&existing).Error; err != nil {
		writeError(w, http.StatusInternalServerError, "db error")
		return
	}
	writeJSON(w, http.StatusOK, existing)
}

func (s *Server) deleteStack(w http.ResponseWriter, r *http.Request) {
	slug := strings.ToLower(chi.URLParam(r, "slug"))
	res := s.DB.Where("lower(slug) = ?", slug).Delete(&models.Stack{})
	if res.Error != nil {
		writeError(w, http.StatusInternalServerError, "db error")
		return
	}
	if res.RowsAffected == 0 {
		writeError(w, http.StatusNotFound, "no such stack")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

// nextStackSort returns max(sort)+1, or 1 if empty.
func (s *Server) nextStackSort() int64 {
	var max int64
	s.DB.Model(&models.Stack{}).Select("coalesce(max(sort),0)").Scan(&max)
	return max + 1
}

// keep gorm import alive — used by the seed.
var _ = gorm.ErrRecordNotFound
var _ = strconv.Itoa
