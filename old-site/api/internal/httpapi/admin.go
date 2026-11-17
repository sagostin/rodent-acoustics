// Admin CRUD handlers. Everything in this file sits behind RequireAdmin.
// Rows are addressed by their natural keys where they exist (boxId, model
// slug, SVC-###, LOG slug) and by id elsewhere (ledger entries, fund goals,
// bookings).
package httpapi

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"

	"rodentacoustics/api/internal/models"
	"rodentacoustics/api/internal/printgen"
	"rodentacoustics/api/internal/serial"
)

// siteOrigin is where public box URLs live; used for QR plate payloads.
const siteOrigin = "https://rodentacoustics.ca"

// ---- helpers ----

// nextProductionNo returns the next rig-wide production № (never reused).
func nextProductionNo(db *gorm.DB) (int, error) {
	var max int
	err := db.Model(&models.Unit{}).Select("coalesce(max(production_no),0)").Scan(&max).Error
	return max + 1, err
}

// nextNumber mints the next SVC-### / LOG/### style number.
func nextNumber(db *gorm.DB, model any, prefix string) (string, error) {
	var last string
	err := db.Model(model).Order("number desc").Limit(1).Pluck("number", &last).Error
	if err != nil {
		return "", err
	}
	n := 0
	if last != "" {
		n, _ = strconv.Atoi(strings.TrimPrefix(last, prefix))
	}
	return prefix + pad3(n+1), nil
}

func pad3(n int) string {
	s := strconv.Itoa(n)
	for len(s) < 3 {
		s = "0" + s
	}
	return s
}

func findModelBySlug(db *gorm.DB, slug string) (*models.Model, error) {
	var m models.Model
	if err := db.Where("lower(slug) = ?", strings.ToLower(slug)).First(&m).Error; err != nil {
		return nil, err
	}
	return &m, nil
}

// decode reads a JSON body; on failure it writes the error and returns false.
func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		writeError(w, http.StatusBadRequest, "bad request")
		return false
	}
	return true
}

func twoDigitYear(t time.Time) int { return t.Year() % 100 }

// ---- units ----

// mintSerial previews the next serial for a model without creating anything.
func (s *Server) mintSerial(w http.ResponseWriter, r *http.Request) {
	var body struct {
		ModelSlug string `json:"modelSlug"`
		Year      *int   `json:"year"` // two-digit; default current
	}
	if !decode(w, r, &body) {
		return
	}
	m, err := findModelBySlug(s.DB, body.ModelSlug)
	if err != nil {
		writeError(w, http.StatusNotFound, "no such model")
		return
	}
	if m.Kind != "" && m.Kind != "speaker" {
		writeError(w, http.StatusBadRequest, "only speaker models mint serials")
		return
	}
	year := twoDigitYear(time.Now())
	if body.Year != nil {
		year = *body.Year
	}
	n, err := nextProductionNo(s.DB)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "db error")
		return
	}
	ser, err := serial.Mint(m.Series, strings.ToUpper(m.Slug), n, year)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"serial": ser, "productionNo": n, "serviceYear": year,
	})
}

func (s *Server) createUnit(w http.ResponseWriter, r *http.Request) {
	var body struct {
		BoxID     string  `json:"boxId"`
		ModelSlug string  `json:"modelSlug"`
		Rev       string  `json:"rev"`
		Status    string  `json:"status"`
		HoursRun  float64 `json:"hoursRun"`
		Year      *int    `json:"year"`
	}
	if !decode(w, r, &body) {
		return
	}
	body.BoxID = strings.TrimSpace(body.BoxID)
	if body.BoxID == "" {
		writeError(w, http.StatusBadRequest, "boxId is required")
		return
	}
	m, err := findModelBySlug(s.DB, body.ModelSlug)
	if err != nil {
		writeError(w, http.StatusNotFound, "no such model")
		return
	}
	if m.Kind != "" && m.Kind != "speaker" {
		writeError(w, http.StatusBadRequest, "only speaker models get units — gear has no box IDs, serials or plates")
		return
	}
	year := twoDigitYear(time.Now())
	if body.Year != nil {
		year = *body.Year
	}
	n, err := nextProductionNo(s.DB)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "db error")
		return
	}
	ser, err := serial.Mint(m.Series, strings.ToUpper(m.Slug), n, year)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if body.Status == "" {
		body.Status = "in_service"
	}
	u := models.Unit{
		BoxID: body.BoxID, Serial: ser, ModelID: m.ID, ProductionNo: n,
		ServiceYear: year, Rev: body.Rev, Status: body.Status, HoursRun: body.HoursRun,
		Measurements: []byte(`{}`), Specs: []byte(`{}`),
	}
	if err := s.DB.Create(&u).Error; err != nil {
		writeError(w, http.StatusConflict, "could not create unit (boxId taken?)")
		return
	}
	u.Model = *m
	writeJSON(w, http.StatusCreated, u)
}

func (s *Server) updateUnit(w http.ResponseWriter, r *http.Request) {
	var u models.Unit
	if err := s.DB.Where("lower(box_id) = ?", strings.ToLower(chi.URLParam(r, "boxID"))).First(&u).Error; err != nil {
		writeError(w, http.StatusNotFound, "no such box")
		return
	}
	var body struct {
		Rev          *string  `json:"rev"`
		Status       *string  `json:"status"`
		HoursRun     *float64 `json:"hoursRun"`
		Measurements *string  `json:"measurements"` // raw JSON
		Specs        *string  `json:"specs"`        // raw JSON
	}
	if !decode(w, r, &body) {
		return
	}
	updates := map[string]any{}
	if body.Rev != nil {
		updates["rev"] = *body.Rev
	}
	if body.Status != nil {
		updates["status"] = *body.Status
	}
	if body.HoursRun != nil {
		updates["hours_run"] = *body.HoursRun
	}
	if body.Measurements != nil {
		if !json.Valid([]byte(*body.Measurements)) {
			writeError(w, http.StatusBadRequest, "measurements must be valid JSON")
			return
		}
		updates["measurements"] = []byte(*body.Measurements)
	}
	if body.Specs != nil {
		if !json.Valid([]byte(*body.Specs)) {
			writeError(w, http.StatusBadRequest, "specs must be valid JSON")
			return
		}
		updates["specs"] = []byte(*body.Specs)
	}
	if len(updates) > 0 {
		if err := s.DB.Model(&u).Updates(updates).Error; err != nil {
			writeError(w, http.StatusInternalServerError, "db error")
			return
		}
	}
	s.DB.Preload("Model").First(&u, u.ID)
	writeJSON(w, http.StatusOK, u)
}

func (s *Server) deleteUnit(w http.ResponseWriter, r *http.Request) {
	var u models.Unit
	if err := s.DB.Where("lower(box_id) = ?", strings.ToLower(chi.URLParam(r, "boxID"))).First(&u).Error; err != nil {
		writeError(w, http.StatusNotFound, "no such box")
		return
	}
	// Don't orphan ledger/service history — refuse while referenced.
	var svcRefs, ledgerRefs int64
	s.DB.Model(&models.ServiceEntry{}).Where("unit_id = ?", u.ID).Count(&svcRefs)
	s.DB.Model(&models.LedgerEntry{}).Where("unit_id = ?", u.ID).Count(&ledgerRefs)
	if svcRefs+ledgerRefs > 0 {
		writeError(w, http.StatusConflict, "unit has service/ledger history; retire it instead")
		return
	}
	if err := s.DB.Delete(&u).Error; err != nil {
		writeError(w, http.StatusInternalServerError, "db error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

// unitQR serves a 60×60mm QR plate for the box's frozen public URL.
// Kept as an alias for /plate-qr.svg so the existing AdminUnits link still
// works; new code should use the explicit plate-* endpoints.
func (s *Server) unitQR(w http.ResponseWriter, r *http.Request) {
	s.unitPlateQR(w, r)
}

func (s *Server) unitPlateQR(w http.ResponseWriter, r *http.Request) {
	b, ok := s.loadBoxPlate(w, r)
	if !ok {
		return
	}
	svg, err := printgen.QRPlateSVG(b)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "qr error")
		return
	}
	writePlateSVG(w, b.BoxID+"-qr.svg", svg)
}

func (s *Server) unitPlateQRInverted(w http.ResponseWriter, r *http.Request) {
	b, ok := s.loadBoxPlate(w, r)
	if !ok {
		return
	}
	svg, err := printgen.QRPlateInvertedSVG(b)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "qr error")
		return
	}
	writePlateSVG(w, b.BoxID+"-qr-inverted.svg", svg)
}

func (s *Server) unitPlateSpec(w http.ResponseWriter, r *http.Request) {
	b, ok := s.loadBoxPlate(w, r)
	if !ok {
		return
	}
	writePlateSVG(w, b.BoxID+"-spec.svg", printgen.SpecPlateSVG(b))
}

func (s *Server) unitStencil(w http.ResponseWriter, r *http.Request) {
	b, ok := s.loadBoxPlate(w, r)
	if !ok {
		return
	}
	svg, err := printgen.BoxStencilSVG(b)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writePlateSVG(w, b.BoxID+"-stencil.svg", svg)
}

// loadBoxPlate fetches the unit and preloads the model so the plate
// generator has everything it needs.
func (s *Server) loadBoxPlate(w http.ResponseWriter, r *http.Request) (printgen.Box, bool) {
	boxID := chi.URLParam(r, "boxID")
	var u models.Unit
	if err := s.DB.Preload("Model").Where("lower(box_id) = ?", strings.ToLower(boxID)).First(&u).Error; err != nil {
		writeError(w, http.StatusNotFound, "no such box")
		return printgen.Box{}, false
	}
	return printgen.Box{
		BoxID:     u.BoxID,
		Serial:    u.Serial,
		ModelSlug: u.Model.Slug,
		ModelName: u.Model.Name,
		Rev:       u.Rev,
	}, true
}

func writePlateSVG(w http.ResponseWriter, filename, body string) {
	w.Header().Set("Content-Type", "image/svg+xml")
	w.Header().Set("Content-Disposition", `attachment; filename="`+filename+`"`)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(body))
}

// qrSVG used to render the bare QR bitmap here; the renderer now lives in
// the printgen package so plates can share the same code path.

// modelKinds is the closed set of gear categories. Kind drives which
// public layout a model page renders and whether it can mint serials.
var modelKinds = map[string]bool{
	"speaker": true, "amp": true, "mixer": true, "mic": true, "other": true,
}

// modelStatuses is the closed set of lifecycle states. The home page
// groups visible models by status; retired models keep their pages but
// drop out of THE RIG and the footer.
var modelStatuses = map[string]bool{
	"in_service": true, "in_the_burrow": true, "coming_soon": true, "retired": true,
}

// modelSeries is the closed set of catalog series: A = clone boxes,
// B = burrow-built, M = bought-in monitor rig. The letter lands in minted
// serials (RA-<series><MODEL>-…), so it stays one uppercase character.
var modelSeries = map[string]bool{"A": true, "B": true, "M": true}

func (s *Server) createModel(w http.ResponseWriter, r *http.Request) {
	var m models.Model
	if !decode(w, r, &m) {
		return
	}
	m.Slug = strings.ToLower(strings.TrimSpace(m.Slug))
	if m.Slug == "" || m.Name == "" || !modelSeries[m.Series] {
		writeError(w, http.StatusBadRequest, "slug, name and series (A|B|M) are required")
		return
	}
	if m.Kind == "" {
		m.Kind = "speaker"
	}
	if !modelKinds[m.Kind] {
		writeError(w, http.StatusBadRequest, "kind must be speaker|amp|mixer|mic|other")
		return
	}
	m.ID = 0
	m.Units = nil
	if m.Specs == nil {
		m.Specs = []byte(`{}`)
	}
	if m.Status == "" {
		m.Status = "in_the_burrow"
	}
	if !modelStatuses[m.Status] {
		writeError(w, http.StatusBadRequest, "status must be in_service|in_the_burrow|coming_soon|retired")
		return
	}
	if m.HeroSvg == "" {
		m.HeroSvg = "tall"
	}
	if err := s.DB.Create(&m).Error; err != nil {
		writeError(w, http.StatusConflict, "could not create model (slug taken?)")
		return
	}
	writeJSON(w, http.StatusCreated, m)
}

func (s *Server) updateModel(w http.ResponseWriter, r *http.Request) {
	m, err := findModelBySlug(s.DB, chi.URLParam(r, "slug"))
	if err != nil {
		writeError(w, http.StatusNotFound, "no such model")
		return
	}
	var body struct {
		Name         *string `json:"name"`
		Kind         *string `json:"kind"`
		Manufacturer *string `json:"manufacturer"`
		Tagline      *string `json:"tagline"`
		Description  *string `json:"description"`
		Status       *string `json:"status"`
		HeroSvg      *string `json:"heroSvg"`
		Sort         *int    `json:"sort"`
		ShowInRig    *bool   `json:"showInRig"`
		Specs        *string `json:"specs"`      // raw JSON
		BuildSteps   *string `json:"buildSteps"` // raw JSON array
	}
	if !decode(w, r, &body) {
		return
	}
	updates := map[string]any{}
	if body.Name != nil {
		updates["name"] = *body.Name
	}
	if body.Kind != nil {
		if !modelKinds[*body.Kind] {
			writeError(w, http.StatusBadRequest, "kind must be speaker|amp|mixer|mic|other")
			return
		}
		updates["kind"] = *body.Kind
	}
	if body.Manufacturer != nil {
		updates["manufacturer"] = *body.Manufacturer
	}
	if body.Tagline != nil {
		updates["tagline"] = *body.Tagline
	}
	if body.Description != nil {
		updates["description"] = *body.Description
	}
	if body.Status != nil {
		if !modelStatuses[*body.Status] {
			writeError(w, http.StatusBadRequest, "status must be in_service|in_the_burrow|coming_soon|retired")
			return
		}
		updates["status"] = *body.Status
	}
	if body.HeroSvg != nil {
		if *body.HeroSvg != "wide" && *body.HeroSvg != "tall" {
			writeError(w, http.StatusBadRequest, "heroSvg must be wide|tall")
			return
		}
		updates["hero_svg"] = *body.HeroSvg
	}
	if body.Sort != nil {
		updates["sort"] = *body.Sort
	}
	if body.ShowInRig != nil {
		updates["show_in_rig"] = *body.ShowInRig
	}
	if body.Specs != nil {
		if !json.Valid([]byte(*body.Specs)) {
			writeError(w, http.StatusBadRequest, "specs must be valid JSON")
			return
		}
		updates["specs"] = []byte(*body.Specs)
	}
	if body.BuildSteps != nil {
		var arr []string
		if err := json.Unmarshal([]byte(*body.BuildSteps), &arr); err != nil {
			writeError(w, http.StatusBadRequest, "buildSteps must be a JSON array of strings")
			return
		}
		updates["build_steps"] = []byte(*body.BuildSteps)
	}
	if len(updates) > 0 {
		if err := s.DB.Model(m).Updates(updates).Error; err != nil {
			writeError(w, http.StatusInternalServerError, "db error")
			return
		}
	}
	s.DB.First(m, m.ID)
	writeJSON(w, http.StatusOK, m)
}

func (s *Server) deleteModel(w http.ResponseWriter, r *http.Request) {
	m, err := findModelBySlug(s.DB, chi.URLParam(r, "slug"))
	if err != nil {
		writeError(w, http.StatusNotFound, "no such model")
		return
	}
	var units int64
	s.DB.Model(&models.Unit{}).Where("model_id = ?", m.ID).Count(&units)
	if units > 0 {
		writeError(w, http.StatusConflict, "model has units")
		return
	}
	if err := s.DB.Delete(m).Error; err != nil {
		writeError(w, http.StatusInternalServerError, "db error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

// ---- print sheets ----

// allPlatesSheet emits every unit's QR + spec plate laid out in a
// 2-up grid. The output is a single SVG ready to send to the printer.
func (s *Server) allPlatesSheet(w http.ResponseWriter, _ *http.Request) {
	var units []models.Unit
	if err := s.DB.Preload("Model").Order("box_id").Find(&units).Error; err != nil {
		writeError(w, http.StatusInternalServerError, "db error")
		return
	}
	if len(units) == 0 {
		writeError(w, http.StatusNotFound, "no units")
		return
	}
	// Two units per row, plates side-by-side: [QR 60 | spec 120] per unit.
	const cellW = 190.0
	const cellH = 70.0
	const margin = 8.0
	cols := 2
	rows := (len(units) + cols - 1) / cols
	cw := margin + float64(cols)*(cellW+margin)
	ch := margin + float64(rows)*(cellH+margin)
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>
<svg xmlns="http://www.w3.org/2000/svg" width="`)
	b.WriteString(strconv.FormatFloat(cw, 'f', 1, 64))
	b.WriteString(`mm" height="`)
	b.WriteString(strconv.FormatFloat(ch, 'f', 1, 64))
	b.WriteString(`mm" viewBox="0 0 `)
	b.WriteString(strconv.FormatFloat(cw, 'f', 1, 64))
	b.WriteByte(' ')
	b.WriteString(strconv.FormatFloat(ch, 'f', 1, 64))
	b.WriteString(`">
<title>All plates</title>
`)
	for i, u := range units {
		row := i / cols
		col := i % cols
		x := margin + float64(col)*(cellW+margin)
		y := margin + float64(row)*(cellH+margin)
		// QR plate at left, 60×60 within a 60×70 cell.
		qr, err := printgen.QRPlateSVG(boxForPlate(u))
		if err != nil {
			continue
		}
		b.WriteString(`<g transform="translate(`)
		b.WriteString(strconv.FormatFloat(x, 'f', 1, 64))
		b.WriteByte(',')
		b.WriteString(strconv.FormatFloat(y, 'f', 1, 64))
		b.WriteString(`)">`)
		b.WriteString(stripSVGEnvelope(qr))
		b.WriteString(`</g>
`)
		// Spec plate at right.
		spec := printgen.SpecPlateSVG(boxForPlate(u))
		b.WriteString(`<g transform="translate(`)
		b.WriteString(strconv.FormatFloat(x+60+10, 'f', 1, 64))
		b.WriteByte(',')
		b.WriteString(strconv.FormatFloat(y, 'f', 1, 64))
		b.WriteString(`)">`)
		b.WriteString(stripSVGEnvelope(spec))
		b.WriteString(`</g>
`)
	}
	b.WriteString(`</svg>`)
	w.Header().Set("Content-Type", "image/svg+xml")
	w.Header().Set("Content-Disposition", `attachment; filename="all-plates-sheet.svg"`)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(b.String()))
}

func boxForPlate(u models.Unit) printgen.Box {
	return printgen.Box{
		BoxID:     u.BoxID,
		Serial:    u.Serial,
		ModelSlug: u.Model.Slug,
		ModelName: u.Model.Name,
		Rev:       u.Rev,
	}
}

// stripSVGEnvelope removes the <?xml>, <svg ...> and </svg> wrappers from
// a plate so it can be embedded inside a larger <svg> via <g transform>.
// Cut paths keep their own coordinates (each plate uses local 0..60/120).
func stripSVGEnvelope(svg string) string {
	out := svg
	if i := strings.Index(out, "?>"); i >= 0 {
		out = out[i+2:]
	}
	for {
		i := strings.Index(out, "<svg")
		if i < 0 {
			break
		}
		j := strings.Index(out[i:], ">")
		if j < 0 {
			break
		}
		out = out[:i] + out[i+j+1:]
		break
	}
	out = strings.ReplaceAll(out, "</svg>", "")
	return strings.TrimSpace(out)
}

// ---- service entries ----

func (s *Server) createServiceEntry(w http.ResponseWriter, r *http.Request) {
	var body struct {
		UnitBoxID  string  `json:"unitBoxId"` // optional
		AtHours    float64 `json:"atHours"`
		Symptom    string  `json:"symptom"`
		Fix        string  `json:"fix"`
		ReMeasured bool    `json:"reMeasured"`
		Date       string  `json:"date"` // YYYY-MM-DD
	}
	if !decode(w, r, &body) {
		return
	}
	if strings.TrimSpace(body.Symptom) == "" || body.Date == "" {
		writeError(w, http.StatusBadRequest, "symptom and date are required")
		return
	}
	if _, err := time.Parse("2006-01-02", body.Date); err != nil {
		writeError(w, http.StatusBadRequest, "date must be YYYY-MM-DD")
		return
	}
	var unitID *uint
	if body.UnitBoxID != "" {
		var u models.Unit
		if err := s.DB.Where("lower(box_id) = ?", strings.ToLower(body.UnitBoxID)).First(&u).Error; err != nil {
			writeError(w, http.StatusNotFound, "no such box")
			return
		}
		unitID = &u.ID
	}
	number, err := nextNumber(s.DB, &models.ServiceEntry{}, "SVC-")
	if err != nil {
		writeError(w, http.StatusInternalServerError, "db error")
		return
	}
	e := models.ServiceEntry{
		Number: number, UnitID: unitID, AtHours: body.AtHours,
		Symptom: body.Symptom, Fix: body.Fix, ReMeasured: body.ReMeasured, Date: body.Date,
	}
	if err := s.DB.Create(&e).Error; err != nil {
		writeError(w, http.StatusInternalServerError, "db error")
		return
	}
	s.DB.Preload("Unit").First(&e, e.ID)
	writeJSON(w, http.StatusCreated, e)
}

func (s *Server) updateServiceEntry(w http.ResponseWriter, r *http.Request) {
	var e models.ServiceEntry
	if err := s.DB.Where("number = ?", chi.URLParam(r, "number")).First(&e).Error; err != nil {
		writeError(w, http.StatusNotFound, "no such entry")
		return
	}
	var body struct {
		UnitBoxID  *string  `json:"unitBoxId"` // "" clears the link
		AtHours    *float64 `json:"atHours"`
		Symptom    *string  `json:"symptom"`
		Fix        *string  `json:"fix"`
		ReMeasured *bool    `json:"reMeasured"`
		Date       *string  `json:"date"`
	}
	if !decode(w, r, &body) {
		return
	}
	updates := map[string]any{}
	if body.UnitBoxID != nil {
		if *body.UnitBoxID == "" {
			updates["unit_id"] = nil
		} else {
			var u models.Unit
			if err := s.DB.Where("lower(box_id) = ?", strings.ToLower(*body.UnitBoxID)).First(&u).Error; err != nil {
				writeError(w, http.StatusNotFound, "no such box")
				return
			}
			updates["unit_id"] = u.ID
		}
	}
	if body.AtHours != nil {
		updates["at_hours"] = *body.AtHours
	}
	if body.Symptom != nil {
		updates["symptom"] = *body.Symptom
	}
	if body.Fix != nil {
		updates["fix"] = *body.Fix
	}
	if body.ReMeasured != nil {
		updates["re_measured"] = *body.ReMeasured
	}
	if body.Date != nil {
		if _, err := time.Parse("2006-01-02", *body.Date); err != nil {
			writeError(w, http.StatusBadRequest, "date must be YYYY-MM-DD")
			return
		}
		updates["date"] = *body.Date
	}
	if len(updates) > 0 {
		if err := s.DB.Model(&e).Updates(updates).Error; err != nil {
			writeError(w, http.StatusInternalServerError, "db error")
			return
		}
	}
	s.DB.Preload("Unit").First(&e, e.ID)
	writeJSON(w, http.StatusOK, e)
}

func (s *Server) deleteServiceEntry(w http.ResponseWriter, r *http.Request) {
	var e models.ServiceEntry
	if err := s.DB.Where("number = ?", chi.URLParam(r, "number")).First(&e).Error; err != nil {
		writeError(w, http.StatusNotFound, "no such entry")
		return
	}
	// Ledger entries referencing this repair keep their history but lose the link.
	s.DB.Model(&models.LedgerEntry{}).Where("service_entry_id = ?", e.ID).Update("service_entry_id", nil)
	if err := s.DB.Delete(&e).Error; err != nil {
		writeError(w, http.StatusInternalServerError, "db error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

// ---- ledger entries ----

func (s *Server) createLedgerEntry(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Month         string `json:"month"` // "2026-03"
		Description   string `json:"description"`
		ForLabel      string `json:"forLabel"`
		UnitBoxID     string `json:"unitBoxId"`     // optional
		ServiceNumber string `json:"serviceNumber"` // optional SVC-###
		CostCents     int    `json:"costCents"`
	}
	if !decode(w, r, &body) {
		return
	}
	if strings.TrimSpace(body.Description) == "" || body.Month == "" {
		writeError(w, http.StatusBadRequest, "month and description are required")
		return
	}
	e := models.LedgerEntry{
		Month: body.Month, Description: body.Description,
		ForLabel: body.ForLabel, CostCents: body.CostCents,
	}
	if body.UnitBoxID != "" {
		var u models.Unit
		if err := s.DB.Where("lower(box_id) = ?", strings.ToLower(body.UnitBoxID)).First(&u).Error; err != nil {
			writeError(w, http.StatusNotFound, "no such box")
			return
		}
		e.UnitID = &u.ID
	}
	if body.ServiceNumber != "" {
		var se models.ServiceEntry
		if err := s.DB.Where("number = ?", body.ServiceNumber).First(&se).Error; err != nil {
			writeError(w, http.StatusNotFound, "no such service entry")
			return
		}
		e.ServiceEntryID = &se.ID
	}
	if err := s.DB.Create(&e).Error; err != nil {
		writeError(w, http.StatusInternalServerError, "db error")
		return
	}
	s.DB.Preload("Unit").Preload("ServiceEntry").First(&e, e.ID)
	writeJSON(w, http.StatusCreated, e)
}

func (s *Server) updateLedgerEntry(w http.ResponseWriter, r *http.Request) {
	var e models.LedgerEntry
	if err := s.DB.First(&e, chi.URLParam(r, "id")).Error; err != nil {
		writeError(w, http.StatusNotFound, "no such entry")
		return
	}
	var body struct {
		Month         *string `json:"month"`
		Description   *string `json:"description"`
		ForLabel      *string `json:"forLabel"`
		UnitBoxID     *string `json:"unitBoxId"`
		ServiceNumber *string `json:"serviceNumber"`
		CostCents     *int    `json:"costCents"`
	}
	if !decode(w, r, &body) {
		return
	}
	updates := map[string]any{}
	if body.Month != nil {
		updates["month"] = *body.Month
	}
	if body.Description != nil {
		updates["description"] = *body.Description
	}
	if body.ForLabel != nil {
		updates["for_label"] = *body.ForLabel
	}
	if body.CostCents != nil {
		updates["cost_cents"] = *body.CostCents
	}
	if body.UnitBoxID != nil {
		if *body.UnitBoxID == "" {
			updates["unit_id"] = nil
		} else {
			var u models.Unit
			if err := s.DB.Where("lower(box_id) = ?", strings.ToLower(*body.UnitBoxID)).First(&u).Error; err != nil {
				writeError(w, http.StatusNotFound, "no such box")
				return
			}
			updates["unit_id"] = u.ID
		}
	}
	if body.ServiceNumber != nil {
		if *body.ServiceNumber == "" {
			updates["service_entry_id"] = nil
		} else {
			var se models.ServiceEntry
			if err := s.DB.Where("number = ?", *body.ServiceNumber).First(&se).Error; err != nil {
				writeError(w, http.StatusNotFound, "no such service entry")
				return
			}
			updates["service_entry_id"] = se.ID
		}
	}
	if len(updates) > 0 {
		if err := s.DB.Model(&e).Updates(updates).Error; err != nil {
			writeError(w, http.StatusInternalServerError, "db error")
			return
		}
	}
	s.DB.Preload("Unit").Preload("ServiceEntry").First(&e, e.ID)
	writeJSON(w, http.StatusOK, e)
}

func (s *Server) deleteLedgerEntry(w http.ResponseWriter, r *http.Request) {
	var e models.LedgerEntry
	if err := s.DB.First(&e, chi.URLParam(r, "id")).Error; err != nil {
		writeError(w, http.StatusNotFound, "no such entry")
		return
	}
	if err := s.DB.Delete(&e).Error; err != nil {
		writeError(w, http.StatusInternalServerError, "db error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

// ---- fund goals ----

func (s *Server) createFundGoal(w http.ResponseWriter, r *http.Request) {
	var g models.FundGoal
	if !decode(w, r, &g) {
		return
	}
	if strings.TrimSpace(g.Label) == "" || g.TargetCents <= 0 {
		writeError(w, http.StatusBadRequest, "label and a positive targetCents are required")
		return
	}
	g.ID = 0
	if err := s.saveGoal(&g); err != nil {
		writeError(w, http.StatusInternalServerError, "db error")
		return
	}
	writeJSON(w, http.StatusCreated, g)
}

func (s *Server) updateFundGoal(w http.ResponseWriter, r *http.Request) {
	var g models.FundGoal
	if err := s.DB.First(&g, chi.URLParam(r, "id")).Error; err != nil {
		writeError(w, http.StatusNotFound, "no such goal")
		return
	}
	var body struct {
		Label       *string `json:"label"`
		TargetCents *int    `json:"targetCents"`
		SavedCents  *int    `json:"savedCents"`
		Active      *bool   `json:"active"`
	}
	if !decode(w, r, &body) {
		return
	}
	if body.Label != nil {
		g.Label = *body.Label
	}
	if body.TargetCents != nil {
		g.TargetCents = *body.TargetCents
	}
	if body.SavedCents != nil {
		g.SavedCents = *body.SavedCents
	}
	if body.Active != nil {
		g.Active = *body.Active
	}
	if err := s.saveGoal(&g); err != nil {
		writeError(w, http.StatusInternalServerError, "db error")
		return
	}
	writeJSON(w, http.StatusOK, g)
}

// saveGoal keeps the "at most one active goal" invariant.
func (s *Server) saveGoal(g *models.FundGoal) error {
	return s.DB.Transaction(func(tx *gorm.DB) error {
		if g.Active {
			if err := tx.Model(&models.FundGoal{}).Where("id <> ?", g.ID).Update("active", false).Error; err != nil {
				return err
			}
		}
		return tx.Save(g).Error
	})
}

func (s *Server) deleteFundGoal(w http.ResponseWriter, r *http.Request) {
	var g models.FundGoal
	if err := s.DB.First(&g, chi.URLParam(r, "id")).Error; err != nil {
		writeError(w, http.StatusNotFound, "no such goal")
		return
	}
	if err := s.DB.Delete(&g).Error; err != nil {
		writeError(w, http.StatusInternalServerError, "db error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

func (s *Server) listFundGoals(w http.ResponseWriter, _ *http.Request) {
	var goals []models.FundGoal
	if err := s.DB.Order("active desc, id desc").Find(&goals).Error; err != nil {
		writeError(w, http.StatusInternalServerError, "db error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"goals": goals})
}

// ---- log posts ----

func (s *Server) createLogPost(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Slug    string `json:"slug"`
		Title   string `json:"title"`
		Summary string `json:"summary"`
		Body    string `json:"body"`
		Publish bool   `json:"publish"`
	}
	if !decode(w, r, &body) {
		return
	}
	body.Slug = strings.ToLower(strings.TrimSpace(body.Slug))
	if body.Slug == "" || strings.TrimSpace(body.Title) == "" {
		writeError(w, http.StatusBadRequest, "slug and title are required")
		return
	}
	number, err := nextNumber(s.DB, &models.LogPost{}, "LOG/")
	if err != nil {
		writeError(w, http.StatusInternalServerError, "db error")
		return
	}
	p := models.LogPost{
		Number: number, Slug: body.Slug, Title: body.Title,
		Summary: body.Summary, Body: body.Body,
	}
	if body.Publish {
		now := time.Now()
		p.PublishedAt = &now
	}
	if err := s.DB.Create(&p).Error; err != nil {
		writeError(w, http.StatusConflict, "could not create post (slug taken?)")
		return
	}
	writeJSON(w, http.StatusCreated, p)
}

func (s *Server) updateLogPost(w http.ResponseWriter, r *http.Request) {
	var p models.LogPost
	if err := s.DB.Where("slug = ?", chi.URLParam(r, "slug")).First(&p).Error; err != nil {
		writeError(w, http.StatusNotFound, "no such post")
		return
	}
	var body struct {
		Title   *string `json:"title"`
		Summary *string `json:"summary"`
		Body    *string `json:"body"`
		Publish *bool   `json:"publish"` // true publishes, false unpublishes
	}
	if !decode(w, r, &body) {
		return
	}
	updates := map[string]any{}
	if body.Title != nil {
		updates["title"] = *body.Title
	}
	if body.Summary != nil {
		updates["summary"] = *body.Summary
	}
	if body.Body != nil {
		updates["body"] = *body.Body
	}
	if body.Publish != nil {
		if *body.Publish && p.PublishedAt == nil {
			updates["published_at"] = time.Now()
		} else if !*body.Publish {
			updates["published_at"] = nil
		}
	}
	if len(updates) > 0 {
		if err := s.DB.Model(&p).Updates(updates).Error; err != nil {
			writeError(w, http.StatusInternalServerError, "db error")
			return
		}
	}
	s.DB.First(&p, p.ID)
	writeJSON(w, http.StatusOK, p)
}

func (s *Server) deleteLogPost(w http.ResponseWriter, r *http.Request) {
	var p models.LogPost
	if err := s.DB.Where("slug = ?", chi.URLParam(r, "slug")).First(&p).Error; err != nil {
		writeError(w, http.StatusNotFound, "no such post")
		return
	}
	if err := s.DB.Delete(&p).Error; err != nil {
		writeError(w, http.StatusInternalServerError, "db error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

// listAllLogPosts includes drafts (unpublished) for the admin.
func (s *Server) listAllLogPosts(w http.ResponseWriter, _ *http.Request) {
	var posts []models.LogPost
	if err := s.DB.Order("number").Find(&posts).Error; err != nil {
		writeError(w, http.StatusInternalServerError, "db error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"posts": posts})
}

// ---- bookings ----

var bookingStatuses = map[string]bool{"new": true, "replied": true, "booked": true, "declined": true}

func (s *Server) updateBooking(w http.ResponseWriter, r *http.Request) {
	var b models.Booking
	if err := s.DB.First(&b, chi.URLParam(r, "id")).Error; err != nil {
		writeError(w, http.StatusNotFound, "no such booking")
		return
	}
	var body struct {
		Status string `json:"status"`
	}
	if !decode(w, r, &body) {
		return
	}
	if !bookingStatuses[body.Status] {
		writeError(w, http.StatusBadRequest, "status must be new|replied|booked|declined")
		return
	}
	if err := s.DB.Model(&b).Update("status", body.Status).Error; err != nil {
		writeError(w, http.StatusInternalServerError, "db error")
		return
	}
	writeJSON(w, http.StatusOK, b)
}
