// FAQ — typed Q&A rows for the public /faq page. The admin can add,
// edit, delete and reorder rows; the public endpoint returns the list
// sorted by `sort` ascending (so the first one is "open" by default).
package httpapi

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"

	"rodentacoustics/api/internal/models"
)

func (s *Server) listFaq(w http.ResponseWriter, _ *http.Request) {
	var rows []models.FaqItem
	if err := s.DB.Order("sort, id").Find(&rows).Error; err != nil {
		writeError(w, http.StatusInternalServerError, "db error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": rows})
}

func (s *Server) createFaq(w http.ResponseWriter, r *http.Request) {
	var in models.FaqItem
	if !decode(w, r, &in) {
		return
	}
	in.Question = trimTo(in.Question, 256)
	if in.Question == "" {
		writeError(w, http.StatusBadRequest, "question is required")
		return
	}
	in.ID = 0
	if in.Sort == 0 {
		var max int64
		s.DB.Model(&models.FaqItem{}).Select("coalesce(max(sort),0)").Scan(&max)
		in.Sort = int(max) + 1
	}
	if err := s.DB.Create(&in).Error; err != nil {
		writeError(w, http.StatusInternalServerError, "create failed")
		return
	}
	writeJSON(w, http.StatusCreated, in)
}

func (s *Server) updateFaq(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var existing models.FaqItem
	if err := s.DB.First(&existing, id).Error; err != nil {
		writeError(w, http.StatusNotFound, "no such item")
		return
	}
	var patch struct {
		Question *string `json:"question"`
		Answer   *string `json:"answer"`
		Open     *bool   `json:"open"`
		Sort     *int    `json:"sort"`
	}
	if err := json.NewDecoder(r.Body).Decode(&patch); err != nil {
		writeError(w, http.StatusBadRequest, "bad request")
		return
	}
	if patch.Question != nil {
		existing.Question = trimTo(*patch.Question, 256)
	}
	if patch.Answer != nil {
		existing.Answer = *patch.Answer
	}
	if patch.Open != nil {
		existing.Open = *patch.Open
	}
	if patch.Sort != nil {
		existing.Sort = *patch.Sort
	}
	if err := s.DB.Save(&existing).Error; err != nil {
		writeError(w, http.StatusInternalServerError, "save failed")
		return
	}
	writeJSON(w, http.StatusOK, existing)
}

func (s *Server) deleteFaq(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	res := s.DB.Delete(&models.FaqItem{}, id)
	if res.Error != nil {
		writeError(w, http.StatusInternalServerError, "db error")
		return
	}
	if res.RowsAffected == 0 {
		writeError(w, http.StatusNotFound, "no such item")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

func trimTo(s string, n int) string {
	s = trim(s)
	if len(s) > n {
		return s[:n]
	}
	return s
}

func trim(s string) string {
	for len(s) > 0 && (s[0] == ' ' || s[0] == '\n' || s[0] == '\t' || s[0] == '\r') {
		s = s[1:]
	}
	for len(s) > 0 {
		c := s[len(s)-1]
		if c != ' ' && c != '\n' && c != '\t' && c != '\r' {
			break
		}
		s = s[:len(s)-1]
	}
	return s
}
