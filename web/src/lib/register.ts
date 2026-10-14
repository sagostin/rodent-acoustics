// Reactive production register. The Phase 1 seed modules render instantly;
// the first view to use this composable kicks off GET /api/v1/units and the
// refs swap to live data when the API answers. With the API down (or before
// it replies) the seed stands in — same behaviour as the static site's
// embedded register.
import { ref } from "vue";
import {
  models as seedModels,
  units as seedUnits,
  type SpeakerModel,
  type Unit,
} from "../data/units";
import { fetchModel, fetchModels, fetchUnits, type ApiModel, type ApiUnit } from "./api";

const units = ref<Unit[]>(seedUnits);
const models = ref<SpeakerModel[]>(seedModels);
/** boxId → hours run, only populated once the API answers. */
const hours = ref<Record<string, number>>({});
/** True once live API data has replaced the seed. */
const live = ref(false);

function toViewUnit(u: ApiUnit): Unit {
  return {
    boxId: u.boxId,
    serial: u.serial,
    model: u.model.name,
    modelSlug: u.model.slug,
    productionNo: u.productionNo,
    rev: u.rev,
    status: u.status,
    measurements: u.measurements,
    specs: u.specs,
  };
}

function mergeModel(base: SpeakerModel, api: ApiModel): SpeakerModel {
  const drivers = api.specs?.drivers;
  return {
    ...base,
    kind: api.kind || base.kind,
    manufacturer: api.manufacturer ?? base.manufacturer,
    tagline: api.tagline || base.tagline,
    description: api.description ?? base.description,
    status: api.status || base.status,
    heroSvg: api.heroSvg || base.heroSvg,
    sort: api.sort ?? base.sort,
    showInRig: api.showInRig ?? base.showInRig,
    drivers: typeof drivers === "string" && drivers ? drivers : base.drivers,
    buildSteps: api.buildSteps?.length ? api.buildSteps : base.buildSteps,
    // Replace the local specs (which is undefined for seed models) with
    // whatever the API returned. The view hides any key that's missing
    // or null.
    specs: api.specs ?? base.specs,
  };
}

/** Build a view model for an API-only model (admin-created after launch,
 *  not in the seed). Drivers come out of the specs JSONB like mergeModel. */
function fromApiModel(api: ApiModel): SpeakerModel {
  const drivers = api.specs?.drivers;
  return {
    slug: api.slug,
    name: api.name,
    series: api.series,
    kind: api.kind || "speaker",
    manufacturer: api.manufacturer ?? "",
    tagline: api.tagline,
    description: api.description ?? "",
    status: api.status || "in_the_burrow",
    heroSvg: api.heroSvg || "tall",
    sort: api.sort ?? 0,
    showInRig: api.showInRig ?? true,
    drivers: typeof drivers === "string" && drivers ? drivers : "",
    buildSteps: api.buildSteps?.length ? api.buildSteps : undefined,
    specs: api.specs ?? undefined,
  };
}

function mergeApiUnits(list: ApiUnit[]) {
  hours.value = {
    ...hours.value,
    ...Object.fromEntries(list.map((u) => [u.boxId, u.hoursRun])),
  };
  const bySlug = new Map(models.value.map((m) => [m.slug, m]));
  for (const u of list) {
    const m = bySlug.get(u.model.slug);
    if (m) bySlug.set(u.model.slug, mergeModel(m, u.model));
    else bySlug.set(u.model.slug, fromApiModel(u.model));
  }
  models.value = [...bySlug.values()];
}

let unitsInflight: Promise<void> | null = null;
let modelsInflight: Promise<void> | null = null;

export function useRegister() {
  if (!unitsInflight) {
    unitsInflight = fetchUnits()
      .then((list) => {
        units.value = list.map(toViewUnit);
        mergeApiUnits(list);
        live.value = true;
      })
      .catch(() => {
        // API down — the seed register stands in.
      });
  }
  // The full model catalog too: models with no units (the Series M monitor
  // rig, coming-soon clones) never ride along on /api/v1/units, and the
  // footer renders from this list.
  if (!modelsInflight) {
    modelsInflight = fetchModels()
      .then((list) => {
        const bySlug = new Map(models.value.map((m) => [m.slug, m]));
        for (const m of list) {
          const base = bySlug.get(m.slug);
          bySlug.set(m.slug, base ? mergeModel(base, m) : fromApiModel(m));
        }
        models.value = [...bySlug.values()];
      })
      .catch(() => {
        // API down — the seed register stands in.
      });
  }
  return { units, models, hours, live };
}

/** Synchronous snapshot for the scan lookup (instant typed feedback). */
export function currentUnits(): Unit[] {
  return units.value;
}

// Series-B models (jm, th) have no units yet, so /api/v1/units never
// reaches them; ModelView fetches /api/v1/models/{slug} directly.
const modelInflight = new Map<string, Promise<void>>();

export function ensureModel(slug: string) {
  const key = slug.toLowerCase();
  if (!key || modelInflight.has(key)) return;
  modelInflight.set(
    key,
    fetchModel(key)
      .then((m) => {
        const idx = models.value.findIndex((x) => x.slug === key);
        if (idx >= 0) {
          const copy = [...models.value];
          copy[idx] = mergeModel(copy[idx], m);
          models.value = copy;
        } else {
          // Admin-created model that's not in the seed — add it outright.
          models.value = [...models.value, fromApiModel(m)];
        }
        if (m.units?.length) {
          const known = new Set(units.value.map((u) => u.boxId));
          const extra = m.units.filter((u) => !known.has(u.boxId)).map(toViewUnit);
          if (extra.length) units.value = [...units.value, ...extra];
          mergeApiUnits(m.units);
        }
      })
      .catch(() => {
        // API down — seed model stands in.
      }),
  );
}
