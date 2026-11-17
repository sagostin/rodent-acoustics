// Typed client for the Go API (api/internal/httpapi). Same-origin in
// production (the Go binary serves the SPA), proxied to :8080 by Vite in
// dev. Every function throws on non-2xx — callers fall back to the Phase 1
// seed modules so pages still render with the API down.

export type ModelKind = "speaker" | "amp" | "mixer" | "mic" | "other";
export type ModelStatus = "in_service" | "in_the_burrow" | "coming_soon" | "retired";
/** A = clone boxes, B = burrow-built, M = bought-in monitor rig. Lands in
 *  minted serials (RA-<series><MODEL>-…), so one uppercase letter. */
export type ModelSeries = "A" | "B" | "M";

export interface ApiModel {
  id: number;
  slug: string;
  name: string;
  series: ModelSeries;
  kind: ModelKind; // speaker models mint serials + print plates; gear doesn't
  manufacturer: string; // "Rodent Acoustics", "Midas", … ("" = unspecified)
  tagline: string;
  description: string;
  status: ModelStatus;
  heroSvg: "wide" | "tall"; // model-page line drawing
  sort: number; // order within a status group on the home page
  showInRig: boolean; // listed in THE RIG + footer
  specs: Record<string, unknown>; // drivers, batchFbHz, … (JSONB)
  buildSteps: string[]; // Series B build checklist (JSONB array, may be empty)
  units?: ApiUnit[];
}

export interface ApiUnit {
  id: number;
  boxId: string;
  serial: string;
  model: ApiModel;
  productionNo: number;
  serviceYear: number;
  rev: string;
  status: "in_service" | "repair" | "retired";
  enteredService: string | null;
  hoursRun: number;
  measurements: Record<string, unknown>; // Fb, −6 dB, min Z, trim (Phase 4: curves)
  specs: Record<string, unknown>;
}

export interface ApiServiceEntry {
  id: number;
  number: string; // SVC-###
  unit?: ApiUnit;
  atHours: number;
  symptom: string;
  fix: string;
  reMeasured: boolean;
  date: string;
}

export interface ApiLedgerEntry {
  id: number;
  month: string; // "2026-03"
  description: string;
  forLabel: string;
  unit?: ApiUnit;
  serviceEntry?: ApiServiceEntry;
  costCents: number;
}

export interface ApiFundGoal {
  id: number;
  label: string;
  targetCents: number;
  savedCents: number;
  active: boolean;
}

export interface ApiFund {
  entries: ApiLedgerEntry[];
  totalSpentCents: number;
  goal: ApiFundGoal | null;
}

export interface ApiService {
  odometers: ApiUnit[];
  repairs: ApiServiceEntry[];
  intervals: ApiServiceInterval[];
}

export interface ApiServiceInterval {
  id: number;
  what: string;
  everyHours: string; // "8" or "8–12"
  sort: number;
}

export interface ApiFaqItem {
  id: number;
  question: string;
  answer: string;
  open: boolean;
  sort: number;
}

export interface ApiUpload {
  key: string;
  url: string;
  filename: string;
  size: number;
  contentType: string;
  modified?: string;
}

export interface ApiBooking {
  id: number;
  crew: string;
  date: string;
  crowd: string;
  power: string;
  message: string;
  status: "new" | "replied" | "booked" | "declined";
  createdAt: string;
}

export interface ApiLogPost {
  id: number;
  number: string; // LOG/###
  slug: string;
  title: string;
  summary: string;
  body: string;
  publishedAt: string | null;
}

async function get<T>(path: string): Promise<T> {
  const res = await fetch(path, { headers: { Accept: "application/json" } });
  if (!res.ok) throw new Error(`${path}: HTTP ${res.status}`);
  return (await res.json()) as T;
}

/** send runs an admin mutation; throws the server's error message on non-2xx. */
async function send<T>(path: string, method: string, body?: unknown): Promise<T> {
  const res = await fetch(path, {
    method,
    headers: body === undefined ? {} : { "Content-Type": "application/json" },
    body: body === undefined ? null : JSON.stringify(body),
  });
  if (!res.ok) {
    let msg = `HTTP ${res.status}`;
    try {
      msg = ((await res.json()) as { error?: string }).error ?? msg;
    } catch {
      // non-JSON error body — keep the status code
    }
    throw new Error(msg);
  }
  return (await res.json()) as T;
}
const post = <T>(path: string, body: unknown) => send<T>(path, "POST", body);
const patch = <T>(path: string, body: unknown) => send<T>(path, "PATCH", body);
const put = <T>(path: string, body: unknown) => send<T>(path, "PUT", body);
const del = <T>(path: string) => send<T>(path, "DELETE");

export const fetchUnits = () => get<{ units: ApiUnit[] }>("/api/v1/units").then((d) => d.units);
export const fetchUnit = (boxId: string) => get<ApiUnit>(`/api/v1/units/${encodeURIComponent(boxId)}`);
export const fetchModels = () => get<{ models: ApiModel[] }>("/api/v1/models").then((d) => d.models);
export const fetchModel = (slug: string) => get<ApiModel>(`/api/v1/models/${encodeURIComponent(slug)}`);
export const fetchFund = () => get<ApiFund>("/api/v1/fund");
export const fetchService = () => get<ApiService>("/api/v1/service");

export const fetchLog = () => get<{ posts: ApiLogPost[] }>("/api/v1/log").then((d) => d.posts);
export const fetchLogPost = (slug: string) => get<ApiLogPost>(`/api/v1/log/${encodeURIComponent(slug)}`);

/** Site content: flat `{ key: value, … }` map. Values are raw JSON
 *  (string, number, bool, object, array). */
export const fetchContent = () => get<Record<string, unknown>>("/api/v1/content");

export interface ApiStack {
  id: number;
  slug: string;
  name: string;
  tagline: string;
  description: string;
  boxesLine: string;
  crowdLine: string;
  footprintLine: string;
  powerLine: string;
  loadInHours: string;
  lifters: string;
  vehicle: string;
  needsLine: string;
  highlight: boolean;
  sort: number;
}
export const fetchStacks = () => get<{ stacks: ApiStack[] }>("/api/v1/stacks").then((d) => d.stacks);
export const fetchStack = (slug: string) => get<ApiStack>(`/api/v1/stacks/${encodeURIComponent(slug)}`);

// ---- admin (stacks) ----
export const adminCreateStack = (input: Omit<ApiStack, "id">) => post<ApiStack>("/api/v1/admin/stacks", input);
export const adminUpdateStack = (slug: string, input: Partial<Omit<ApiStack, "id" | "slug">>) =>
  patch<ApiStack>(`/api/v1/admin/stacks/${encodeURIComponent(slug)}`, input);
export const adminDeleteStack = (slug: string) =>
  del<{ status: string }>(`/api/v1/admin/stacks/${encodeURIComponent(slug)}`);

export interface BookingInput {
  crew: string;
  date: string;
  crowd: string;
  power: string;
  message: string;
}

export async function postBooking(input: BookingInput): Promise<number> {
  const res = await fetch("/api/v1/bookings", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(input),
  });
  if (!res.ok) {
    let msg = `HTTP ${res.status}`;
    try {
      msg = ((await res.json()) as { error?: string }).error ?? msg;
    } catch {
      // non-JSON error body — keep the status code
    }
    throw new Error(msg);
  }
  return ((await res.json()) as { id: number }).id;
}

/** Integer cents → "$1,234" / "$1,234.50" (CAD, en-CA). */
export function formatCAD(cents: number): string {
  return (cents / 100).toLocaleString("en-CA", {
    style: "currency",
    currency: "CAD",
    minimumFractionDigits: cents % 100 === 0 ? 0 : 2,
    maximumFractionDigits: 2,
  });
}

/** Decimal hours → "12 h" / "12.5 h". */
export function formatHours(h: number): string {
  return `${Number.isInteger(h) ? h.toFixed(0) : h.toFixed(1)} h`;
}

/** "2026-03" → "Mar 2026". Falls back to the raw string. */
export function formatMonth(month: string): string {
  const d = new Date(`${month}-01T00:00:00`);
  return Number.isNaN(d.getTime())
    ? month
    : d.toLocaleDateString("en-CA", { month: "short", year: "numeric" });
}

// ---- admin (session-authenticated; see api/internal/httpapi/admin.go) ----

export const adminListBookings = () =>
  get<{ bookings: ApiBooking[] }>("/api/v1/admin/bookings").then((d) => d.bookings);
export const adminSetBookingStatus = (id: number, status: ApiBooking["status"]) =>
  patch<ApiBooking>(`/api/v1/admin/bookings/${id}`, { status });

export interface MintPreview {
  serial: string;
  productionNo: number;
  serviceYear: number;
}
export const adminMintSerial = (modelSlug: string, year?: number) =>
  post<MintPreview>("/api/v1/admin/units/mint-serial", { modelSlug, year });
export const adminCreateUnit = (input: {
  boxId: string;
  modelSlug: string;
  rev: string;
  status?: string;
  hoursRun?: number;
  year?: number;
}) => post<ApiUnit>("/api/v1/admin/units", input);
export const adminUpdateUnit = (boxId: string, input: {
  rev?: string;
  status?: string;
  hoursRun?: number;
  measurements?: string;
  specs?: string;
}) => patch<ApiUnit>(`/api/v1/admin/units/${encodeURIComponent(boxId)}`, input);
export const adminDeleteUnit = (boxId: string) =>
  del<{ status: string }>(`/api/v1/admin/units/${encodeURIComponent(boxId)}`);
/** URL of the downloadable SVG QR plate for a box (GET in a new tab). */
export const adminUnitQrUrl = (boxId: string) =>
  `/api/v1/admin/units/${encodeURIComponent(boxId)}/qr.svg`;
/** Print assets — every unit ships with the same five files. */
export const adminUnitPrint = {
  qr: (boxId: string) => `/api/v1/admin/units/${encodeURIComponent(boxId)}/plate-qr.svg`,
  qrInverted: (boxId: string) => `/api/v1/admin/units/${encodeURIComponent(boxId)}/plate-qr-inverted.svg`,
  spec: (boxId: string) => `/api/v1/admin/units/${encodeURIComponent(boxId)}/plate-spec.svg`,
  stencil: (boxId: string) => `/api/v1/admin/units/${encodeURIComponent(boxId)}/stencil.svg`,
};
/** URL of the all-plates composite (one sheet for the whole rig). */
export const adminAllPlatesSheetUrl = () => "/api/v1/admin/plates/sheet.svg";

// ---- admin (models) ----
export const adminCreateModel = (input: {
  slug: string;
  name: string;
  series: ModelSeries;
  kind?: ModelKind;
  manufacturer?: string;
  tagline?: string;
  description?: string;
  status?: ModelStatus;
  heroSvg?: "wide" | "tall";
  sort?: number;
  showInRig?: boolean;
}) => post<ApiModel>("/api/v1/admin/models", input);
export const adminUpdateModel = (slug: string, input: {
  name?: string;
  kind?: ModelKind;
  manufacturer?: string;
  tagline?: string;
  description?: string;
  status?: ModelStatus;
  heroSvg?: "wide" | "tall";
  sort?: number;
  showInRig?: boolean;
  specs?: string;
  buildSteps?: string;
}) => patch<ApiModel>(`/api/v1/admin/models/${encodeURIComponent(slug)}`, input);
export const adminDeleteModel = (slug: string) =>
  del<{ status: string }>(`/api/v1/admin/models/${encodeURIComponent(slug)}`);

export const adminCreateServiceEntry = (input: {
  unitBoxId?: string;
  atHours: number;
  symptom: string;
  fix: string;
  reMeasured: boolean;
  date: string;
}) => post<ApiServiceEntry>("/api/v1/admin/service-entries", input);
export const adminUpdateServiceEntry = (number: string, input: {
  unitBoxId?: string;
  atHours?: number;
  symptom?: string;
  fix?: string;
  reMeasured?: boolean;
  date?: string;
}) => patch<ApiServiceEntry>(`/api/v1/admin/service-entries/${encodeURIComponent(number)}`, input);
export const adminDeleteServiceEntry = (number: string) =>
  del<{ status: string }>(`/api/v1/admin/service-entries/${encodeURIComponent(number)}`);

// ---- admin (service intervals) ----
export const adminListServiceIntervals = () =>
  get<{ intervals: ApiServiceInterval[] }>("/api/v1/admin/service-intervals").then((d) => d.intervals);
export const adminCreateServiceInterval = (input: { what: string; everyHours: string; sort?: number }) =>
  post<ApiServiceInterval>("/api/v1/admin/service-intervals", input);
export const adminUpdateServiceInterval = (id: number, input: { what?: string; everyHours?: string; sort?: number }) =>
  patch<ApiServiceInterval>(`/api/v1/admin/service-intervals/${id}`, input);
export const adminDeleteServiceInterval = (id: number) =>
  del<{ status: string }>(`/api/v1/admin/service-intervals/${id}`);

// ---- FAQ (typed Q&A rows) ----
export const fetchFaq = () => get<{ items: ApiFaqItem[] }>("/api/v1/faq").then((d) => d.items);
export const adminListFaq = () =>
  get<{ items: ApiFaqItem[] }>("/api/v1/admin/faq").then((d) => d.items);
export const adminCreateFaq = (input: { question: string; answer: string; open?: boolean; sort?: number }) =>
  post<ApiFaqItem>("/api/v1/admin/faq", input);
export const adminUpdateFaq = (id: number, input: { question?: string; answer?: string; open?: boolean; sort?: number }) =>
  patch<ApiFaqItem>(`/api/v1/admin/faq/${id}`, input);
export const adminDeleteFaq = (id: number) =>
  del<{ status: string }>(`/api/v1/admin/faq/${id}`);

// ---- file uploads ----
export const adminListFiles = () =>
  get<{ files: ApiUpload[] }>("/api/v1/admin/files").then((d) => d.files);
export async function adminUploadFile(file: File): Promise<ApiUpload> {
  const fd = new FormData();
  fd.append("file", file);
  const res = await fetch("/api/v1/admin/files", { method: "POST", body: fd });
  if (!res.ok) {
    let msg = `HTTP ${res.status}`;
    try { msg = ((await res.json()) as { error?: string }).error ?? msg; } catch { /* keep */ }
    throw new Error(msg);
  }
  return (await res.json()) as ApiUpload;
}
export const adminDeleteFile = (key: string) =>
  del<{ status: string }>(`/api/v1/admin/files/${encodeURIComponent(key)}`);

export const adminCreateLedgerEntry = (input: {
  month: string;
  description: string;
  forLabel: string;
  unitBoxId?: string;
  serviceNumber?: string;
  costCents: number;
}) => post<ApiLedgerEntry>("/api/v1/admin/ledger-entries", input);
export const adminUpdateLedgerEntry = (id: number, input: {
  month?: string;
  description?: string;
  forLabel?: string;
  unitBoxId?: string;
  serviceNumber?: string;
  costCents?: number;
}) => patch<ApiLedgerEntry>(`/api/v1/admin/ledger-entries/${id}`, input);
export const adminDeleteLedgerEntry = (id: number) =>
  del<{ status: string }>(`/api/v1/admin/ledger-entries/${id}`);

export const adminListFundGoals = () =>
  get<{ goals: ApiFundGoal[] }>("/api/v1/admin/fund-goals").then((d) => d.goals);
export const adminCreateFundGoal = (input: {
  label: string;
  targetCents: number;
  savedCents: number;
  active: boolean;
}) => post<ApiFundGoal>("/api/v1/admin/fund-goals", input);
export const adminUpdateFundGoal = (id: number, input: Partial<{
  label: string;
  targetCents: number;
  savedCents: number;
  active: boolean;
}>) => patch<ApiFundGoal>(`/api/v1/admin/fund-goals/${id}`, input);
export const adminDeleteFundGoal = (id: number) =>
  del<{ status: string }>(`/api/v1/admin/fund-goals/${id}`);

export const adminListLogPosts = () =>
  get<{ posts: ApiLogPost[] }>("/api/v1/admin/log-posts").then((d) => d.posts);
export const adminCreateLogPost = (input: {
  slug: string;
  title: string;
  summary: string;
  body: string;
  publish: boolean;
}) => post<ApiLogPost>("/api/v1/admin/log-posts", input);
export const adminUpdateLogPost = (slug: string, input: {
  title?: string;
  summary?: string;
  body?: string;
  publish?: boolean;
}) => patch<ApiLogPost>(`/api/v1/admin/log-posts/${encodeURIComponent(slug)}`, input);
export const adminDeleteLogPost = (slug: string) =>
  del<{ status: string }>(`/api/v1/admin/log-posts/${encodeURIComponent(slug)}`);

// ---- site content ----
// Values are raw JSON; the admin editor passes the parsed value through,
// not a stringified one, so primitive types survive the round-trip.
export const adminListContent = () => get<Record<string, unknown>>("/api/v1/admin/content");
export const adminUpsertContent = (key: string, value: unknown) =>
  put<{ key: string; value: unknown }>(`/api/v1/admin/content/${encodeURIComponent(key)}`, { value });
export const adminDeleteContent = (key: string) =>
  del<{ status: string }>(`/api/v1/admin/content/${encodeURIComponent(key)}`);
