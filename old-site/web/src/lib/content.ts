// Site content composable — same pattern as register.ts. Seeded with real
// default values for every key the templates read, so the public site is
// never blank and never shows placeholder text. The first view to call
// useContent() kicks off GET /api/v1/content and the ref swaps to live
// values on success (admin overrides via AdminContent).
import { ref } from "vue";
import { fetchContent } from "./api";

/** Real defaults — these are the values the public site shows on first
 *  boot, before the admin has had a chance to override anything. The
 *  admin can edit any of them via AdminContent; the API response, when
 *  it arrives, replaces (or shadows) the seed. */
const seed: Record<string, unknown> = {
  // Site-wide mode — "wip" shows the under-construction splash once per
  // browser (dismissible) on full-chrome pages; "live" takes it down.
  // Flipped from /admin/content at launch, no redeploy. WipGate.vue reads
  // these; the decision logic is in lib/wip.ts.
  "site.mode": "wip",
  "site.wip.heading": "Still digging.",
  "site.wip.body":
    "The rig works — the burrow around it is still being built. Pages are being wired, measured and painted. Everything that's already here is real; have a look around.",
  "site.wip.button": "Come in anyway",
  // Home page glance + booking notes — current reality: the Alto monitor
  // rig (2× TX412 + TS12S ≈ 2.4 kW peak), one household circuit, 1 hr in.
  "home.kw": "2.4",
  "home.power.amps": "15",
  "home.access.m": "30",
  "home.loadin.hrs": "1",
  // Booking terms
  "terms.cost.community": "negotiated",
  "terms.cost.ticketed": "negotiated + door percentage",
  "terms.cancelDays": "14",
  // FAQ
  "faq.kva": "30",
  "faq.leadTime": "2 weeks",
  // Ear care
  "earcare.dba": "95",
  "earcare.distanceM": "10",
  // Privacy
  "privacy.retentionMonths": "12",
  // Method page — measurement methodology
  "method.sweepSec": "5",
  "method.sweepPasses": "4",
  "method.driveVolts": "2.83",
  "method.micDistanceM": "2",
  "method.groundClearanceM": "5",
  "method.gateMs": "5",
  "method.groundplaneBelowHz": "200",
  "method.warmupMin": "15",
  "method.driftVoidDb": "0.5",
  "method.deviationDb": "2",
  "method.peqBandsMax": "6",
  "method.peqBoostMaxDb": "3",
  "method.micCalDb": "0.5",
  "method.micModel": "Dayton Audio EMM-6",
  "method.interface": "Focusrite Scarlett 2i2",
  "method.software": "Room EQ Wizard 5.20",
  "method.calibrator": "Dayton Audio iMM-6C",
  "method.impedanceJig": "Velleman K8044",
  "method.repoUrl": "https://github.com/rodent-acoustics/method",
  "method.repoLabel": "Method source",
  // Kit page — assets; URLs empty by default (admin uploads later)
  "kit.zipUrl": "",
  "kit.zipSize": "",
  "kit.svgShortDarkUrl": "",
  "kit.svgShortLightUrl": "",
  "kit.svgFullDarkUrl": "",
  // Open-data section
  "data.licence": "CC BY-SA 4.0",
  "data.licenceUrl": "https://creativecommons.org/licenses/by-sa/4.0/",
  "data.repoUrl": "https://github.com/rodent-acoustics",
  // Crew page — next open measurement night; empty by default
  "crew.nextSession.date": "",
  "crew.nextSession.topic": "",
  "crew.nextSession.note": "Sign up below for the location.",

  // ---- Long-form copy (matches Go store/siteContentDefaults) -----------
  // Home
  "home.hero.titleLine1": "Rodent",
  "home.hero.titleLine2": "Acoustics",
  "home.hero.lede":
    "A tekno sound system for parties in forests, warehouses and basements, including ones that aren't ours. Clone cabinets, measured one by one, presets published. Built by rodents.",
  "home.hero.pills": `["Kelowna, BC","Point source","Every box measured"]`,
  "home.hero.ctaPrimary": "Bring it to your event",
  "home.hero.ctaSecondary": "Scanned a box?",
  "home.hero.figCaption": "Fig. 1 · Wheel-cone at 170 BPM",
  "home.tapeText":
    "UNLICENSED REPRODUCTIONS ▲ FULLY LICENSED RODENTS ▲ SUBTERRANEAN ACOUSTIC COMMUNICATION ▲ HANDLE WITH CHEEKS ▲ EVERY BOX MEASURED ▲",
  "home.sections": `{"rig":"01 / THE RIG","plates":"02 / THE PLATES","log":"03 / BUILD LOG","data":"04 / OPEN DATA","book":"05 / BOOKING"}`,
  "home.glance": `[{"n":"2×","label":"Alto TX412 tops"},{"n":"1×","label":"Alto TS12S 12\\" sub"}]`,
  "home.bookingForm.crowdOptions": `["Under 100","100–300","300+"]`,
  "home.bookingForm.powerOptions": `["Venue circuits","Generator","Not sure yet"]`,
  "home.dataSection.title": "Copy our homework",
  "home.dataSection.lede": "Measurements, presets and stack diagrams, published as-is. Improve on them and send them back.",
  "home.dataSection.downloads": `[{"label":"DSP presets, every box","fmt":".ZIP"},{"label":"Raw measurement files","fmt":".MDAT"},{"label":"Box data, machine-readable","fmt":".JSON"},{"label":"Stack diagrams","fmt":".SVG"},{"label":"Rig sheet for techs","fmt":".PDF"}]`,
  "home.bookingSection.title": "Book the rig",
  "home.bookingSection.lede": "For crews, collectives and parties around the Okanagan. The rig always travels with its own tech: you get the boxes and the rodent who runs them.",
  "home.bookingSection.tipJar": "A tip jar for the wear fund keeps the drivers alive",
  "home.scanSteps": `[{"n":"01","title":"Find the plate","body":"Riveted under the spec plate on every cabinet."},{"n":"02","title":"See that box's curves","body":"Its measured response against the batch average and our target."},{"n":"03","title":"Take the preset","body":"The exact DSP correction running on it tonight, plus the raw file."}]`,
  // THE RIG — lede + status-group labels for the dynamic model cards
  // (matches Go store/siteContentDefaults).
  "home.rigSection.lede": "Series M is the bought-in monitor rig carrying the first nights. Series A is unlicensed reproductions of a well-known British reference design, being obtained. Series B is what the rodents are building themselves.",
  "home.rigGroups": `{"in_service":"In service","coming_soon":"Coming soon","in_the_burrow":"In the burrow"}`,

  // Model page — per-series lede copy (gear models use their own
  // description instead; a speaker with no series key falls back to its
  // description too).
  "model.seriesA.blurb": `Unlicensed reproductions of a well-known design, being obtained. Every box gets measured one by one when it lands, because "identical" will turn out to be a generous word.`,
  "model.seriesB.blurb": "Being built in the burrow. Progress, photos and the first measurement land here as they happen.",
  "model.seriesM.blurb": "The bought-in monitor rig: a pair of Alto TX412 tops over a TS12S sub. It's what nights run on while the clone boxes are being obtained.",

  // About
  "about.lede.p1": "Some rodents talk to each other by drumming their feet on the ground.",
  "about.lede.p2": "There's a whole chapter on it in the scientific literature: subterranean acoustic communication. We do the same thing, just louder, at 170 BPM. The big boxes are being obtained; for now a pair of Alto tops and a 12-inch sub carry the night.",
  "about.shortStory.h2": "The short story",
  "about.shortStory.p1": "A rodent in Kelowna wanted to hear tekno played properly, and nobody around had the rig for it. So the rodent started assembling one: unlicensed reproductions of a well-known design are being obtained, and a small bought-in monitor rig covers the first nights.",
  "about.shortStory.p2": "Next, the rodents start building their own boxes. That's Series B.",
  "about.timeline": `[{"when":"2026","label":"The burrow starts. Monitor rig: 2× Alto TX412 tops, 1× TS12S sub.","kind":"past"},{"when":"Now","label":"Series A boxes being obtained. Every one gets measured when it lands.","kind":"current"},{"when":"Next","label":"First Series B box built in the burrow.","kind":"future"}]`,
  "about.burrowRules.h2": "How the burrow works",
  "about.burrowRules": `[{"title":"Measure everything","body":"and publish it, warts included."},{"title":"Be honest about what it is","body":"Clones are clones. They come with a certificate saying so."},{"title":"Parties first","body":"Community and free nights get the rig before anyone's budget does."},{"title":"The rig travels with its tech","body":"That's how the boxes, and the night, stay in one piece."},{"title":"Look after the crowd","body":"Loud is the point. Ears matter too."}]`,
  "about.wantIn.title": "Want in?",

  // Terms
  "terms.kicker": "Booking terms · Rev A",
  "terms.heading": "The deal",
  "terms.lede": "Plain-language version of the one-page agreement every booking signs. If this page and the signed agreement ever disagree, the signed one wins.",
  "terms.shortVersion.h2": "The short version",
  "terms.shortVersion": `[{"lead":"No dry hire.","body":"The rig comes with its tech."},{"lead":"You provide","body":"power, ground, cover and two lifters."},{"lead":"The tech's call","body":"on volume, safety and weather is final."},{"lead":"Damage beyond normal wear","body":"is on the event."}]`,
  "terms.articles": `[{"title":"The rig travels with its tech","body":"Rodent Acoustics supplies the system and at least one tech from load-in to load-out. Only our tech operates the amps, DSP and limiters. No dry hire, ever."},{"title":"What the event provides","body":"Power as listed for the chosen stack config, on circuits used only by audio. A flat, dry, level spot for each stack, a covered spot for the amp rack, two lifters for each load, and vehicle access to the stack position."},{"title":"Safety, volume, weather","body":"Our tech can turn the system down, pause it, or shut it off at any time, for safety, crowd, weather or neighbour reasons. That call isn't up for negotiation on the night. In rain, the rig gets covered or stops."},{"title":"Damage & loss","body":"Normal wear and tear is ours; that's what the wear fund is for. Damage or loss caused by attendees, spilled drinks, unsafe power, or ignoring the tech is the event's to cover, at repair or replacement cost. Every box is photographed and its serial logged at load-in."},{"title":"Insurance & permissions","body":"Our insurance covers the rig. The event's covers the event, the venue and the people. The event is responsible for its own permission to use the space, from the venue or landowner."},{"title":"Cost & cancellation","body":"Community and free nights: a wear fund contribution. Ticketed nights: a negotiated rate plus a small door percentage. Cancel with enough notice and there's nothing to pay. Inside the cancellation window, the deposit is non-refundable. Cancelled for weather on the night: no charge."},{"title":"Credit & photos","body":"Credit the rig as \\"Sound by RDNT\\" using the promoter kit. We may post photos of the rig itself, never faces without permission, and never the event's location or date."}]`,
  "terms.agreementPdfUrl": "",
  "terms.agreementPdfLabel": "Agreement PDF ↓",
  "terms.footerNote": "A plain-language summary, not legal advice. The signed agreement is what counts.",

  // Privacy
  "privacy.kicker": "Privacy · Rev A",
  "privacy.heading": "Nothing to harvest",
  "privacy.lede": "We're rodents, not a data broker. This site is static files. Here's everything it does with information about you, which isn't much.",
  "privacy.pillars": `[{"title":"No trackers","body":"No analytics, no pixels, no ad scripts."},{"title":"No cookies","body":"So there's no banner to click through."},{"title":"No access logs","body":"The server doesn't record who visits."},{"title":"Self-hosted","body":"Fonts and scripts load from here, not third parties."}]`,
  "privacy.sections": `[{"title":"The booking and crew forms","body":"What you type (crew or event name, date, crowd size, power, your handle, how to reach you, notes) is sent to one inbox, booking@rodentacoustics.ca, and read only by the rodents who run the rig. It's never sold, shared or added to a mailing list."},{"title":"How long we keep it","body":"Booking emails are deleted a few months after the event. Crew sign-ups stay until you ask to be removed. We don't ask where the event is in the form, and we'd rather you didn't put it there."},{"title":"The scanner","body":"The scan page uses your camera only after you tap Start, decodes on your phone, and sends nothing anywhere. Typing a serial is checked in the page itself."},{"title":"What we publish about the rig","body":"Box measurements, hours run, repairs and what the wear fund bought. Never where or when the rig played, who booked it, or who tipped."},{"title":"Photos","body":"We post pictures of boxes, not people. If you're recognisable in something we posted and want it gone, tell us and it's gone."},{"title":"Delete me","body":"Email privacy@rodentacoustics.ca and we'll delete anything we have from you and confirm when it's done."}]`,

  // Ear care
  "earcare.kicker": "Ear care",
  "earcare.heading": "Your ears, our subs",
  "earcare.lede": "The rig is loud on purpose. Hearing damage is permanent, and it happens quietly. Here's how to dance all night and still hear the birds on the way home.",
  "earcare.freePlugs.title": "Free earplugs",
  "earcare.freePlugs.body": "In the jar on the amp rack case, every night. Take two pairs, give one away.",
  "earcare.exposure.title": "Louder = less time",
  "earcare.exposure.intro": "Recommended daily exposure limits from NIOSH: every +3 dB halves the safe time. A loud dancefloor sits well up this table.",
  "earcare.exposure.table": `[{"dba":"85 dBA","hours":"8 hours","warn":false},{"dba":"91 dBA","hours":"2 hours","warn":false},{"dba":"97 dBA","hours":"30 minutes","warn":false},{"dba":"100 dBA","hours":"15 minutes","warn":true},{"dba":"106 dBA","hours":"under 4 minutes","warn":true}]`,
  "earcare.exposure.foot": "At the mix position we aim for {dba} dBA averaged over 15 minutes. Near the subs it's more.",
  "earcare.onTheNight.title": "On the night",
  "earcare.onTheNight.items": `[{"lead":"Plugs in before it gets loud,","body":"not after your ears start ringing."},{"lead":"Don't hug the stack.","body":"Stay out of the taped zone, {distance} m in front of the subs."},{"lead":"Take breaks","body":"away from the floor. Ten quiet minutes every hour or so helps."},{"lead":"Ringing or muffled ears","body":"mean you've had enough for tonight. Move back and plug up."},{"lead":"Regular?","body":"Get flat-response musician's plugs. They make it sound better, not just quieter."}]`,
  "earcare.forPromoters.title": "For promoters",
  "earcare.forPromoters.body": "Plan a quiet zone away from the stack, somewhere to sit and talk. We'll help you place it on the stack plan.",
  "earcare.kids.title": "Kids & dogs",
  "earcare.kids.body": "Their ears are more sensitive than yours. Proper earmuffs or keep them well back from the stack.",
  "earcare.stillRinging.title": "Still ringing tomorrow?",
  "earcare.stillRinging.body": "If it hasn't faded after a day or two, see a doctor or an audiologist. Earlier is better.",

  // Found
  "found.heading": "This box doesn't exist. Neither does its authenticity.",
  "found.lede": "The rodent responsible has been notified and is running in a wheel about it.",
  "found.callout.title": "Found one of our boxes somewhere odd?",
  "found.callout.body": "For sale online, in a stranger's van, under a bridge. Send the serial and a photo. Every unit is on the public register, so they're traceable.",
  "found.email": "found@rodentacoustics.ca",

  // Method
  "method.theKit.h2": "The kit",
  "method.theKitRows": `[{"label":"Mic","value":"{micModel}, individually calibrated"},{"label":"Interface","value":"{interface}, loopback timing ref"},{"label":"Software","value":"{software}"},{"label":"SPL reference","value":"{calibrator}, 94 dB @ 1 kHz"},{"label":"Impedance","value":"{impedanceJig}"},{"label":"Sweep","value":"{sweepSec} s log sweep, {sweepPasses} passes averaged"}]`,
  "method.groundPlane.diagram": "subs",
  "method.groundPlane.caption": "Tops are measured at {micDistanceM} m on a stand, gated at {gateMs} ms. Ground-plane for anything under {groundplaneBelowHz} Hz.",
  "method.groundPlane.note": "Open ground · nothing within {groundClearanceM} m",
  "method.groundPlane.mic": "{micDistanceM} m, on axis",
  "method.procedure.h2": "The procedure",
  "method.procedureSteps": `[{"title":"Warm up","body":"Pink noise at moderate level for {warmupMin} min so the suspensions settle."},{"title":"Same spot, every box","body":"Box on marks, mic on marks. Position is photographed per session."},{"title":"Calibrate level","body":"Calibrator on the mic before and after. A drift over {driftVoidDb} dB voids the session."},{"title":"Sweep","body":"{sweepPasses} passes averaged, same drive voltage for every box: {driveVolts} V."},{"title":"Impedance","body":"Separate sweep. Tuning (Fb) is read from the impedance dip, not the SPL curve."},{"title":"Export & commit","body":"Raw .mdat plus text exports go into the repo. The site rebuilds from them."}]`,
  "method.presetRules.h2": "How presets are made",
  "method.presetRules": `[{"body":"The base preset is tuned on the batch average toward the target curve."},{"body":"Per-box correction only where a unit strays more than ±{deviationDb} dB from the batch average."},{"body":"At most {peqBandsMax} PEQ bands per box. No boost greater than {peqBoostMaxDb} dB. Cuts are preferred over boosts."},{"body":"Limiters are set from the driver data and amp voltage, never by ear."}]`,
  "method.limits.title": "What this isn't",
  "method.limits": `["Not anechoic. Ground reflections and weather leave their mark.","Mic calibration is good to about ±{micCalDb} dB.","Box-to-box comparisons are solid; absolute numbers less so.","Found a mistake? Open an issue. We'll fix it and credit you in the log."]`,
  "method.footer.h2": "Repeat it yourself",
  "method.footer.files": "Raw files ↓",

  // Kit
  "kit.kicker": "Promoter kit",
  "kit.heading": "Credit the rodents",
  "kit.lede": "Running the rig at your night? Everything you need to put us on the poster properly is here.",
  "kit.lockups": `[{"label":"Short · on dark"},{"label":"Short · on light"},{"label":"Full name · on dark"}]`,
  "kit.whereItGoes.h2": "Where it goes",
  "kit.whereItGoes.body": "Bottom of the poster, with the info and the credits. Not in the headline, since it's your night. One lockup, at least 24 px tall on a phone story.",
  "kit.do.h2": "Do",
  "kit.do": `["Use the files as supplied","\\"Sound by RDNT\\" or \\"Sound by Rodent Acoustics\\"","Tag the rig's account in posts","Keep clear space of one \\"R\\" around it"]`,
  "kit.dont.h2": "Don't",
  "kit.dont": `["Stretch, outline or re-letter it","Recolour it outside purple, white or black","Name any speaker brand next to it","Put the event's location in the same post as the credit, if the location's secret"]`,
  "kit.examplePoster": `{"title":"Your night","lineup":["Lineup one","Lineup two","Lineup three"],"date":"Sat 21 Jun · doors 22:00"}`,
  "kit.blurb.title": "Copy-paste blurb",
  "kit.blurb.body": "Sound by Rodent Acoustics: a point-source tekno rig out of Kelowna. Every box measured, every preset published. Unlicensed reproductions, fully licensed rodents.",
  "kit.blurb.short": "Short version for socials and story stickers: \"Sound by RDNT\".",
  "kit.colours.h2": "Colours & type",
  "kit.colours.body": "Big Shoulders Stencil (marks) · Big Shoulders Display (headlines) · IBM Plex Mono (everything else). All free on Google Fonts.",
  "kit.photos.h2": "Rig photos · no faces, no locations",

  // Crew
  "crew.heading": "Join the burrow",
  "crew.lede": "A rig this size needs more than one rodent. No experience needed for most of it. You get in free, you learn things, and you get a job at the party instead of standing around.",
  "crew.roles": `[{"title":"LIFTER","subtitle":"No experience","body":"Load-in and load-out. Two people per box, every time. Straps, cases, cable runs.","youGet":"You get: entry, a crew shirt, the satisfaction of a perfect stack.","available":true},{"title":"TECH IN TRAINING","subtitle":"Curious is enough","body":"Learn the signal chain, the DSP, limiters, power. Shadow the tech, then run a set.","youGet":"You get: the skills to run any rig, not just this one.","available":true},{"title":"MEASUREMENT NERD","subtitle":"REW, or want to learn it","body":"Help measure boxes, crunch the data, and argue about target curves.","youGet":"You get: credit in the log and on the box pages.","available":true},{"title":"BUILDER","subtitle":"Series B · soon","body":"Woodwork, finishing and wiring for the burrow-built boxes. Cut lists and jigs provided.","youGet":"You get: your name inside a cabinet. Literally.","available":false}]`,
  "crew.measurementNights.h2": "Open measurement nights",
  "crew.measurementNights.title": "Come measure a box",
  "crew.measurementNights.lede": "Every so often we drag boxes into a field and measure them. Bring a laptop or just come watch. You'll leave knowing more about loudspeakers than you meant to.",
  "crew.burrowRules.h2": "Burrow rules",
  "crew.burrowRules": `["Whoever is running the rig is sober while running it.","Two people per lift. Nobody hero-lifts an 18.","The tech's call on volume, weather or safety is final.","Look after the crowd, and look after each other.","What happens at the party stays off the rig's socials."]`,
};

const values = ref<Record<string, string>>(
  Object.fromEntries(Object.entries(seed).map(([k, v]) => [k, v == null ? "" : String(v)]))
);
/** True once live API data has replaced (or merged into) the seed. */
const live = ref(false);

let inflight: Promise<void> | null = null;

export function useContent() {
  if (!inflight) {
    inflight = fetchContent()
      .then((c) => {
        // Merge: live values override seed. Unknown keys from the API are
        // accepted too — the admin may have set something the templates
        // don't read yet. Coerce every value to a string so templates can
        // bind them directly to href / to attributes.
        const flat: Record<string, string> = {};
        const merged: Record<string, unknown> = { ...seed, ...c };
        for (const [k, v] of Object.entries(merged)) {
          flat[k] = v == null ? "" : typeof v === "string" ? v : String(v);
        }
        values.value = flat;
        live.value = true;
      })
      .catch(() => {
        // API down — real defaults stand in (never placeholder text).
      });
  }
  return { values, live };
}

/** Synchronous lookup. Use in templates as `content('home.kw')`. */
export function content(key: string): unknown {
  return values.value[key];
}

/** Synchronous string lookup. Use in templates as
 *  `contentStr('home.kw')` for sites that interpolate a string key. Returns
 *  '' for missing or non-string values so the template never renders
 *  "undefined" or `[object Object]`. */
export function contentStr(key: string): string {
  const v = values.value[key];
  return typeof v === "string" ? v : v == null ? "" : String(v);
}

/** Synchronous JSON parse. SiteContent values are stored as raw JSON text
 *  (string, number, bool, array, object) — `contentJson` parses the value
 *  for the given key and returns the typed result. Falls back to the
 *  provided `fallback` on a missing or malformed key. Use in <script
 *  setup> as `const roles = contentJson<CrewRole[]>("crew.roles", [])`. */
export function contentJson<T>(key: string, fallback: T): T {
  const raw = values.value[key];
  if (raw == null || raw === "") return fallback;
  try {
    return JSON.parse(raw) as T;
  } catch {
    return fallback;
  }
}

/** Render a `{placeholder}` template with the live content map. e.g.
 *  `expand("at {dba} dBA", { dba: 95 })` → `"at 95 dBA"`. Used in
 *  MethodView / EarCareView where the seed strings carry `{sweepSec}` etc.
 *  so the operator can write copy that interpolates live numbers. */
export function expand(template: string, vars: Record<string, string | number>): string {
  return template.replace(/\{(\w+)\}/g, (_, k: string) => {
    const v = vars[k];
    return v == null ? `{${k}}` : String(v);
  });
}
