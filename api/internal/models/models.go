// Package models holds the GORM models. Money is integer cents, hours are
// decimal hours. See docs/architecture.md#data-model.
package models

import (
	"time"

	"gorm.io/datatypes"
)

// Model is one catalog entry — a speaker model (RDNT-218, RDNT-MH2, …)
// or another piece of gear (amp, mixer, mic, …). Kind drives which UI the
// public site renders; only kind=speaker can mint serials / print plates.
type Model struct {
	ID           uint           `gorm:"primaryKey" json:"id"`
	Slug         string         `gorm:"uniqueIndex;size:16" json:"slug"`     // 218, mh2, jm, th
	Name         string         `gorm:"size:32" json:"name"`                 // RDNT-218
	Series       string         `gorm:"size:1" json:"series"`                // A = clone, B = burrow-built
	Kind         string         `gorm:"size:16;default:speaker" json:"kind"` // speaker | amp | mixer | mic | other
	Manufacturer string         `gorm:"size:64" json:"manufacturer"`         // "Rodent Acoustics", "Midas", … (empty = unspecified)
	Tagline      string         `gorm:"size:128" json:"tagline"`             // Dual 18" folded bass
	Description  string         `json:"description"`
	Specs        datatypes.JSON `json:"specs"`                               // drivers, Fb, -6dB, nominal Z, mass, crossover…
	BuildSteps   datatypes.JSON `json:"buildSteps"`                          // ["Plans and cut list", "Waveguide printed", ...]
	Status       string         `gorm:"size:24" json:"status"`               // in_service | in_the_burrow | coming_soon | retired
	HeroSvg      string         `gorm:"size:16;default:tall" json:"heroSvg"` // wide | tall — the model-page line drawing
	Sort         int            `json:"sort"`                                // order within a status group on the home page
	ShowInRig    bool           `gorm:"default:true" json:"showInRig"`       // listed in THE RIG + footer
	Units        []Unit         `json:"units,omitempty"`
}

// Unit is one physical cabinet. BoxID and Serial are both unique and both
// appear in frozen public URLs (/b/<box-id>, /coi/<serial>).
type Unit struct {
	ID             uint           `gorm:"primaryKey" json:"id"`
	BoxID          string         `gorm:"uniqueIndex;size:16" json:"boxId"` // 218-01
	Serial         string         `gorm:"uniqueIndex;size:24" json:"serial"`
	ModelID        uint           `json:"-"`
	Model          Model          `json:"model"`
	ProductionNo   int            `gorm:"uniqueIndex" json:"productionNo"` // rig-wide, never reused
	ServiceYear    int            `json:"serviceYear"`                     // two-digit, e.g. 26
	Rev            string         `gorm:"size:8" json:"rev"`
	Status         string         `gorm:"size:24" json:"status"` // in_service | repair | retired
	EnteredService *time.Time     `json:"enteredService"`
	HoursRun       float64        `json:"hoursRun"`
	Measurements   datatypes.JSON `json:"measurements"` // Fb, -6dB, minZ, trim, presetRef (Phase 4: curves)
	Specs          datatypes.JSON `json:"specs"`        // drivers, batch, mass…
}

// ServiceEntry is one repair ("SVC-001").
type ServiceEntry struct {
	ID         uint    `gorm:"primaryKey" json:"id"`
	Number     string  `gorm:"uniqueIndex;size:16" json:"number"` // SVC-###
	UnitID     *uint   `json:"-"`
	Unit       *Unit   `json:"unit,omitempty"`
	AtHours    float64 `json:"atHours"`
	Symptom    string  `json:"symptom"`
	Fix        string  `json:"fix"`
	ReMeasured bool    `json:"reMeasured"`
	// Calendar date stored verbatim as YYYY-MM-DD (from <input type="date">) —
	// a string like Booking.Date, never a timestamp, so timezones can't shift it.
	Date string `gorm:"size:10" json:"date"`
}

// LedgerEntry is one wear-fund expense. Cost is integer cents.
type LedgerEntry struct {
	ID             uint          `gorm:"primaryKey" json:"id"`
	Month          string        `gorm:"size:7" json:"month"` // "2026-03"
	Description    string        `json:"description"`
	ForLabel       string        `gorm:"size:64" json:"forLabel"` // "218-03", "Whole rig", "Stacking"
	UnitID         *uint         `json:"-"`
	Unit           *Unit         `json:"unit,omitempty"`
	ServiceEntryID *uint         `json:"-"`
	ServiceEntry   *ServiceEntry `json:"serviceEntry,omitempty"`
	CostCents      int           `json:"costCents"`
}

// FundGoal drives the /fund progress bar. At most one should be active.
type FundGoal struct {
	ID          uint   `gorm:"primaryKey" json:"id"`
	Label       string `json:"label"` // "spare 18\" driver…"
	TargetCents int    `json:"targetCents"`
	SavedCents  int    `json:"savedCents"`
	Active      bool   `json:"active"`
}

// Booking is a "book the rig" form submission.
type Booking struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Crew      string    `gorm:"size:128" json:"crew"`
	Date      string    `gorm:"size:10" json:"date"` // from <input type="date">
	Crowd     string    `gorm:"size:16" json:"crowd"`
	Power     string    `gorm:"size:24" json:"power"`
	Message   string    `json:"message"`
	Status    string    `gorm:"size:16;default:new" json:"status"` // new | replied | booked | declined
	CreatedAt time.Time `json:"createdAt"`
}

// LogPost is a build-log entry ("LOG/001").
type LogPost struct {
	ID          uint       `gorm:"primaryKey" json:"id"`
	Number      string     `gorm:"uniqueIndex;size:12" json:"number"` // LOG/###
	Slug        string     `gorm:"uniqueIndex;size:80" json:"slug"`
	Title       string     `json:"title"`
	Summary     string     `json:"summary"`
	Body        string     `json:"body"`
	PublishedAt *time.Time `json:"publishedAt"`
}

// AdminUser is the single burrow login.
type AdminUser struct {
	ID           uint   `gorm:"primaryKey" json:"email"`
	Email        string `gorm:"uniqueIndex" json:"email"`
	PasswordHash []byte `json:"-"`
}

// SiteContent is a small key/value store for page copy that needs to be
// editable without a redeploy — rig totals on the home page, "next up"
// text on the fund bar, the booking terms blurb, lead-time on the FAQ, etc.
// Keys are dotted, lower-case ("home.rigStat.kw", "fund.nextUp"). Values
// are stored as raw JSON text (string, number, bool, object, or array).
type SiteContent struct {
	Key   string `gorm:"primaryKey;size:64" json:"key"`
	Value string `gorm:"type:text" json:"value"`
}

// Stack is a curated rig config ("Burrow", "The Wall", "Forest Floor").
// BoxesLine is the human "4 × 218 · 2 × MH2" string; power + crowd +
// footprint + load-in are short strings the operator fills in. Sort is
// the order on the public /stacks page.
type Stack struct {
	ID            uint   `gorm:"primaryKey" json:"id"`
	Slug          string `gorm:"uniqueIndex;size:24" json:"slug"` // burrow, the-wall, forest-floor
	Name          string `gorm:"size:32" json:"name"`             // Burrow
	Tagline       string `gorm:"size:64" json:"tagline"`          // Small room
	Description   string `json:"description"`
	BoxesLine     string `gorm:"size:64" json:"boxesLine"`     // 4 × 218 · 2 × MH2
	CrowdLine     string `gorm:"size:64" json:"crowdLine"`     // Up to 300
	FootprintLine string `gorm:"size:64" json:"footprintLine"` // 4.2 × 2.6 m
	PowerLine     string `gorm:"size:64" json:"powerLine"`     // 30 A @ 120 V
	LoadInHours   string `gorm:"size:8" json:"loadInHours"`    // 1.5 (kept as string to allow "1.5–2" later)
	Lifters       string `gorm:"size:8" json:"lifters"`        // 2
	Vehicle       string `gorm:"size:64" json:"vehicle"`       // SUV + trailer
	NeedsLine     string `gorm:"size:128" json:"needsLine"`    // One dedicated circuit
	Highlight     bool   `json:"highlight"`                    // the purple "Full rig" border
	Sort          int    `json:"sort"`
}

// ServiceInterval is one maintenance cadence row on the public /service page
// ("Full rattle sweep + re-torque", "every 8 h"). EveryHours is a string
// so the operator can write "8", "100", or "8–12" if the cadence is a range.
type ServiceInterval struct {
	ID         uint   `gorm:"primaryKey" json:"id"`
	What       string `gorm:"size:128" json:"what"`      // "Full rattle sweep + re-torque"
	EveryHours string `gorm:"size:16" json:"everyHours"` // "8" or "8–12"
	Sort       int    `json:"sort"`
}

// FaqItem is one Q&A row on the public /faq page. Open marks whether the
// <details> element starts expanded (only the first one usually does).
type FaqItem struct {
	ID       uint   `gorm:"primaryKey" json:"id"`
	Question string `gorm:"size:256" json:"question"`
	Answer   string `json:"answer"`
	Open     bool   `json:"open"`
	Sort     int    `json:"sort"`
}
