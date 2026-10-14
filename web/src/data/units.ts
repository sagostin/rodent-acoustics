// Phase 1 static stand-in for the API. Views render through
// src/lib/register.ts, which serves this seed until GET /api/v1/units
// answers. Mirrors the register embedded in initial/public/scan/index.html
// (#ra-units) and the seed data in api/internal/store.

export interface Unit {
  boxId: string;    // 218-01 — appears in the frozen /b/<box-id> URLs
  serial: string;   // RA-A218-001-26-0
  model: string;    // RDNT-218
  modelSlug: string;
  productionNo: number; // rig-wide, never reused
  rev: string;
  status: "in_service" | "repair" | "retired";
  /** Per-unit measurements JSONB (from /api/v1/units). Only set after
   *  the API answers; missing in the seed. */
  measurements?: Record<string, unknown>;
  /** Per-unit spec overrides (e.g. mass override vs the model batch). */
  specs?: Record<string, unknown>;
}

export interface SpeakerModel {
  slug: string; // tx412, ts12s, 218, mh2, jm, th
  name: string;
  series: "A" | "B" | "M"; // A = clone, B = burrow-built, M = bought-in monitor rig
  kind: "speaker" | "amp" | "mixer" | "mic" | "other"; // gear catalog category
  manufacturer: string; // "Rodent Acoustics", "Alto", … ("" = unspecified, hidden)
  tagline: string;
  description?: string; // populated from the API; gear models show it as their lede
  status: "in_service" | "in_the_burrow" | "coming_soon" | "retired";
  drivers: string; // shown on the unit page "GUTS" table
  heroSvg: "wide" | "tall"; // line drawing on the model page (218/ts12s/th | mh2/jm/tx412)
  sort: number; // order within a status group on the home page
  showInRig: boolean; // listed in THE RIG + footer
  buildSteps?: string[]; // series B — the checklist on the model page
  /** Populated from the API when /api/v1/models answers; used by the model
   *  page's spec cells. Keys: batchFbHz, minus6dBHz, nominalZOhm, massKg,
   *  crossoverHz, dimsMm {w,h,d}, etc. */
  specs?: Record<string, unknown>;
}

// No units yet: the clone boxes are being obtained. Serials and box IDs
// are minted (/admin/units) only against physical hardware — never ahead
// of it, since QR plates get printed from these.
export const units: Unit[] = [];

export const models: SpeakerModel[] = [
  // Series M — the bought-in Alto monitor rig, in service now. No serials.
  { slug: "tx412", name: "Alto TX412", series: "M", kind: "speaker", manufacturer: "Alto", tagline: '12" powered top', status: "in_service", drivers: "", heroSvg: "tall", sort: 1, showInRig: true, description: "One of a pair — the bought-in monitor rig that carries nights while the clone boxes are being obtained." },
  { slug: "ts12s", name: "Alto TS12S", series: "M", kind: "speaker", manufacturer: "Alto", tagline: '12" powered sub', status: "in_service", drivers: "", heroSvg: "wide", sort: 2, showInRig: true, description: "Monitor-rig low end under the TX412 tops, while the big subs are being obtained." },
  // Series A — the clones, being obtained.
  { slug: "218", name: "RDNT-218", series: "A", kind: "speaker", manufacturer: "Rodent Acoustics", tagline: 'Dual 18" folded bass', status: "coming_soon", drivers: "2 × 18\"", heroSvg: "wide", sort: 1, showInRig: true },
  { slug: "mh2", name: "RDNT-MH2", series: "A", kind: "speaker", manufacturer: "Rodent Acoustics", tagline: "Horn-loaded mid-high top", status: "coming_soon", drivers: "", heroSvg: "tall", sort: 2, showInRig: true },
  // Series B — built in the burrow.
  { slug: "jm", name: "RDNT-JM", series: "B", kind: "speaker", manufacturer: "Rodent Acoustics", tagline: "DIY MEH crowd top", status: "in_the_burrow", drivers: "", heroSvg: "tall", sort: 1, showInRig: true, buildSteps: ["Plans and cut list", "Waveguide printed", "First cabinet built", "First measurement"] },
  { slug: "th", name: "RDNT-TH", series: "B", kind: "speaker", manufacturer: "Rodent Acoustics", tagline: "Tapped-horn sub / kick", status: "in_the_burrow", drivers: "", heroSvg: "wide", sort: 2, showInRig: true, buildSteps: ["Design chosen", "First cabinet built", "First measurement"] },
];

export function unitByBoxId(boxId: string, list: Unit[] = units): Unit | undefined {
  return list.find((u) => u.boxId === boxId.toLowerCase());
}

export function modelBySlug(slug: string, list: SpeakerModel[] = models): SpeakerModel | undefined {
  return list.find((m) => m.slug === slug.toLowerCase());
}

export function unitsOfModel(slug: string, list: Unit[] = units): Unit[] {
  return list.filter((u) => u.modelSlug === slug.toLowerCase());
}

/** Display name used on plates and pages: RDNT-218-01, RDNT-MH2-01. */
export function unitDisplayName(u: Unit): string {
  return `${u.model}-${u.boxId.split("-")[1]}`;
}
