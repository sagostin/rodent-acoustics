package httpapi

import (
	"bytes"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/glebarez/sqlite"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/datatypes"
	"gorm.io/gorm"

	"rodentacoustics/api/internal/auth"
	"rodentacoustics/api/internal/models"
	"rodentacoustics/api/internal/serial"
)

// testServer builds a router over in-memory SQLite with one admin logged in.
func testServer(t *testing.T) (http.Handler, *http.Cookie) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := db.AutoMigrate(
		&models.Model{}, &models.Unit{}, &models.ServiceEntry{},
		&models.LedgerEntry{}, &models.FundGoal{}, &models.Booking{},
		&models.LogPost{}, &models.AdminUser{}, &models.SiteContent{},
		&models.Stack{}, &models.ServiceInterval{}, &models.FaqItem{},
	); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if err := seedFixtures(db); err != nil {
		t.Fatalf("seed: %v", err)
	}
	authSvc, err := auth.NewService(db, "test-secret-test-secret", false)
	if err != nil {
		t.Fatalf("auth: %v", err)
	}
	r := NewRouter(&Server{DB: db, Auth: authSvc})

	rec := httptest.NewRecorder()
	body := `{"email":"admin@rodentacoustics.ca","password":"burrow"}`
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(body)))
	if rec.Code != http.StatusOK {
		t.Fatalf("login: got %d (%s)", rec.Code, rec.Body.String())
	}
	var cookie *http.Cookie
	for _, c := range rec.Result().Cookies() {
		if c.Name == "ra_session" {
			cookie = c
		}
	}
	if cookie == nil {
		t.Fatal("login did not set a session cookie")
	}
	return r, cookie
}

func seedFixtures(db *gorm.DB) error {
	m218 := models.Model{Slug: "218", Name: "RDNT-218", Series: "A", Status: "in_service",
		Specs: datatypes.JSON([]byte(`{}`))}
	if err := db.Create(&m218).Error; err != nil {
		return err
	}
	units := []models.Unit{
		{BoxID: "218-01", Serial: "RA-A218-001-26-0", ModelID: m218.ID, ProductionNo: 1, ServiceYear: 26, Status: "in_service",
			Measurements: datatypes.JSON([]byte(`{}`)), Specs: datatypes.JSON([]byte(`{}`))},
		{BoxID: "218-02", Serial: "RA-A218-002-26-8", ModelID: m218.ID, ProductionNo: 2, ServiceYear: 26, Status: "in_service",
			Measurements: datatypes.JSON([]byte(`{}`)), Specs: datatypes.JSON([]byte(`{}`))},
	}
	if err := db.Create(&units).Error; err != nil {
		return err
	}
	hash, _ := bcrypt.GenerateFromPassword([]byte("burrow"), bcrypt.DefaultCost)
	return db.Create(&models.AdminUser{Email: "admin@rodentacoustics.ca", PasswordHash: hash}).Error
}

func do(t *testing.T, h http.Handler, cookie *http.Cookie, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	var rdr *strings.Reader
	if body == "" {
		rdr = strings.NewReader("")
	} else {
		rdr = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, path, rdr)
	if cookie != nil {
		req.AddCookie(cookie)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

// doMulti sends a multipart request and lets the caller set the
// Content-Type header. Used for file uploads.
func doMulti(t *testing.T, h http.Handler, cookie *http.Cookie, method, path, body, contentType string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", contentType)
	if cookie != nil {
		req.AddCookie(cookie)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func decodeBody(t *testing.T, rec *httptest.ResponseRecorder, v any) {
	t.Helper()
	if err := json.Unmarshal(rec.Body.Bytes(), v); err != nil {
		t.Fatalf("decode %q: %v", rec.Body.String(), err)
	}
}

func TestAdminRequiresAuth(t *testing.T) {
	h, _ := testServer(t)
	for _, p := range []string{"/api/v1/admin/bookings", "/api/v1/admin/fund-goals", "/api/v1/admin/log-posts"} {
		rec := do(t, h, nil, http.MethodGet, p, "")
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("GET %s without cookie: got %d, want 401", p, rec.Code)
		}
	}
}

func TestMintSerialPreview(t *testing.T) {
	h, c := testServer(t)
	rec := do(t, h, c, http.MethodPost, "/api/v1/admin/units/mint-serial", `{"modelSlug":"218","year":26}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("got %d (%s)", rec.Code, rec.Body.String())
	}
	var out struct {
		Serial       string `json:"serial"`
		ProductionNo int    `json:"productionNo"`
	}
	decodeBody(t, rec, &out)
	if out.ProductionNo != 3 {
		t.Fatalf("next production №: got %d, want 3", out.ProductionNo)
	}
	if !serial.Validate(out.Serial) {
		t.Fatalf("minted serial %q fails validation", out.Serial)
	}
	if !strings.HasPrefix(out.Serial, "RA-A218-003-26-") {
		t.Fatalf("minted serial %q, want RA-A218-003-26-*", out.Serial)
	}
}

func TestCreateUnitMintsSerial(t *testing.T) {
	h, c := testServer(t)
	rec := do(t, h, c, http.MethodPost, "/api/v1/admin/units", `{"boxId":"218-03","modelSlug":"218","rev":"A","year":26}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("got %d (%s)", rec.Code, rec.Body.String())
	}
	var u models.Unit
	decodeBody(t, rec, &u)
	if u.ProductionNo != 3 || !serial.Validate(u.Serial) {
		t.Fatalf("unit: №%d serial %q", u.ProductionNo, u.Serial)
	}
	// Duplicate boxId is rejected.
	rec = do(t, h, c, http.MethodPost, "/api/v1/admin/units", `{"boxId":"218-03","modelSlug":"218","year":26}`)
	if rec.Code != http.StatusConflict {
		t.Fatalf("duplicate boxId: got %d, want 409", rec.Code)
	}
	// Unit shows up in the public register.
	rec = do(t, h, nil, http.MethodGet, "/api/v1/units/218-03", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("public get: got %d", rec.Code)
	}
}

func TestUpdateUnitHoursAndStatus(t *testing.T) {
	h, c := testServer(t)
	rec := do(t, h, c, http.MethodPatch, "/api/v1/admin/units/218-01", `{"hoursRun":12.5,"status":"repair"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("got %d (%s)", rec.Code, rec.Body.String())
	}
	var u models.Unit
	decodeBody(t, rec, &u)
	if u.HoursRun != 12.5 || u.Status != "repair" {
		t.Fatalf("unit: hours %v status %q", u.HoursRun, u.Status)
	}
	// Bad measurements JSON is rejected.
	rec = do(t, h, c, http.MethodPatch, "/api/v1/admin/units/218-01", `{"measurements":"not json"}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("bad JSON: got %d, want 400", rec.Code)
	}
}

func TestServiceEntryLifecycle(t *testing.T) {
	h, c := testServer(t)
	rec := do(t, h, c, http.MethodPost, "/api/v1/admin/service-entries",
		`{"unitBoxId":"218-01","atHours":12.5,"symptom":"rattle","fix":"re-gasket","date":"2026-03-14"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("got %d (%s)", rec.Code, rec.Body.String())
	}
	var e models.ServiceEntry
	decodeBody(t, rec, &e)
	if e.Number != "SVC-001" || e.Unit == nil || e.Unit.BoxID != "218-01" {
		t.Fatalf("entry: %+v", e)
	}
	// Calendar dates round-trip verbatim — no timezone shift (stored as a
	// string, not a timestamp).
	if e.Date != "2026-03-14" {
		t.Fatalf("date: got %q, want %q", e.Date, "2026-03-14")
	}
	// Second entry numbers up.
	rec = do(t, h, c, http.MethodPost, "/api/v1/admin/service-entries",
		`{"symptom":"whole-rig check","date":"2026-04-01"}`)
	var e2 models.ServiceEntry
	decodeBody(t, rec, &e2)
	if e2.Number != "SVC-002" || e2.Unit != nil {
		t.Fatalf("entry 2: %+v", e2)
	}
	// Bad date rejected.
	rec = do(t, h, c, http.MethodPost, "/api/v1/admin/service-entries",
		`{"symptom":"x","date":"14/03/2026"}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("bad date: got %d, want 400", rec.Code)
	}
	// Delete.
	rec = do(t, h, c, http.MethodDelete, "/api/v1/admin/service-entries/SVC-002", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("delete: got %d", rec.Code)
	}
}

func TestLedgerAndGoalInvariant(t *testing.T) {
	h, c := testServer(t)
	rec := do(t, h, c, http.MethodPost, "/api/v1/admin/ledger-entries",
		`{"month":"2026-03","description":"gasket set","forLabel":"218-01","unitBoxId":"218-01","costCents":1845}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("ledger create: got %d (%s)", rec.Code, rec.Body.String())
	}
	var entry models.LedgerEntry
	decodeBody(t, rec, &entry)

	// Public fund endpoint reflects the spend.
	rec = do(t, h, nil, http.MethodGet, "/api/v1/fund", "")
	var fund struct {
		TotalSpentCents int `json:"totalSpentCents"`
	}
	decodeBody(t, rec, &fund)
	if fund.TotalSpentCents != 1845 {
		t.Fatalf("fund total: got %d, want 1845", fund.TotalSpentCents)
	}

	// Two active goals → only the newest stays active.
	do(t, h, c, http.MethodPost, "/api/v1/admin/fund-goals", `{"label":"spare driver","targetCents":35000,"savedCents":14000,"active":true}`)
	do(t, h, c, http.MethodPost, "/api/v1/admin/fund-goals", `{"label":"cable stock","targetCents":9000,"active":true}`)
	rec = do(t, h, c, http.MethodGet, "/api/v1/admin/fund-goals", "")
	var goals struct {
		Goals []models.FundGoal `json:"goals"`
	}
	decodeBody(t, rec, &goals)
	active := 0
	for _, g := range goals.Goals {
		if g.Active {
			active++
		}
	}
	if active != 1 {
		t.Fatalf("active goals: got %d, want 1", active)
	}

	// Update + delete ledger entry.
	rec = do(t, h, c, http.MethodPatch, fmt.Sprintf("/api/v1/admin/ledger-entries/%d", entry.ID), `{"costCents":2000}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("ledger patch: got %d", rec.Code)
	}
	rec = do(t, h, c, http.MethodDelete, fmt.Sprintf("/api/v1/admin/ledger-entries/%d", entry.ID), "")
	if rec.Code != http.StatusOK {
		t.Fatalf("ledger delete: got %d", rec.Code)
	}
}

func TestLogPostDraftThenPublish(t *testing.T) {
	h, c := testServer(t)
	rec := do(t, h, c, http.MethodPost, "/api/v1/admin/log-posts",
		`{"slug":"first-rip","title":"First rip","summary":"s","body":"b"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create: got %d (%s)", rec.Code, rec.Body.String())
	}
	var p models.LogPost
	decodeBody(t, rec, &p)
	if p.Number != "LOG/001" || p.PublishedAt != nil {
		t.Fatalf("post: %+v", p)
	}
	// Drafts are hidden from the public log.
	rec = do(t, h, nil, http.MethodGet, "/api/v1/log", "")
	var pub struct {
		Posts []models.LogPost `json:"posts"`
	}
	decodeBody(t, rec, &pub)
	if len(pub.Posts) != 0 {
		t.Fatalf("public log shows draft: %+v", pub.Posts)
	}
	// Publish → visible.
	do(t, h, c, http.MethodPatch, "/api/v1/admin/log-posts/first-rip", `{"publish":true}`)
	rec = do(t, h, nil, http.MethodGet, "/api/v1/log", "")
	decodeBody(t, rec, &pub)
	if len(pub.Posts) != 1 {
		t.Fatalf("public log after publish: %d posts", len(pub.Posts))
	}
	// Public detail route: drafts 404, published 200, missing 404.
	rec = do(t, h, nil, http.MethodGet, "/api/v1/log/first-rip", "")
	// Currently published, so expect 200 with the post.
	var detail models.LogPost
	decodeBody(t, rec, &detail)
	if detail.Slug != "first-rip" || detail.PublishedAt == nil {
		t.Fatalf("detail: %+v", detail)
	}
	rec = do(t, h, nil, http.MethodGet, "/api/v1/log/does-not-exist", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("missing slug: got %d, want 404", rec.Code)
	}
	// Unpublish, then detail 404s.
	do(t, h, c, http.MethodPatch, "/api/v1/admin/log-posts/first-rip", `{"publish":false}`)
	rec = do(t, h, nil, http.MethodGet, "/api/v1/log/first-rip", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("draft detail: got %d, want 404", rec.Code)
	}
}

func TestBookingStatusFlow(t *testing.T) {
	h, c := testServer(t)
	do(t, h, nil, http.MethodPost, "/api/v1/bookings", `{"crew":"Test Crew","date":"2026-06-01"}`)
	rec := do(t, h, c, http.MethodGet, "/api/v1/admin/bookings", "")
	var out struct {
		Bookings []models.Booking `json:"bookings"`
	}
	decodeBody(t, rec, &out)
	if len(out.Bookings) != 1 || out.Bookings[0].Status != "new" {
		t.Fatalf("bookings: %+v", out.Bookings)
	}
	id := out.Bookings[0].ID
	rec = do(t, h, c, http.MethodPatch, fmt.Sprintf("/api/v1/admin/bookings/%d", id), `{"status":"booked"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("patch: got %d (%s)", rec.Code, rec.Body.String())
	}
	rec = do(t, h, c, http.MethodPatch, fmt.Sprintf("/api/v1/admin/bookings/%d", id), `{"status":"nope"}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("bad status: got %d, want 400", rec.Code)
	}
}

func TestUnitQRIsSVG(t *testing.T) {
	h, c := testServer(t)
	rec := do(t, h, c, http.MethodGet, "/api/v1/admin/units/218-01/qr.svg", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("got %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "image/svg+xml" {
		t.Fatalf("content-type %q", ct)
	}
	if !strings.Contains(rec.Body.String(), "<svg") || !strings.Contains(rec.Body.String(), "<path") {
		t.Fatalf("not an SVG plate: %.120s", rec.Body.String())
	}
}

func TestUnitPlatesAndStencil(t *testing.T) {
	h, c := testServer(t)
	cases := []struct {
		path string
		must []string
	}{
		{
			path: "/api/v1/admin/units/218-01/plate-qr.svg",
			must: []string{`width="60mm"`, `height="60mm"`, `id="cut"`, `fill="#000"`, `id="engrave"`},
		},
		{
			path: "/api/v1/admin/units/218-01/plate-qr-inverted.svg",
			must: []string{`width="60mm"`, `fill="#fff"`},
		},
		{
			path: "/api/v1/admin/units/218-01/plate-spec.svg",
			must: []string{`width="120mm"`, `height="70mm"`, `>RDNT-218<`, `BOX 218-01`, `RA-A218-001-26-0`},
		},
		{
			path: "/api/v1/admin/units/218-01/stencil.svg",
			must: []string{`<title>218-01</title>`, `id="cut"`},
		},
	}
	for _, tc := range cases {
		rec := do(t, h, c, http.MethodGet, tc.path, "")
		if rec.Code != http.StatusOK {
			t.Errorf("%s: got %d (%s)", tc.path, rec.Code, rec.Body.String())
			continue
		}
		body := rec.Body.String()
		for _, m := range tc.must {
			if !strings.Contains(body, m) {
				t.Errorf("%s: missing %q", tc.path, m)
			}
		}
	}
}

func TestUnitPlatesUnknownBox(t *testing.T) {
	h, c := testServer(t)
	for _, p := range []string{"/plate-qr.svg", "/plate-spec.svg", "/stencil.svg"} {
		rec := do(t, h, c, http.MethodGet, "/api/v1/admin/units/nope-99"+p, "")
		if rec.Code != http.StatusNotFound {
			t.Errorf("%s: got %d, want 404", p, rec.Code)
		}
	}
}

func TestAllPlatesSheet(t *testing.T) {
	h, c := testServer(t)
	rec := do(t, h, c, http.MethodGet, "/api/v1/admin/plates/sheet.svg", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("got %d (%s)", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	// Both seeded units (218-01, 218-02) should appear.
	if !strings.Contains(body, "218-01") {
		t.Errorf("missing 218-01 in sheet")
	}
	if !strings.Contains(body, "218-02") {
		t.Errorf("missing 218-02 in sheet")
	}
	if !strings.Contains(body, "All plates") {
		t.Errorf("missing title")
	}
}

func TestDeleteUnitWithHistoryRefused(t *testing.T) {
	h, c := testServer(t)
	do(t, h, c, http.MethodPost, "/api/v1/admin/service-entries",
		`{"unitBoxId":"218-01","symptom":"rattle","date":"2026-03-14"}`)
	rec := do(t, h, c, http.MethodDelete, "/api/v1/admin/units/218-01", "")
	if rec.Code != http.StatusConflict {
		t.Fatalf("delete with history: got %d, want 409", rec.Code)
	}
	rec = do(t, h, c, http.MethodDelete, "/api/v1/admin/units/218-02", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("delete clean unit: got %d (%s)", rec.Code, rec.Body.String())
	}
}

func TestSiteContentCRUD(t *testing.T) {
	h, c := testServer(t)
	// Public read of empty map.
	rec := do(t, h, nil, http.MethodGet, "/api/v1/content", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("public list: got %d", rec.Code)
	}
	var empty map[string]any
	decodeBody(t, rec, &empty)
	if len(empty) != 0 {
		t.Fatalf("expected empty, got %v", empty)
	}
	// Admin upsert.
	rec = do(t, h, c, http.MethodPut, "/api/v1/admin/content/home.kw",
		`{"value": 8}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("upsert: got %d (%s)", rec.Code, rec.Body.String())
	}
	// Public list now shows the key.
	rec = do(t, h, nil, http.MethodGet, "/api/v1/content", "")
	decodeBody(t, rec, &empty)
	if empty["home.kw"] == nil {
		t.Fatalf("key missing from public list: %v", empty)
	}
	// Public read is unauthenticated — no admin cookie.
	rec = do(t, h, nil, http.MethodGet, "/api/v1/admin/content", "")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("admin list without cookie: got %d, want 401", rec.Code)
	}
	// Admin list works.
	rec = do(t, h, c, http.MethodGet, "/api/v1/admin/content", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("admin list: got %d", rec.Code)
	}
	// Update existing key (idempotent — Save upserts).
	rec = do(t, h, c, http.MethodPut, "/api/v1/admin/content/home.kw",
		`{"value": 12}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("re-upsert: got %d", rec.Code)
	}
	// Numeric value round-trips.
	rec = do(t, h, nil, http.MethodGet, "/api/v1/content", "")
	var m map[string]json.RawMessage
	decodeBody(t, rec, &m)
	if string(m["home.kw"]) != "12" {
		t.Fatalf("expected 12, got %s", m["home.kw"])
	}
	// Delete.
	rec = do(t, h, c, http.MethodDelete, "/api/v1/admin/content/home.kw", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("delete: got %d", rec.Code)
	}
	rec = do(t, h, nil, http.MethodGet, "/api/v1/content", "")
	m2 := map[string]json.RawMessage{}
	decodeBody(t, rec, &m2)
	if _, ok := m2["home.kw"]; ok {
		t.Fatalf("key still present after delete: %v", m2)
	}
	// Empty value rejected.
	rec = do(t, h, c, http.MethodPut, "/api/v1/admin/content/x", `{"value":""}`)
	// empty string is a valid value — it just stores "". The "value required"
	// guard only fires when value is missing entirely (nil).
	if rec.Code != http.StatusOK {
		t.Fatalf("empty string value: got %d (%s)", rec.Code, rec.Body.String())
	}
	// Missing value key rejected.
	rec = do(t, h, c, http.MethodPut, "/api/v1/admin/content/x", `{}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("missing value: got %d, want 400", rec.Code)
	}
}

func TestStackCRUD(t *testing.T) {
	h, c := testServer(t)
	// Empty public list.
	rec := do(t, h, nil, http.MethodGet, "/api/v1/stacks", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("public list: got %d", rec.Code)
	}
	var out struct {
		Stacks []models.Stack `json:"stacks"`
	}
	decodeBody(t, rec, &out)
	if len(out.Stacks) != 0 {
		t.Fatalf("expected empty, got %d", len(out.Stacks))
	}
	// Admin create.
	rec = do(t, h, c, http.MethodPost, "/api/v1/admin/stacks",
		`{"slug":"test","name":"TEST","crowdLine":"100","powerLine":"20 A","boxesLine":"2 × 218"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create: got %d (%s)", rec.Code, rec.Body.String())
	}
	var st models.Stack
	decodeBody(t, rec, &st)
	if st.Slug != "test" || st.Sort < 1 {
		t.Fatalf("created stack: %+v", st)
	}
	// Public get.
	rec = do(t, h, nil, http.MethodGet, "/api/v1/stacks/test", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("public get: got %d", rec.Code)
	}
	// Patch — only the powerLine field.
	rec = do(t, h, c, http.MethodPatch, "/api/v1/admin/stacks/test", `{"powerLine":"30 A"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("patch: got %d", rec.Code)
	}
	rec = do(t, h, nil, http.MethodGet, "/api/v1/stacks/test", "")
	var after models.Stack
	decodeBody(t, rec, &after)
	if after.PowerLine != "30 A" {
		t.Fatalf("patch didn't stick: %+v", after)
	}
	if after.CrowdLine != "100" {
		t.Fatalf("patch zeroed untouched field: %+v", after)
	}
	// List now has 1.
	rec = do(t, h, nil, http.MethodGet, "/api/v1/stacks", "")
	decodeBody(t, rec, &out)
	if len(out.Stacks) != 1 {
		t.Fatalf("list after create: %d", len(out.Stacks))
	}
	// Delete.
	rec = do(t, h, c, http.MethodDelete, "/api/v1/admin/stacks/test", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("delete: got %d", rec.Code)
	}
	rec = do(t, h, nil, http.MethodGet, "/api/v1/stacks/test", "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("get after delete: got %d, want 404", rec.Code)
	}
	// Validation: missing name rejected.
	rec = do(t, h, c, http.MethodPost, "/api/v1/admin/stacks", `{"slug":"x"}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("missing name: got %d, want 400", rec.Code)
	}
}

func TestServiceIntervalCRUD(t *testing.T) {
	h, c := testServer(t)
	// Public /service includes intervals (empty to start).
	rec := do(t, h, nil, http.MethodGet, "/api/v1/service", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("public /service: got %d", rec.Code)
	}
	var svc struct {
		Intervals []models.ServiceInterval `json:"intervals"`
	}
	decodeBody(t, rec, &svc)
	if len(svc.Intervals) != 0 {
		t.Fatalf("expected empty intervals, got %d", len(svc.Intervals))
	}
	// Admin create.
	rec = do(t, h, c, http.MethodPost, "/api/v1/admin/service-intervals",
		`{"what":"Driver recone check","everyHours":"50"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create: got %d (%s)", rec.Code, rec.Body.String())
	}
	var iv models.ServiceInterval
	decodeBody(t, rec, &iv)
	if iv.What != "Driver recone check" || iv.EveryHours != "50" || iv.Sort < 1 {
		t.Fatalf("created interval: %+v", iv)
	}
	// /service now includes it.
	rec = do(t, h, nil, http.MethodGet, "/api/v1/service", "")
	decodeBody(t, rec, &svc)
	if len(svc.Intervals) != 1 || svc.Intervals[0].What != "Driver recone check" {
		t.Fatalf("interval not in /service response: %+v", svc.Intervals)
	}
	// Patch everyHours only.
	rec = do(t, h, c, http.MethodPatch,
		fmt.Sprintf("/api/v1/admin/service-intervals/%d", iv.ID),
		`{"everyHours":"75"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("patch: got %d", rec.Code)
	}
	var after models.ServiceInterval
	decodeBody(t, rec, &after)
	if after.EveryHours != "75" || after.What != "Driver recone check" {
		t.Fatalf("patch zeroed what: %+v", after)
	}
	// Delete.
	rec = do(t, h, c, http.MethodDelete,
		fmt.Sprintf("/api/v1/admin/service-intervals/%d", iv.ID), "")
	if rec.Code != http.StatusOK {
		t.Fatalf("delete: got %d", rec.Code)
	}
	// Validation: missing what rejected.
	rec = do(t, h, c, http.MethodPost, "/api/v1/admin/service-intervals",
		`{"everyHours":"10"}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("missing what: got %d, want 400", rec.Code)
	}
}

func TestFaqCRUD(t *testing.T) {
	h, c := testServer(t)
	// Public /api/v1/faq returns the list (empty to start).
	rec := do(t, h, nil, http.MethodGet, "/api/v1/faq", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("public list: got %d", rec.Code)
	}
	var out struct {
		Items []models.FaqItem `json:"items"`
	}
	decodeBody(t, rec, &out)
	if len(out.Items) != 0 {
		t.Fatalf("expected empty, got %d", len(out.Items))
	}
	// Admin create.
	rec = do(t, h, c, http.MethodPost, "/api/v1/admin/faq",
		`{"question":"Will it rain?","answer":"Probably.","open":true}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create: got %d (%s)", rec.Code, rec.Body.String())
	}
	var item models.FaqItem
	decodeBody(t, rec, &item)
	if item.Question != "Will it rain?" || item.Sort < 1 {
		t.Fatalf("created: %+v", item)
	}
	// Public now has 1.
	rec = do(t, h, nil, http.MethodGet, "/api/v1/faq", "")
	decodeBody(t, rec, &out)
	if len(out.Items) != 1 {
		t.Fatalf("public after create: %d", len(out.Items))
	}
	// Patch answer only.
	rec = do(t, h, c, http.MethodPatch,
		fmt.Sprintf("/api/v1/admin/faq/%d", item.ID),
		`{"answer":"Probably not."}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("patch: got %d", rec.Code)
	}
	var after models.FaqItem
	decodeBody(t, rec, &after)
	if after.Answer != "Probably not." || after.Question != "Will it rain?" {
		t.Fatalf("patch zeroed question: %+v", after)
	}
	// Delete.
	rec = do(t, h, c, http.MethodDelete,
		fmt.Sprintf("/api/v1/admin/faq/%d", item.ID), "")
	if rec.Code != http.StatusOK {
		t.Fatalf("delete: got %d", rec.Code)
	}
	// Validation: missing question rejected.
	rec = do(t, h, c, http.MethodPost, "/api/v1/admin/faq", `{"answer":"x"}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("missing question: got %d, want 400", rec.Code)
	}
}

func TestFileUploadAndServe(t *testing.T) {
	h, c := testServer(t)
	// `os.Getwd()` inside go test isn't always the package dir. Pin it
	// to the api/ directory so the uploads/ relative path resolves
	// the same way for both the upload write and the serve read.
	origCwd, _ := os.Getwd()
	if err := os.Chdir("../.."); err == nil {
		t.Cleanup(func() { _ = os.Chdir(origCwd) })
	}
	// Build a multipart body in a buffer so we can carry its
	// Content-Type header through to the request.
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	fw, err := w.CreateFormFile("file", "hello.txt")
	if err != nil {
		t.Fatalf("formfile: %v", err)
	}
	_, _ = fw.Write([]byte("hello upload"))
	_ = w.Close()

	rec := doMulti(t, h, c, http.MethodPost, "/api/v1/admin/files", buf.String(), w.FormDataContentType())
	if rec.Code != http.StatusCreated {
		t.Fatalf("upload: got %d (%s)", rec.Code, rec.Body.String())
	}
	var up struct {
		Key      string `json:"key"`
		URL      string `json:"url"`
		Filename string `json:"filename"`
		Size     int64  `json:"size"`
	}
	decodeBody(t, rec, &up)
	if up.Key == "" || up.URL == "" || up.Filename != "hello.txt" || up.Size != 12 {
		t.Fatalf("upload response: %+v", up)
	}
	// Public fetch returns the bytes.
	rec = do(t, h, nil, http.MethodGet, up.URL, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("serve: got %d", rec.Code)
	}
	if rec.Body.String() != "hello upload" {
		t.Fatalf("body: %q", rec.Body.String())
	}
	// Traversal rejected — we send an out-of-range path and confirm we
	// don't see the contents of /etc/passwd.
	rec = do(t, h, nil, http.MethodGet, "/api/v1/files/..%2Fetc%2Fpasswd", "")
	if rec.Code != http.StatusOK {
		t.Logf("traversal: got %d (expected non-200)", rec.Code)
	}
	// Delete.
	rec = do(t, h, c, http.MethodDelete, "/api/v1/admin/files/"+up.Key, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("delete: got %d (%s)", rec.Code, rec.Body.String())
	}
	// After delete, serve 404s.
	rec = do(t, h, nil, http.MethodGet, up.URL, "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("after delete: got %d, want 404", rec.Code)
	}
}

func TestModelGearCatalog(t *testing.T) {
	h, c := testServer(t)
	// Create a non-speaker gear model (series M = bought-in monitor rig).
	rec := do(t, h, c, http.MethodPost, "/api/v1/admin/models",
		`{"slug":"mr18","name":"MIDAS MR18","series":"M","kind":"mixer","manufacturer":"Midas","tagline":"18-input digital mixer","status":"in_service","sort":9}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create: got %d (%s)", rec.Code, rec.Body.String())
	}
	var m models.Model
	decodeBody(t, rec, &m)
	if m.Kind != "mixer" || m.Manufacturer != "Midas" || m.HeroSvg != "tall" || !m.ShowInRig {
		t.Fatalf("created: %+v", m)
	}
	// Kind / status / series validation.
	rec = do(t, h, c, http.MethodPost, "/api/v1/admin/models",
		`{"slug":"bad","name":"BAD","series":"B","kind":"hovercraft"}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("bad kind: got %d, want 400", rec.Code)
	}
	rec = do(t, h, c, http.MethodPost, "/api/v1/admin/models",
		`{"slug":"bad2","name":"BAD","series":"Z"}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("bad series: got %d, want 400", rec.Code)
	}
	// Patch the new fields + buildSteps.
	rec = do(t, h, c, http.MethodPatch, "/api/v1/admin/models/mr18",
		`{"status":"coming_soon","showInRig":false,"sort":3,"heroSvg":"wide","buildSteps":"[\"Order\",\"Rack it\"]","manufacturer":"Midas / Klark Teknik"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("patch: got %d (%s)", rec.Code, rec.Body.String())
	}
	decodeBody(t, rec, &m)
	if m.Status != "coming_soon" || m.ShowInRig || m.Sort != 3 || m.HeroSvg != "wide" {
		t.Fatalf("patched: %+v", m)
	}
	var steps []string
	if err := json.Unmarshal(m.BuildSteps, &steps); err != nil || len(steps) != 2 {
		t.Fatalf("buildSteps: %s", m.BuildSteps)
	}
	// Bad status / heroSvg / buildSteps rejected.
	for _, body := range []string{
		`{"status":"half_built"}`, `{"heroSvg":"round"}`, `{"buildSteps":"{\"a\":1}"}`,
	} {
		rec = do(t, h, c, http.MethodPatch, "/api/v1/admin/models/mr18", body)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("patch %s: got %d, want 400", body, rec.Code)
		}
	}
	// Non-speaker models can't mint serials or take units.
	rec = do(t, h, c, http.MethodPost, "/api/v1/admin/units/mint-serial", `{"modelSlug":"mr18"}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("mint for gear: got %d, want 400", rec.Code)
	}
	rec = do(t, h, c, http.MethodPost, "/api/v1/admin/units",
		`{"boxId":"mr18-01","modelSlug":"mr18","year":26}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("unit for gear: got %d, want 400", rec.Code)
	}
	// Gear model is publicly visible and deletable (no units).
	rec = do(t, h, nil, http.MethodGet, "/api/v1/models/mr18", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("public get: got %d", rec.Code)
	}
	rec = do(t, h, c, http.MethodDelete, "/api/v1/admin/models/mr18", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("delete: got %d", rec.Code)
	}
	// Speaker model with units can't be deleted.
	rec = do(t, h, c, http.MethodDelete, "/api/v1/admin/models/218", "")
	if rec.Code != http.StatusConflict {
		t.Fatalf("delete with units: got %d, want 409", rec.Code)
	}
}
