// Package store owns the GORM connection, migrations and seed data.
package store

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/datatypes"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"rodentacoustics/api/internal/files"
	"rodentacoustics/api/internal/models"
)

func datatypesJSON(s string) datatypes.JSON { return datatypes.JSON([]byte(s)) }

// Open connects to Postgres and runs AutoMigrate.
func Open(dsn string) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		return nil, fmt.Errorf("connect: %w", err)
	}
	err = db.AutoMigrate(
		&models.Model{}, &models.Unit{}, &models.ServiceEntry{},
		&models.LedgerEntry{}, &models.FundGoal{}, &models.Booking{},
		&models.LogPost{}, &models.AdminUser{}, &models.SiteContent{},
		&models.Stack{}, &models.ServiceInterval{}, &models.FaqItem{},
	)
	if err != nil {
		return nil, fmt.Errorf("migrate: %w", err)
	}
	return db, nil
}

// Seed inserts the catalog models when the database is empty, and creates
// the single admin account. Safe to run on every boot. No units are
// seeded: the clone boxes are still being obtained, and serials / box IDs
// are only ever minted (/admin/units) against physical hardware.
func Seed(db *gorm.DB, adminEmail, adminPassword string) error {
	var count int64
	db.Model(&models.Model{}).Count(&count)
	if count == 0 {
		catalog := []models.Model{
			// Series M — the bought-in monitor rig carrying the first
			// nights. Off-the-shelf Alto gear: no serials, no plates.
			{Slug: "tx412", Name: "Alto TX412", Series: "M",
				Kind: "speaker", Manufacturer: "Alto", HeroSvg: "tall", Sort: 1, ShowInRig: true,
				Tagline:     `12" powered top`,
				Status:      "in_service",
				Specs:       datatypesJSON(`{}`),
				Description: "One of a pair — the bought-in monitor rig that carries nights while the clone boxes are being obtained."},
			{Slug: "ts12s", Name: "Alto TS12S", Series: "M",
				Kind: "speaker", Manufacturer: "Alto", HeroSvg: "wide", Sort: 2, ShowInRig: true,
				Tagline:     `12" powered sub`,
				Status:      "in_service",
				Specs:       datatypesJSON(`{}`),
				Description: "Monitor-rig low end under the TX412 tops, while the big subs are being obtained."},
			// Series A — the clones. Being obtained; each box gets
			// serials, a plate and a measurement session when it lands.
			{Slug: "218", Name: "RDNT-218", Series: "A",
				Kind: "speaker", Manufacturer: "Rodent Acoustics", HeroSvg: "wide", Sort: 1, ShowInRig: true,
				Tagline:     `Dual 18" folded bass`,
				Status:      "coming_soon",
				Specs:       datatypesJSON(`{"drivers":"2 × 18\"","batchFbHz":null,"minus6dBHz":null,"nominalZOhm":null,"massKg":null,"crossoverHz":null}`),
				Description: "Unlicensed reproductions of a well-known design, being obtained. Every box gets measured one by one when it lands."},
			{Slug: "mh2", Name: "RDNT-MH2", Series: "A",
				Kind: "speaker", Manufacturer: "Rodent Acoustics", HeroSvg: "tall", Sort: 2, ShowInRig: true,
				Tagline: "Horn-loaded mid-high top", Status: "coming_soon",
				Specs: datatypesJSON(`{"drivers":null}`)},
			// Series B — designed and built in the burrow.
			{Slug: "jm", Name: "RDNT-JM", Series: "B",
				Kind: "speaker", Manufacturer: "Rodent Acoustics", HeroSvg: "tall", Sort: 1, ShowInRig: true,
				Tagline: "DIY MEH crowd top", Status: "in_the_burrow", Specs: datatypesJSON(`{}`),
				BuildSteps: datatypesJSON(`["Plans and cut list","Waveguide printed","First cabinet built","First measurement"]`)},
			{Slug: "th", Name: "RDNT-TH", Series: "B",
				Kind: "speaker", Manufacturer: "Rodent Acoustics", HeroSvg: "wide", Sort: 2, ShowInRig: true,
				Tagline: "Tapped-horn sub / kick", Status: "in_the_burrow", Specs: datatypesJSON(`{}`),
				BuildSteps: datatypesJSON(`["Design chosen","First cabinet built","First measurement"]`)},
		}
		if err := db.Create(&catalog).Error; err != nil {
			return fmt.Errorf("seed models: %w", err)
		}
	}

	db.Model(&models.AdminUser{}).Count(&count)
	if count == 0 && adminEmail != "" && adminPassword != "" {
		hash, err := bcrypt.GenerateFromPassword([]byte(adminPassword), bcrypt.DefaultCost)
		if err != nil {
			return fmt.Errorf("hash admin password: %w", err)
		}
		if err := db.Create(&models.AdminUser{Email: adminEmail, PasswordHash: hash}).Error; err != nil {
			return fmt.Errorf("seed admin: %w", err)
		}
	}

	db.Model(&models.Stack{}).Count(&count)
	if count == 0 {
		stacks := []models.Stack{
			{
				Slug: "burrow", Name: "BURROW", Tagline: "Small room",
				Description:   "Basements, back rooms, house parties. One tight stack, still too loud.",
				BoxesLine:     "2 × 218 · 1 × MH2",
				CrowdLine:     "Up to 150",
				FootprintLine: "2.6 × 1.8 m",
				PowerLine:     "20 A @ 120 V",
				LoadInHours:   "1",
				Lifters:       "2",
				Vehicle:       "SUV",
				NeedsLine:     "One dedicated circuit",
				Sort:          1,
			},
			{
				Slug: "the-wall", Name: "THE WALL", Tagline: "Warehouse",
				Description:   "The whole rig in one point-source block. Tekno wall, one direction, no apologies.",
				BoxesLine:     "4 × 218 · 2 × MH2",
				CrowdLine:     "Up to 500",
				FootprintLine: "4.2 × 2.6 m",
				PowerLine:     "30 A @ 120 V",
				LoadInHours:   "1.5",
				Lifters:       "2+",
				Vehicle:       "Van + trailer",
				NeedsLine:     "Dedicated circuits, level floor",
				Highlight:     true,
				Sort:          2,
			},
			{
				Slug: "forest-floor", Name: "FOREST FLOOR", Tagline: "Outdoor",
				Description:   "Subs in a ground row on pads for coupling and throw, tops on the centre pair. Weather plan required.",
				BoxesLine:     "4 × 218 · 2 × MH2",
				CrowdLine:     "Up to 800",
				FootprintLine: "6.0 × 2.6 m",
				PowerLine:     "Gen ≥ 15 kVA",
				LoadInHours:   "2",
				Lifters:       "3+",
				Vehicle:       "Truck + trailer",
				NeedsLine:     "Generator, flat ground, cover",
				Sort:          3,
			},
		}
		if err := db.Create(&stacks).Error; err != nil {
			return fmt.Errorf("seed stacks: %w", err)
		}
	}

	db.Model(&models.ServiceInterval{}).Count(&count)
	if count == 0 {
		intervals := []models.ServiceInterval{
			{What: "Full rattle sweep + re-torque", EveryHours: "8", Sort: 1},
			{What: "Re-measure vs last curve", EveryHours: "20", Sort: 2},
			{What: "Cable loom inspection", EveryHours: "40", Sort: 3},
			{What: "Amp fans + filters cleaned", EveryHours: "100", Sort: 4},
		}
		if err := db.Create(&intervals).Error; err != nil {
			return fmt.Errorf("seed service intervals: %w", err)
		}
	}

	// Idempotent backfill — runs every boot, only writes when the cell is
	// empty. Series B models have a buildSteps array; this catches rows
	// that existed before that field was added.
	for slug, steps := range map[string]string{
		"jm": `["Plans and cut list","Waveguide printed","First cabinet built","First measurement"]`,
		"th": `["Design chosen","First cabinet built","First measurement"]`,
	} {
		var m models.Model
		if err := db.Where("slug = ?", slug).First(&m).Error; err != nil {
			continue
		}
		if len(m.BuildSteps) > 0 {
			continue
		}
		if err := db.Model(&m).Update("build_steps", datatypesJSON(steps)).Error; err != nil {
			return fmt.Errorf("backfill buildSteps for %s: %w", slug, err)
		}
	}

	// Idempotent backfill for the gear-catalog fields (kind, manufacturer,
	// heroSvg, sort). AutoMigrate's column defaults cover kind/hero_svg/
	// show_in_rig for existing rows; this fills manufacturer and the 218's
	// wide hero drawing, and gives the seed order. Gated on manufacturer
	// being empty (no column default, so "" reliably marks a pre-gear row)
	// so admin-set values are never clobbered.
	modelBackfill := map[string]map[string]any{
		"218": {"manufacturer": "Rodent Acoustics", "hero_svg": "wide", "sort": 1},
		"mh2": {"manufacturer": "Rodent Acoustics", "sort": 2},
		"jm":  {"manufacturer": "Rodent Acoustics", "sort": 1},
		"th":  {"manufacturer": "Rodent Acoustics", "sort": 2},
	}
	for slug, cols := range modelBackfill {
		var m models.Model
		if err := db.Where("slug = ?", slug).First(&m).Error; err != nil {
			continue
		}
		if m.Manufacturer != "" {
			continue
		}
		if err := db.Model(&m).Updates(cols).Error; err != nil {
			return fmt.Errorf("backfill gear fields for %s: %w", slug, err)
		}
	}

	db.Model(&models.SiteContent{}).Count(&count)
	if count == 0 {
		defaults := siteContentDefaults()
		batch := make([]models.SiteContent, 0, len(defaults))
		for k, v := range defaults {
			batch = append(batch, models.SiteContent{Key: k, Value: v})
		}
		if err := db.Create(&batch).Error; err != nil {
			return fmt.Errorf("seed site content: %w", err)
		}
	} else {
		// Idempotent backfill for keys added after the site was first
		// seeded. Never overwrites admin-set values — only inserts the
		// defaults that aren't already present.
		defaults := siteContentDefaults()
		var existing []string
		db.Model(&models.SiteContent{}).Pluck("key", &existing)
		have := make(map[string]bool, len(existing))
		for _, k := range existing {
			have[k] = true
		}
		var missing []models.SiteContent
		for k, v := range defaults {
			if !have[k] {
				missing = append(missing, models.SiteContent{Key: k, Value: v})
			}
		}
		if len(missing) > 0 {
			if err := db.Create(&missing).Error; err != nil {
				return fmt.Errorf("backfill site content: %w", err)
			}
		}
	}

	// Agreement PDF — always run on every boot. The function is a no-op
	// when the file already matches the embedded content; otherwise it
	// writes a fresh copy. The terms.agreementPdfUrl SiteContent key is
	// upserted only when the existing row is empty (admin-set URLs
	// aren't clobbered).
	agreementKey, err := seedAgreementPDF()
	if err != nil {
		return fmt.Errorf("seed agreement pdf: %w", err)
	}
	if agreementKey != "" {
		var existing models.SiteContent
		err := db.Where("key = ?", "terms.agreementPdfUrl").First(&existing).Error
		if err == gorm.ErrRecordNotFound {
			row := models.SiteContent{Key: "terms.agreementPdfUrl", Value: mustJSON("/api/v1/files/" + agreementKey)}
			if err := db.Create(&row).Error; err != nil {
				return fmt.Errorf("seed agreement url: %w", err)
			}
		}
	}

	// FAQ — first-boot seed. Idempotent: only runs if the table is empty,
	// so admin edits survive later boots.
	db.Model(&models.FaqItem{}).Count(&count)
	if count == 0 {
		faq := []models.FaqItem{
			{Question: "Will it play house?", Answer: "Yes. It's a point-source rig, not a genre. It was built for tekno and hits hardest there, but a good house kick sounds great on it too.", Open: true, Sort: 1},
			{Question: "What does it cost?", Answer: "For community and free parties: a contribution to the wear fund, and you help us load. For ticketed nights: a negotiated rate plus a small door percentage. Either way, ask; we'd rather the party happen.", Open: false, Sort: 2},
			{Question: "Can we hire it without you?", Answer: "No. The rig always travels with its own tech. That's how the boxes stay alive and how the night stays safe. Want to become that tech? Join the burrow.", Open: false, Sort: 3},
			{Question: "How loud is it?", Answer: "Louder than your room needs. We run it to the space, with limiters set and locked. If you want numbers, every box is measured and published.", Open: false, Sort: 4},
			{Question: "Are those the real thing?", Answer: "No, and that's the point. Every box comes with a Certificate of Inauthenticity. Measure them against anything you like.", Open: false, Sort: 5},
			{Question: "What power do we need?", Answer: "Depends on the stack. Each config on the stacks page lists its draw. Short version: dedicated circuits for audio, nothing else on them, or a generator of at least 30 kVA.", Open: false, Sort: 6},
			{Question: "Outdoors? What if it rains?", Answer: "Outdoors is our favourite. With a cover over the amp rack and a weather plan, yes. In real rain, the system gets covered or shut down. No \"one more track.\"", Open: false, Sort: 7},
			{Question: "Can our DJs use their own gear?", Answer: "Yes. Bring a mixer with a balanced master out and we'll patch into it. Booth monitors are included.", Open: false, Sort: 8},
			{Question: "Insurance?", Answer: "Our cover is for the rig, and your event's cover is for your event. Certificates on request. Every booking gets a one-page agreement.", Open: false, Sort: 9},
			{Question: "How much notice?", Answer: "Two weeks is comfortable. Less is sometimes possible. Ask anyway.", Open: false, Sort: 10},
			{Question: "How do we credit you?", Answer: "\"Sound by RDNT.\" Files and placement rules are in the promoter kit.", Open: false, Sort: 11},
		}
		if err := db.Create(&faq).Error; err != nil {
			return fmt.Errorf("seed faq: %w", err)
		}
	}
	return nil
}

// siteContentDefaults returns the first-boot values for every SiteContent
// key the templates read. The admin can override any of them via
// AdminContent; these are the values the public site shows until the
// operator has had a chance to set them.
func siteContentDefaults() map[string]string {
	// JSON-encode primitives as raw text (SiteContent.Value is text, not
	// datatypes.JSON — the content handler decodes whatever the caller sends).
	js := func(v any) string { b, _ := json.Marshal(v); return string(b) }
	return map[string]string{
		// Site-wide mode — "wip" shows the under-construction splash
		// (WipGate.vue) once per browser on full-chrome pages; "live"
		// takes it down. Flipped from /admin/content at launch. Mirrors
		// the seed in web/src/lib/content.ts.
		"site.mode":        js("wip"),
		"site.wip.heading": js("Still digging."),
		"site.wip.body":    js("The rig works — the burrow around it is still being built. Pages are being wired, measured and painted. Everything that's already here is real; have a look around."),
		"site.wip.button":  js("Come in anyway"),
		// Home page glance + booking notes — current reality: the Alto
		// monitor rig (700 W peak per top + 1000 W peak sub ≈ 2.4 kW),
		// one household circuit, one-hour load-in.
		"home.kw":         js("2.4"),
		"home.power.amps": js("15"),
		"home.access.m":   js("30"),
		"home.loadin.hrs": js("1"),
		// Booking terms
		"terms.cost.community": js("negotiated"),
		"terms.cost.ticketed":  js("negotiated + door percentage"),
		"terms.cancelDays":     js("14"),
		// FAQ
		"faq.kva":      js("30"),
		"faq.leadTime": js("2 weeks"),
		// Ear care
		"earcare.dba":       js("95"),
		"earcare.distanceM": js("10"),
		// Privacy
		"privacy.retentionMonths": js("12"),
		// Method page — measurement methodology
		"method.sweepSec":           js("5"),
		"method.sweepPasses":        js("4"),
		"method.driveVolts":         js("2.83"),
		"method.micDistanceM":       js("2"),
		"method.groundClearanceM":   js("5"),
		"method.gateMs":             js("5"),
		"method.groundplaneBelowHz": js("200"),
		"method.warmupMin":          js("15"),
		"method.driftVoidDb":        js("0.5"),
		"method.deviationDb":        js("2"),
		"method.peqBandsMax":        js("6"),
		"method.peqBoostMaxDb":      js("3"),
		"method.micCalDb":           js("0.5"),
		"method.micModel":           js("Dayton Audio EMM-6"),
		"method.interface":          js("Focusrite Scarlett 2i2"),
		"method.software":           js("Room EQ Wizard 5.20"),
		"method.calibrator":         js("Dayton Audio iMM-6C"),
		"method.impedanceJig":       js("Velleman K8044"),
		"method.repoUrl":            js("https://github.com/rodent-acoustics/method"),
		"method.repoLabel":          js("Method source"),
		// Kit page — assets; URLs empty by default (admin uploads later)
		"kit.zipUrl":           js(""),
		"kit.zipSize":          js(""),
		"kit.svgShortDarkUrl":  js(""),
		"kit.svgShortLightUrl": js(""),
		"kit.svgFullDarkUrl":   js(""),
		// Open-data section
		"data.licence":    js("CC BY-SA 4.0"),
		"data.licenceUrl": js("https://creativecommons.org/licenses/by-sa/4.0/"),
		"data.repoUrl":    js("https://github.com/rodent-acoustics"),
		// Crew page — next open measurement night; empty by default
		"crew.nextSession.date":  js(""),
		"crew.nextSession.topic": js(""),
		"crew.nextSession.note":  js("Sign up below for the location."),

		// ---- Long-form copy (G3: Tier 1) -----------------------------------
		// Home
		"home.hero.titleLine1":          js("Rodent"),
		"home.hero.titleLine2":          js("Acoustics"),
		"home.hero.lede":                js("A tekno sound system for parties in forests, warehouses and basements, including ones that aren't ours. Clone cabinets, measured one by one, presets published. Built by rodents."),
		"home.hero.pills":               js(`["Kelowna, BC","Point source","Every box measured"]`),
		"home.hero.ctaPrimary":          js("Bring it to your event"),
		"home.hero.ctaSecondary":        js("Scanned a box?"),
		"home.hero.figCaption":          js("Fig. 1 · Wheel-cone at 170 BPM"),
		"home.tapeText":                 js("UNLICENSED REPRODUCTIONS ▲ FULLY LICENSED RODENTS ▲ SUBTERRANEAN ACOUSTIC COMMUNICATION ▲ HANDLE WITH CHEEKS ▲ EVERY BOX MEASURED ▲"),
		"home.sections":                 js(`{"rig":"01 / THE RIG","plates":"02 / THE PLATES","log":"03 / BUILD LOG","data":"04 / OPEN DATA","book":"05 / BOOKING"}`),
		"home.glance":                   js(`[{"n":"2×","label":"Alto TX412 tops"},{"n":"1×","label":"Alto TS12S 12\" sub"}]`),
		"home.bookingForm.crowdOptions": js(`["Under 100","100–300","300+"]`),
		"home.bookingForm.powerOptions": js(`["Venue circuits","Generator","Not sure yet"]`),
		"home.dataSection.title":        js("Copy our homework"),
		"home.dataSection.lede":         js("Measurements, presets and stack diagrams, published as-is. Improve on them and send them back."),
		"home.dataSection.downloads":    js(`[{"label":"DSP presets, every box","fmt":".ZIP"},{"label":"Raw measurement files","fmt":".MDAT"},{"label":"Box data, machine-readable","fmt":".JSON"},{"label":"Stack diagrams","fmt":".SVG"},{"label":"Rig sheet for techs","fmt":".PDF"}]`),
		"home.bookingSection.title":     js("Book the rig"),
		"home.bookingSection.lede":      js("For crews, collectives and parties around the Okanagan. The rig always travels with its own tech: you get the boxes and the rodent who runs them."),
		"home.bookingSection.tipJar":    js("A tip jar for the wear fund keeps the drivers alive"),
		"home.scanSteps":                js(`[{"n":"01","title":"Find the plate","body":"Riveted under the spec plate on every cabinet."},{"n":"02","title":"See that box's curves","body":"Its measured response against the batch average and our target."},{"n":"03","title":"Take the preset","body":"The exact DSP correction running on it tonight, plus the raw file."}]`),
		// THE RIG section — lede + the status-group labels the dynamic
		// model cards are filed under. Groups with no visible models don't
		// render; statuses not listed here fall back to the raw status.
		"home.rigSection.lede": js("Series M is the bought-in monitor rig carrying the first nights. Series A is unlicensed reproductions of a well-known British reference design, being obtained. Series B is what the rodents are building themselves."),
		"home.rigGroups":       js(`{"in_service":"In service","coming_soon":"Coming soon","in_the_burrow":"In the burrow"}`),

		// Model page — per-series lede copy (gear models use their own
		// description instead).
		"model.seriesA.blurb": js(`Unlicensed reproductions of a well-known design, being obtained. Every box gets measured one by one when it lands, because "identical" will turn out to be a generous word.`),
		"model.seriesB.blurb": js("Being built in the burrow. Progress, photos and the first measurement land here as they happen."),
		"model.seriesM.blurb": js("The bought-in monitor rig: a pair of Alto TX412 tops over a TS12S sub. It's what nights run on while the clone boxes are being obtained."),

		// About
		"about.lede.p1":        js("Some rodents talk to each other by drumming their feet on the ground."),
		"about.lede.p2":        js("There's a whole chapter on it in the scientific literature: subterranean acoustic communication. We do the same thing, just louder, at 170 BPM. The big boxes are being obtained; for now a pair of Alto tops and a 12-inch sub carry the night."),
		"about.shortStory.h2":  js("The short story"),
		"about.shortStory.p1":  js("A rodent in Kelowna wanted to hear tekno played properly, and nobody around had the rig for it. So the rodent started assembling one: unlicensed reproductions of a well-known design are being obtained, and a small bought-in monitor rig covers the first nights."),
		"about.shortStory.p2":  js("Next, the rodents start building their own boxes. That's Series B."),
		"about.timeline":       js(`[{"when":"2026","label":"The burrow starts. Monitor rig: 2× Alto TX412 tops, 1× TS12S sub.","kind":"past"},{"when":"Now","label":"Series A boxes being obtained. Every one gets measured when it lands.","kind":"current"},{"when":"Next","label":"First Series B box built in the burrow.","kind":"future"}]`),
		"about.burrowRules.h2": js("How the burrow works"),
		"about.burrowRules":    js(`[{"title":"Measure everything","body":"and publish it, warts included."},{"title":"Be honest about what it is","body":"Clones are clones. They come with a certificate saying so."},{"title":"Parties first","body":"Community and free nights get the rig before anyone's budget does."},{"title":"The rig travels with its tech","body":"That's how the boxes, and the night, stay in one piece."},{"title":"Look after the crowd","body":"Loud is the point. Ears matter too."}]`),
		"about.wantIn.title":   js("Want in?"),

		// Terms
		"terms.kicker":            js("Booking terms · Rev A"),
		"terms.heading":           js("The deal"),
		"terms.lede":              js("Plain-language version of the one-page agreement every booking signs. If this page and the signed agreement ever disagree, the signed one wins."),
		"terms.shortVersion.h2":   js("The short version"),
		"terms.shortVersion":      js(`[{"lead":"No dry hire.","body":"The rig comes with its tech."},{"lead":"You provide","body":"power, ground, cover and two lifters."},{"lead":"The tech's call","body":"on volume, safety and weather is final."},{"lead":"Damage beyond normal wear","body":"is on the event."}]`),
		"terms.articles":          js(`[{"title":"The rig travels with its tech","body":"Rodent Acoustics supplies the system and at least one tech from load-in to load-out. Only our tech operates the amps, DSP and limiters. No dry hire, ever."},{"title":"What the event provides","body":"Power as listed for the chosen stack config, on circuits used only by audio. A flat, dry, level spot for each stack, a covered spot for the amp rack, two lifters for each load, and vehicle access to the stack position."},{"title":"Safety, volume, weather","body":"Our tech can turn the system down, pause it, or shut it off at any time, for safety, crowd, weather or neighbour reasons. That call isn't up for negotiation on the night. In rain, the rig gets covered or stops."},{"title":"Damage & loss","body":"Normal wear and tear is ours; that's what the wear fund is for. Damage or loss caused by attendees, spilled drinks, unsafe power, or ignoring the tech is the event's to cover, at repair or replacement cost. Every box is photographed and its serial logged at load-in."},{"title":"Insurance & permissions","body":"Our insurance covers the rig. The event's covers the event, the venue and the people. The event is responsible for its own permission to use the space, from the venue or landowner."},{"title":"Cost & cancellation","body":"Community and free nights: a wear fund contribution. Ticketed nights: a negotiated rate plus a small door percentage. Cancel with enough notice and there's nothing to pay. Inside the cancellation window, the deposit is non-refundable. Cancelled for weather on the night: no charge."},{"title":"Credit & photos","body":"Credit the rig as \"Sound by RDNT\" using the promoter kit. We may post photos of the rig itself, never faces without permission, and never the event's location or date."}]`),
		"terms.agreementPdfUrl":   js(""),
		"terms.agreementPdfLabel": js("Agreement PDF ↓"),
		"terms.footerNote":        js("A plain-language summary, not legal advice. The signed agreement is what counts."),

		// Privacy
		"privacy.kicker":   js("Privacy · Rev A"),
		"privacy.heading":  js("Nothing to harvest"),
		"privacy.lede":     js("We're rodents, not a data broker. This site is static files. Here's everything it does with information about you, which isn't much."),
		"privacy.pillars":  js(`[{"title":"No trackers","body":"No analytics, no pixels, no ad scripts."},{"title":"No cookies","body":"So there's no banner to click through."},{"title":"No access logs","body":"The server doesn't record who visits."},{"title":"Self-hosted","body":"Fonts and scripts load from here, not third parties."}]`),
		"privacy.sections": js(`[{"title":"The booking and crew forms","body":"What you type (crew or event name, date, crowd size, power, your handle, how to reach you, notes) is sent to one inbox, booking@rodentacoustics.ca, and read only by the rodents who run the rig. It's never sold, shared or added to a mailing list."},{"title":"How long we keep it","body":"Booking emails are deleted a few months after the event. Crew sign-ups stay until you ask to be removed. We don't ask where the event is in the form, and we'd rather you didn't put it there."},{"title":"The scanner","body":"The scan page uses your camera only after you tap Start, decodes on your phone, and sends nothing anywhere. Typing a serial is checked in the page itself."},{"title":"What we publish about the rig","body":"Box measurements, hours run, repairs and what the wear fund bought. Never where or when the rig played, who booked it, or who tipped."},{"title":"Photos","body":"We post pictures of boxes, not people. If you're recognisable in something we posted and want it gone, tell us and it's gone."},{"title":"Delete me","body":"Email privacy@rodentacoustics.ca and we'll delete anything we have from you and confirm when it's done."}]`),

		// Ear care
		"earcare.kicker":             js("Ear care"),
		"earcare.heading":            js("Your ears, our subs"),
		"earcare.lede":               js("The rig is loud on purpose. Hearing damage is permanent, and it happens quietly. Here's how to dance all night and still hear the birds on the way home."),
		"earcare.freePlugs.title":    js("Free earplugs"),
		"earcare.freePlugs.body":     js("In the jar on the amp rack case, every night. Take two pairs, give one away."),
		"earcare.exposure.title":     js("Louder = less time"),
		"earcare.exposure.intro":     js("Recommended daily exposure limits from NIOSH: every +3 dB halves the safe time. A loud dancefloor sits well up this table."),
		"earcare.exposure.table":     js(`[{"dba":"85 dBA","hours":"8 hours","warn":false},{"dba":"91 dBA","hours":"2 hours","warn":false},{"dba":"97 dBA","hours":"30 minutes","warn":false},{"dba":"100 dBA","hours":"15 minutes","warn":true},{"dba":"106 dBA","hours":"under 4 minutes","warn":true}]`),
		"earcare.exposure.foot":      js("At the mix position we aim for {dba} dBA averaged over 15 minutes. Near the subs it's more."),
		"earcare.onTheNight.title":   js("On the night"),
		"earcare.onTheNight.items":   js(`[{"lead":"Plugs in before it gets loud,","body":"not after your ears start ringing."},{"lead":"Don't hug the stack.","body":"Stay out of the taped zone, {distance} m in front of the subs."},{"lead":"Take breaks","body":"away from the floor. Ten quiet minutes every hour or so helps."},{"lead":"Ringing or muffled ears","body":"mean you've had enough for tonight. Move back and plug up."},{"lead":"Regular?","body":"Get flat-response musician's plugs. They make it sound better, not just quieter."}]`),
		"earcare.forPromoters.title": js("For promoters"),
		"earcare.forPromoters.body":  js("Plan a quiet zone away from the stack, somewhere to sit and talk. We'll help you place it on the stack plan."),
		"earcare.kids.title":         js("Kids & dogs"),
		"earcare.kids.body":          js("Their ears are more sensitive than yours. Proper earmuffs or keep them well back from the stack."),
		"earcare.stillRinging.title": js("Still ringing tomorrow?"),
		"earcare.stillRinging.body":  js("If it hasn't faded after a day or two, see a doctor or an audiologist. Earlier is better."),

		// Found (404)
		"found.heading":       js("This box doesn't exist. Neither does its authenticity."),
		"found.lede":          js("The rodent responsible has been notified and is running in a wheel about it."),
		"found.callout.title": js("Found one of our boxes somewhere odd?"),
		"found.callout.body":  js("For sale online, in a stranger's van, under a bridge. Send the serial and a photo. Every unit is on the public register, so they're traceable."),
		"found.email":         js("found@rodentacoustics.ca"),

		// Method — extras
		"method.theKit.h2":           js("The kit"),
		"method.theKitRows":          js(`[{"label":"Mic","value":"{micModel}, individually calibrated"},{"label":"Interface","value":"{interface}, loopback timing ref"},{"label":"Software","value":"{software}"},{"label":"SPL reference","value":"{calibrator}, 94 dB @ 1 kHz"},{"label":"Impedance","value":"{impedanceJig}"},{"label":"Sweep","value":"{sweepSec} s log sweep, {sweepPasses} passes averaged"}]`),
		"method.groundPlane.diagram": js("subs"),
		"method.groundPlane.caption": js("Tops are measured at {micDistanceM} m on a stand, gated at {gateMs} ms. Ground-plane for anything under {groundplaneBelowHz} Hz."),
		"method.groundPlane.note":    js("Open ground · nothing within {groundClearanceM} m"),
		"method.groundPlane.mic":     js("{micDistanceM} m, on axis"),
		"method.procedure.h2":        js("The procedure"),
		"method.procedureSteps":      js(`[{"title":"Warm up","body":"Pink noise at moderate level for {warmupMin} min so the suspensions settle."},{"title":"Same spot, every box","body":"Box on marks, mic on marks. Position is photographed per session."},{"title":"Calibrate level","body":"Calibrator on the mic before and after. A drift over {driftVoidDb} dB voids the session."},{"title":"Sweep","body":"{sweepPasses} passes averaged, same drive voltage for every box: {driveVolts} V."},{"title":"Impedance","body":"Separate sweep. Tuning (Fb) is read from the impedance dip, not the SPL curve."},{"title":"Export & commit","body":"Raw .mdat plus text exports go into the repo. The site rebuilds from them."}]`),
		"method.presetRules.h2":      js("How presets are made"),
		"method.presetRules":         js(`[{"body":"The base preset is tuned on the batch average toward the target curve."},{"body":"Per-box correction only where a unit strays more than ±{deviationDb} dB from the batch average."},{"body":"At most {peqBandsMax} PEQ bands per box. No boost greater than {peqBoostMaxDb} dB. Cuts are preferred over boosts."},{"body":"Limiters are set from the driver data and amp voltage, never by ear."}]`),
		"method.limits.title":        js("What this isn't"),
		"method.limits":              js(`["Not anechoic. Ground reflections and weather leave their mark.","Mic calibration is good to about ±{micCalDb} dB.","Box-to-box comparisons are solid; absolute numbers less so.","Found a mistake? Open an issue. We'll fix it and credit you in the log."]`),
		"method.footer.h2":           js("Repeat it yourself"),
		"method.footer.files":        js("Raw files ↓"),

		// Kit
		"kit.kicker":           js("Promoter kit"),
		"kit.heading":          js("Credit the rodents"),
		"kit.lede":             js("Running the rig at your night? Everything you need to put us on the poster properly is here."),
		"kit.lockups":          js(`[{"label":"Short · on dark"},{"label":"Short · on light"},{"label":"Full name · on dark"}]`),
		"kit.whereItGoes.h2":   js("Where it goes"),
		"kit.whereItGoes.body": js("Bottom of the poster, with the info and the credits. Not in the headline, since it's your night. One lockup, at least 24 px tall on a phone story."),
		"kit.do.h2":            js("Do"),
		"kit.do":               js(`["Use the files as supplied","\"Sound by RDNT\" or \"Sound by Rodent Acoustics\"","Tag the rig's account in posts","Keep clear space of one \"R\" around it"]`),
		"kit.dont.h2":          js("Don't"),
		"kit.dont":             js(`["Stretch, outline or re-letter it","Recolour it outside purple, white or black","Name any speaker brand next to it","Put the event's location in the same post as the credit, if the location's secret"]`),
		"kit.examplePoster":    js(`{"title":"Your night","lineup":["Lineup one","Lineup two","Lineup three"],"date":"Sat 21 Jun · doors 22:00"}`),
		"kit.blurb.title":      js("Copy-paste blurb"),
		"kit.blurb.body":       js("Sound by Rodent Acoustics: a point-source tekno rig out of Kelowna. Every box measured, every preset published. Unlicensed reproductions, fully licensed rodents."),
		"kit.blurb.short":      js("Short version for socials and story stickers: \"Sound by RDNT\"."),
		"kit.colours.h2":       js("Colours & type"),
		"kit.colours.body":     js("Big Shoulders Stencil (marks) · Big Shoulders Display (headlines) · IBM Plex Mono (everything else). All free on Google Fonts."),
		"kit.photos.h2":        js("Rig photos · no faces, no locations"),

		// Crew
		"crew.heading":                 js("Join the burrow"),
		"crew.lede":                    js("A rig this size needs more than one rodent. No experience needed for most of it. You get in free, you learn things, and you get a job at the party instead of standing around."),
		"crew.roles":                   js(`[{"title":"LIFTER","subtitle":"No experience","body":"Load-in and load-out. Two people per box, every time. Straps, cases, cable runs.","youGet":"You get: entry, a crew shirt, the satisfaction of a perfect stack.","available":true},{"title":"TECH IN TRAINING","subtitle":"Curious is enough","body":"Learn the signal chain, the DSP, limiters, power. Shadow the tech, then run a set.","youGet":"You get: the skills to run any rig, not just this one.","available":true},{"title":"MEASUREMENT NERD","subtitle":"REW, or want to learn it","body":"Help measure boxes, crunch the data, and argue about target curves.","youGet":"You get: credit in the log and on the box pages.","available":true},{"title":"BUILDER","subtitle":"Series B · soon","body":"Woodwork, finishing and wiring for the burrow-built boxes. Cut lists and jigs provided.","youGet":"You get: your name inside a cabinet. Literally.","available":false}]`),
		"crew.measurementNights.h2":    js("Open measurement nights"),
		"crew.measurementNights.title": js("Come measure a box"),
		"crew.measurementNights.lede":  js("Every so often we drag boxes into a field and measure them. Bring a laptop or just come watch. You'll leave knowing more about loudspeakers than you meant to."),
		"crew.burrowRules.h2":          js("Burrow rules"),
		"crew.burrowRules":             js(`["Whoever is running the rig is sober while running it.","Two people per lift. Nobody hero-lifts an 18.","The tech's call on volume, weather or safety is final.","Look after the crowd, and look after each other.","What happens at the party stays off the rig's socials."]`),
	}
}

func mustJSON(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return ""
	}
	return string(b)
}

// seedAgreementPDF writes the embedded agreement PDF into the uploads
// directory (creating it if needed) and returns the random key it was
// stored under. Returns "" if a file matching the embedded content
// already exists, in which case the SiteContent backfill above will
// link to whichever file the admin is using.
func seedAgreementPDF() (string, error) {
	if len(files.AgreementPDF) == 0 {
		return "", nil
	}
	wd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	upDir := filepath.Join(wd, "uploads")
	if err := os.MkdirAll(upDir, 0o755); err != nil {
		return "", err
	}
	// Stable filename so the link doesn't churn if the seed runs again.
	dst := filepath.Join(upDir, "agreement.pdf")
	if existing, err := os.ReadFile(dst); err == nil && len(existing) == len(files.AgreementPDF) {
		return "agreement.pdf", nil
	}
	if err := os.WriteFile(dst, files.AgreementPDF, 0o644); err != nil {
		return "", err
	}
	return "agreement.pdf", nil
}
