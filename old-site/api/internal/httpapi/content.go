// Site content — a tiny key/value store for short page copy that the admin
// wants to edit without a redeploy (rig totals, FAQ lead-time, ear-care
// limits, terms phrases). GET /api/v1/content is public; writes sit behind
// the admin guard.
package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"

	"rodentacoustics/api/internal/models"
)

// listContent returns the whole content map. The response shape mirrors a
// flat `{ "key1": <value>, ... }` object so callers can do
// `content.home.kw ?? '8'`. Values are emitted as raw JSON so primitive
// types (numbers, booleans, strings) survive the round-trip with their
// original type — the admin editor doesn't need to know about quoting.
func (s *Server) listContent(w http.ResponseWriter, _ *http.Request) {
	var rows []models.SiteContent
	if err := s.DB.Find(&rows).Error; err != nil {
		writeError(w, http.StatusInternalServerError, "db error")
		return
	}
	// Build a flat object manually so each value is inserted as raw JSON.
	var buf bytes.Buffer
	buf.WriteByte('{')
	for i, r := range rows {
		if i > 0 {
			buf.WriteByte(',')
		}
		keyJSON, _ := json.Marshal(r.Key)
		buf.Write(keyJSON)
		buf.WriteByte(':')
		if strings.TrimSpace(r.Value) == "" {
			buf.WriteString(`""`)
		} else {
			buf.WriteString(r.Value)
		}
	}
	buf.WriteByte('}')
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(buf.Bytes())
}

// upsertContent writes a single key. The body is `{ "value": <anything> }`.
// `value` may be a string, number, bool, array, or object — whatever the
// site needs for that key. We store the raw JSON text verbatim so the
// round-trip back to clients preserves the original type. Keys are
// case-sensitive (the convention is dotted lower-case — see AGENTS.md).
func (s *Server) upsertContent(w http.ResponseWriter, r *http.Request) {
	key := strings.TrimSpace(chi.URLParam(r, "key"))
	if key == "" {
		writeError(w, http.StatusBadRequest, "key required")
		return
	}
	var body struct {
		Value json.RawMessage `json:"value"`
	}
	if !decode(w, r, &body) {
		return
	}
	if len(body.Value) == 0 {
		writeError(w, http.StatusBadRequest, "value required")
		return
	}
	row := models.SiteContent{Key: key, Value: string(body.Value)}
	if err := s.DB.Save(&row).Error; err != nil {
		writeError(w, http.StatusInternalServerError, "db error")
		return
	}
	// Echo back in the same shape the public endpoint uses.
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"key":` + jsonQuote(key) + `,"value":` + string(body.Value) + `}`))
}

// jsonQuote is a tiny helper to avoid pulling in fmt for a single use.
func jsonQuote(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}

// deleteContent removes a key (admin only). Missing key is a no-op 200.
func (s *Server) deleteContent(w http.ResponseWriter, r *http.Request) {
	key := strings.ToLower(strings.TrimSpace(chi.URLParam(r, "key")))
	if key == "" {
		writeError(w, http.StatusBadRequest, "key required")
		return
	}
	if err := s.DB.Where("key = ?", key).Delete(&models.SiteContent{}).Error; err != nil {
		writeError(w, http.StatusInternalServerError, "db error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}
