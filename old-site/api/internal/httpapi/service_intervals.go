// Service intervals — typed rows for the public /service page "what we
// service and how often" table. Order is by `sort` ascending.
package httpapi

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"

	"rodentacoustics/api/internal/models"
)

func (s *Server) listServiceIntervals(w http.ResponseWriter, _ *http.Request) {
	var rows []models.ServiceInterval
	if err := s.DB.Order("sort, id").Find(&rows).Error; err != nil {
		writeError(w, http.StatusInternalServerError, "db error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"intervals": rows})
}

func (s *Server) createServiceInterval(w http.ResponseWriter, r *http.Request) {
	var in models.ServiceInterval
	if !decode(w, r, &in) {
		return
	}
	if in.What == "" {
		writeError(w, http.StatusBadRequest, "what is required")
		return
	}
	in.ID = 0
	if in.Sort == 0 {
		var max int64
		s.DB.Model(&models.ServiceInterval{}).Select("coalesce(max(sort),0)").Scan(&max)
		in.Sort = int(max) + 1
	}
	if err := s.DB.Create(&in).Error; err != nil {
		writeError(w, http.StatusBadRequest, "could not create interval")
		return
	}
	writeJSON(w, http.StatusCreated, in)
}

func (s *Server) updateServiceInterval(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var existing models.ServiceInterval
	if err := s.DB.First(&existing, id).Error; err != nil {
		writeError(w, http.StatusNotFound, "no such interval")
		return
	}
	var patch struct {
		What       *string `json:"what"`
		EveryHours *string `json:"everyHours"`
		Sort       *int    `json:"sort"`
	}
	if err := json.NewDecoder(r.Body).Decode(&patch); err != nil {
		writeError(w, http.StatusBadRequest, "bad request")
		return
	}
	if patch.What != nil {
		existing.What = *patch.What
	}
	if patch.EveryHours != nil {
		existing.EveryHours = *patch.EveryHours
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

func (s *Server) deleteServiceInterval(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	res := s.DB.Delete(&models.ServiceInterval{}, id)
	if res.Error != nil {
		writeError(w, http.StatusInternalServerError, "db error")
		return
	}
	if res.RowsAffected == 0 {
		writeError(w, http.StatusNotFound, "no such interval")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}
