<script setup lang="ts">
// Home page — ported from initial/public/index.html. Hero copy, section
// labels, marquee tape text, booking-form options, and the open-data
// download rows all read from SiteContent (home.* / data.* keys). The
// Series A/B model cards, the boxes-measured %, and the build log
// preview come from the live API.
import { computed, onMounted, reactive, ref } from "vue";
import { contentJson, contentStr, useContent } from "../lib/content";
import { fetchLog, fetchModels, postBooking, type ApiLogPost, type ApiModel, type ApiUnit } from "../lib/api";

const { values: contentValues } = useContent();

// Hero / marquee / sections / form options / data rows — all from content.
const heroTitle1 = computed(() => contentStr("home.hero.titleLine1"));
const heroTitle2 = computed(() => contentStr("home.hero.titleLine2"));
const heroLede = computed(() => contentStr("home.hero.lede"));
const heroPills = computed(() => contentJson<string[]>("home.hero.pills", ["Kelowna, BC", "Point source", "Every box measured"]));
const heroCtaPrimary = computed(() => contentStr("home.hero.ctaPrimary"));
const heroCtaSecondary = computed(() => contentStr("home.hero.ctaSecondary"));
const heroFigCaption = computed(() => contentStr("home.hero.figCaption"));
const tapeText = computed(() => contentStr("home.tapeText"));
const sections = computed(() => contentJson<Record<string, string>>("home.sections", { rig: "01 / THE RIG", plates: "02 / THE PLATES", log: "03 / BUILD LOG", data: "04 / OPEN DATA", book: "05 / BOOKING" }));
const crowdOptions = computed(() => contentJson<string[]>("home.bookingForm.crowdOptions", ["Under 100", "100–300", "300+"]));
const powerOptions = computed(() => contentJson<string[]>("home.bookingForm.powerOptions", ["Venue circuits", "Generator", "Not sure yet"]));
const dataTitle = computed(() => contentStr("home.dataSection.title"));
const dataLede = computed(() => contentStr("home.dataSection.lede"));
const dataRows = computed(() => contentJson<{ label: string; fmt: string }[]>("home.dataSection.downloads", []));
const bookingTitle = computed(() => contentStr("home.bookingSection.title"));
const bookingLede = computed(() => contentStr("home.bookingSection.lede"));
const bookingTip = computed(() => contentStr("home.bookingSection.tipJar"));
const scanSteps = computed(() => contentJson<{ n: string; title: string; body: string }[]>("home.scanSteps", []));
const glanceBase = computed(() => contentJson<{ n: string; label: string; accent?: boolean }[]>("home.glance", [
  { n: "4×", label: 'Dual 18" bass' },
  { n: "2×", label: "Mid-high tops" },
]));

// Booking form → POST /api/v1/bookings (stored in Postgres + emailed to
// booking@rodentacoustics.ca when SMTP is configured). The default
// crowd + power values are the first item in the operator-edited lists.
const booking = reactive({
  crew: "",
  date: "",
  crowd: crowdOptions.value[0] ?? "Under 100",
  power: powerOptions.value[0] ?? "Venue circuits",
  message: "",
});
const bookingState = ref<"idle" | "sending" | "sent" | "error">("idle");

async function submitBooking() {
  if (bookingState.value === "sending") return;
  bookingState.value = "sending";
  try {
    await postBooking({ ...booking, crew: booking.crew.trim(), message: booking.message.trim() });
    bookingState.value = "sent";
    booking.crew = "";
    booking.date = "";
    booking.message = "";
  } catch {
    bookingState.value = "error";
  }
}

// Build-log preview cards. Replaced with the latest three published
// posts the moment GET /api/v1/log answers. On API down we render an
// honest empty state (no fake cards).
const logPosts = ref<ApiLogPost[] | null>(null);
onMounted(() => {
  fetchLog()
    .then((list) => { logPosts.value = list.slice(0, 3); })
    .catch(() => { logPosts.value = []; });
});

function fmtLogDate(iso: string | null): string {
  if (!iso) return "";
  const d = new Date(iso);
  return Number.isNaN(d.getTime())
    ? ""
    : d.toLocaleDateString("en-CA", { day: "numeric", month: "short", year: "numeric" });
}

// Live model list — drives THE RIG cards (grouped by status) and the
// boxes-measured glance cell.
const models = ref<ApiModel[] | null>(null);
const allUnits = ref<ApiUnit[]>([]);
onMounted(async () => {
  try {
    const m = await fetchModels();
    models.value = m;
    allUnits.value = m.flatMap((x) => x.units ?? []);
  } catch {
    models.value = [];
  }
});

const measuredPct = computed(() => {
  if (!allUnits.value.length) return 0;
  const measured = allUnits.value.filter((u) => {
    const m = u.measurements as Record<string, unknown> | null | undefined;
    return m && (m.fbHz != null || m.minus6dBHz != null);
  }).length;
  return Math.round((measured / allUnits.value.length) * 100);
});

// THE RIG — the catalog is admin-defined (see /admin/models): every
// visible, non-retired model is filed under its status group. Group
// labels + section lede are SiteContent keys; groups render in a fixed
// order and only when they have cards.
const rigLede = computed(() => contentStr("home.rigSection.lede"));
const rigGroupLabels = computed(() =>
  contentJson<Record<string, string>>("home.rigGroups", {
    in_service: "In service",
    coming_soon: "Coming soon",
    in_the_burrow: "In the burrow",
  }),
);
const RIG_GROUP_ORDER = ["in_service", "coming_soon", "in_the_burrow"];

interface RigCard {
  to: string;
  name: string;
  count: string;
  subline: string;
  footline: string;
  icon: string; // "wide" | "tall" | a gear kind (amp/mixer/mic/other)
  dashed: boolean;
}

function rigCard(m: ApiModel): RigCard {
  const units = m.units ?? [];
  const isSpeaker = !m.kind || m.kind === "speaker";
  const subline = m.manufacturer ? `${m.manufacturer} · ${m.tagline}` : m.tagline;
  let footline = "";
  if (isSpeaker && units.length) {
    footline = units.map((u) => u.boxId.toUpperCase()).join(" · ") + " →";
  } else if (isSpeaker && m.buildSteps?.length && m.status !== "in_service") {
    footline = `0 of ${m.buildSteps.length} build steps done — next: ${m.buildSteps[0]} →`;
  }
  return {
    to: `/m/${m.slug}`,
    name: m.name,
    count: isSpeaker && units.length ? `×${units.length}` : "",
    subline,
    footline,
    icon: isSpeaker ? m.heroSvg || "tall" : m.kind || "other",
    dashed: m.status !== "in_service",
  };
}

const rigSections = computed(() => {
  const list = (models.value ?? []).filter((m) => m.showInRig !== false && m.status !== "retired");
  const out: { key: string; label: string; cards: RigCard[] }[] = [];
  for (const status of RIG_GROUP_ORDER) {
    const group = list
      .filter((m) => m.status === status)
      .sort((a, b) => a.sort - b.sort || a.slug.localeCompare(b.slug));
    if (!group.length) continue;
    out.push({ key: status, label: rigGroupLabels.value[status] ?? status, cards: group.map(rigCard) });
  }
  // A status outside the known order still renders, at the end.
  const known = new Set(RIG_GROUP_ORDER);
  const extra = list.filter((m) => !known.has(m.status));
  if (extra.length) {
    out.push({ key: "other", label: "More gear", cards: extra.map(rigCard) });
  }
  return out;
});

const glance = computed(() => [
  ...glanceBase.value,
  { n: `${contentValues.value["home.kw"]}kW`, label: "Amplification" },
  { n: `${measuredPct.value}%`, label: "Boxes measured", accent: true },
]);

const bookingNotes = computed(() => [
  `Power: ${contentValues.value["home.power.amps"]} A @ 120 V on dedicated circuits`,
  `Access: ground level or ramp, ${contentValues.value["home.access.m"]} m push`,
  `Load-in: ${contentValues.value["home.loadin.hrs"]} hrs, two lifters`,
  bookingTip.value,
]);
</script>

<template>
  <main id="main">
    <section id="top" style="max-width: 1200px; margin: 0 auto; padding: 88px 24px 56px; display: flex; flex-wrap: wrap; align-items: center; gap: 48px">
      <div style="flex: 1 1 540px; min-width: 0; display: flex; flex-direction: column; gap: 24px">
        <div class="ra-rise" style="display: flex; flex-wrap: wrap; gap: 10px; font-size: 12px; letter-spacing: 2px; text-transform: uppercase">
          <span v-for="p in heroPills" :key="p" style="border: 1px solid #3a3d44; padding: 4px 10px">{{ p }}</span>
        </div>
        <h1 class="ra-rise2" style="margin: 0; font-family: 'Big Shoulders Display', sans-serif; font-weight: 900; font-size: clamp(4.2rem, 11vw, 8.8rem); line-height: 0.82; text-transform: uppercase; color: #e6e8eb">
          {{ heroTitle1 }}<br />{{ heroTitle2 }}
        </h1>
        <p class="ra-rise3" style="margin: 0; max-width: 34rem; font-size: 1.05rem; color: #b4b8bf">{{ heroLede }}</p>
        <div class="ra-rise3" style="display: flex; flex-wrap: wrap; gap: 12px">
          <RouterLink class="ra-btn" to="/#book" style="text-decoration: none; background: #f2c230; color: #121214; font-weight: 600; padding: 15px 22px; text-transform: uppercase; letter-spacing: 1px">
            {{ heroCtaPrimary }}
          </RouterLink>
          <RouterLink class="ra-btn" to="/#plates" style="text-decoration: none; border: 2px solid #c9ccd1; padding: 13px 20px; text-transform: uppercase; letter-spacing: 1px">
            {{ heroCtaSecondary }}
          </RouterLink>
        </div>
      </div>
      <figure style="flex: 1 1 340px; margin: 0; display: flex; flex-direction: column; align-items: center; gap: 12px">
        <svg width="360" height="360" viewBox="0 0 300 300" style="max-width: 100%; height: auto" aria-label="Rodent Acoustics wheel-cone mark, animated">
          <g class="ra-spin">
            <circle cx="150" cy="150" r="142" fill="none" stroke="#c9ccd1" stroke-width="6"></circle>
            <circle cx="150" cy="150" r="122" fill="none" stroke="#c9ccd1" stroke-width="6"></circle>
            <g stroke="#c9ccd1" stroke-width="5">
              <line x1="150" y1="8" x2="150" y2="28"></line><line x1="150" y1="272" x2="150" y2="292"></line>
              <line x1="8" y1="150" x2="28" y2="150"></line><line x1="272" y1="150" x2="292" y2="150"></line>
              <line x1="49.6" y1="49.6" x2="63.7" y2="63.7"></line><line x1="236.3" y1="236.3" x2="250.4" y2="250.4"></line>
              <line x1="250.4" y1="49.6" x2="236.3" y2="63.7"></line><line x1="63.7" y1="236.3" x2="49.6" y2="250.4"></line>
              <line x1="95.7" y1="18.8" x2="103.3" y2="37.3"></line><line x1="196.7" y1="262.7" x2="204.3" y2="281.2"></line>
              <line x1="204.3" y1="18.8" x2="196.7" y2="37.3"></line><line x1="103.3" y1="262.7" x2="95.7" y2="281.2"></line>
              <line x1="18.8" y1="95.7" x2="37.3" y2="103.3"></line><line x1="262.7" y1="196.7" x2="281.2" y2="204.3"></line>
              <line x1="18.8" y1="204.3" x2="37.3" y2="196.7"></line><line x1="262.7" y1="103.3" x2="281.2" y2="93.7"></line>
            </g>
          </g>
          <g class="ra-thump">
            <circle cx="150" cy="150" r="104" fill="none" stroke="#c9ccd1" stroke-width="2" opacity="0.5"></circle>
            <circle cx="150" cy="150" r="76" fill="none" stroke="#c9ccd1" stroke-width="2" opacity="0.35"></circle>
            <circle cx="150" cy="150" r="42" fill="#7b4fc4"></circle>
          </g>
        </svg>
        <figcaption style="font-size: 11px; letter-spacing: 2px; color: #7c808a; text-transform: uppercase">{{ heroFigCaption }}</figcaption>
      </figure>
    </section>

    <section aria-label="Rig at a glance" style="max-width: 1200px; margin: 0 auto; padding: 0 24px 64px">
      <div style="display: grid; grid-template-columns: repeat(auto-fit, minmax(200px, 1fr)); border: 1px solid #2c2e34">
        <div
          v-for="g in glance"
          :key="g.label"
          :style="{
            padding: '22px',
            borderRight: '1px solid #2c2e34',
            display: 'flex',
            flexDirection: 'column',
            gap: '2px',
          }"
        >
          <div :style="{ fontFamily: `'Big Shoulders Display', sans-serif`, fontWeight: 900, fontSize: '3rem', lineHeight: 1, color: g.accent ? '#f2c230' : '#e6e8eb' }">{{ g.n }}</div>
          <div style="font-size: 13px">{{ g.label }}</div>
        </div>
      </div>
    </section>

    <div aria-hidden="true" style="overflow: hidden; background: #f2c230; color: #121214; border-top: 3px solid #121214; border-bottom: 3px solid #121214">
      <div class="ra-tape" style="font-family: 'Big Shoulders Stencil Display', sans-serif; font-weight: 900; font-size: 22px; letter-spacing: 3px; white-space: nowrap; padding: 8px 0">
        <span style="padding-right: 48px">{{ tapeText }}</span>
        <span style="padding-right: 48px">{{ tapeText }}</span>
      </div>
    </div>

    <section id="rig" style="max-width: 1200px; margin: 0 auto; padding: 96px 24px 80px; display: flex; flex-direction: column; gap: 40px; scroll-margin-top: 64px">
      <div style="display: flex; flex-wrap: wrap; justify-content: space-between; align-items: flex-end; gap: 16px">
        <div style="display: flex; flex-direction: column; gap: 8px">
          <div style="font-size: 12px; letter-spacing: 3px; color: #7c808a">{{ sections.rig }}</div>
          <h2 style="margin: 0; font-family: 'Big Shoulders Stencil Display', sans-serif; font-weight: 900; font-size: clamp(2.8rem, 6vw, 4.5rem); line-height: 1; color: #e6e8eb">THE RIG</h2>
        </div>
        <p style="margin: 0; max-width: 30rem; color: #9a9ea6">{{ rigLede }}</p>
      </div>

      <div v-for="g in rigSections" :key="g.key" style="display: flex; flex-direction: column; gap: 14px">
        <div style="display: flex; align-items: center; gap: 12px; font-size: 12px; letter-spacing: 2px; text-transform: uppercase">
          <span v-if="g.key === 'in_service'" style="background: #c9ccd1; color: #121214; padding: 2px 8px">{{ g.label }}</span>
          <span v-else style="border: 1px dashed #c9ccd1; padding: 1px 8px">{{ g.label }}</span>
        </div>
        <div style="display: grid; grid-template-columns: repeat(auto-fit, minmax(300px, 1fr)); gap: 16px">
          <RouterLink
            v-for="m in g.cards"
            :key="m.to"
            class="ra-card"
            :to="m.to"
            :style="{
              textDecoration: 'none',
              border: m.dashed ? '1px dashed #3a3d44' : '1px solid #2c2e34',
              padding: '24px', display: 'flex', gap: '20px', alignItems: 'center',
            }"
          >
            <svg v-if="m.icon === 'wide'" width="96" height="80" viewBox="0 0 96 80" aria-hidden="true" style="flex: none"><rect x="3" y="3" width="90" height="74" fill="none" stroke="#c9ccd1" stroke-width="3"></rect><rect x="12" y="14" width="72" height="16" fill="none" stroke="#c9ccd1" stroke-width="2"></rect><rect x="12" y="50" width="72" height="16" fill="none" stroke="#c9ccd1" stroke-width="2"></rect><line x1="12" y1="40" x2="84" y2="40" stroke="#7b4fc4" stroke-width="3"></line></svg>
            <svg v-else-if="m.icon === 'tall'" width="96" height="80" viewBox="0 0 96 80" aria-hidden="true" style="flex: none"><rect x="18" y="3" width="60" height="74" fill="none" stroke="#c9ccd1" stroke-width="3"></rect><path d="M26 12 L70 12 L58 34 L38 34 Z" fill="none" stroke="#c9ccd1" stroke-width="2"></path><circle cx="48" cy="56" r="13" fill="none" stroke="#c9ccd1" stroke-width="2"></circle><circle cx="48" cy="56" r="4" fill="#7b4fc4"></circle></svg>
            <svg v-else-if="m.icon === 'amp'" width="96" height="80" viewBox="0 0 96 80" aria-hidden="true" style="flex: none"><rect x="3" y="20" width="90" height="40" fill="none" stroke="#c9ccd1" stroke-width="3"></rect><circle cx="20" cy="40" r="5" fill="none" stroke="#c9ccd1" stroke-width="2"></circle><circle cx="36" cy="40" r="5" fill="none" stroke="#c9ccd1" stroke-width="2"></circle><circle cx="52" cy="40" r="5" fill="none" stroke="#c9ccd1" stroke-width="2"></circle><rect x="66" y="32" width="18" height="16" fill="none" stroke="#7b4fc4" stroke-width="2"></rect></svg>
            <svg v-else-if="m.icon === 'mixer'" width="96" height="80" viewBox="0 0 96 80" aria-hidden="true" style="flex: none"><rect x="14" y="3" width="68" height="74" fill="none" stroke="#c9ccd1" stroke-width="3"></rect><line x1="30" y1="16" x2="30" y2="64" stroke="#c9ccd1" stroke-width="2"></line><line x1="48" y1="16" x2="48" y2="64" stroke="#c9ccd1" stroke-width="2"></line><line x1="66" y1="16" x2="66" y2="64" stroke="#c9ccd1" stroke-width="2"></line><rect x="26" y="30" width="8" height="6" fill="#7b4fc4"></rect><rect x="44" y="46" width="8" height="6" fill="#7b4fc4"></rect><rect x="62" y="22" width="8" height="6" fill="#7b4fc4"></rect></svg>
            <svg v-else-if="m.icon === 'mic'" width="96" height="80" viewBox="0 0 96 80" aria-hidden="true" style="flex: none"><rect x="38" y="6" width="20" height="36" rx="10" fill="none" stroke="#c9ccd1" stroke-width="3"></rect><path d="M28 36 a20 20 0 0 0 40 0" fill="none" stroke="#c9ccd1" stroke-width="3"></path><line x1="48" y1="56" x2="48" y2="70" stroke="#c9ccd1" stroke-width="3"></line><line x1="38" y1="70" x2="58" y2="70" stroke="#7b4fc4" stroke-width="3"></line></svg>
            <svg v-else width="96" height="80" viewBox="0 0 96 80" aria-hidden="true" style="flex: none"><rect x="12" y="12" width="72" height="56" fill="none" stroke="#c9ccd1" stroke-width="3"></rect><line x1="12" y1="40" x2="84" y2="40" stroke="#3a3d44" stroke-width="2"></line><circle cx="48" cy="40" r="6" fill="#7b4fc4"></circle></svg>
            <div style="display: flex; flex-direction: column; gap: 4px; min-width: 0">
              <div style="font-family: 'Big Shoulders Display', sans-serif; font-weight: 900; font-size: 1.9rem; line-height: 1" :style="{ color: m.dashed ? '#9a9ea6' : '#e6e8eb' }">
                {{ m.name }} <span v-if="m.count" style="color: #7c808a; font-size: 1.2rem">{{ m.count }}</span>
              </div>
              <div style="font-size: 14px">{{ m.subline }}</div>
              <div v-if="m.footline" style="font-size: 12px; color: #9a9ea6">{{ m.footline }}</div>
            </div>
          </RouterLink>
        </div>
      </div>
    </section>

    <section id="plates" style="border-top: 1px solid #2c2e34; background: #18191d; scroll-margin-top: 64px">
      <div style="max-width: 1200px; margin: 0 auto; padding: 88px 24px; display: flex; flex-direction: column; gap: 40px">
        <div style="display: flex; flex-direction: column; gap: 8px">
          <div style="font-size: 12px; letter-spacing: 3px; color: #7c808a">{{ sections.plates }}</div>
          <h2 style="margin: 0; font-family: 'Big Shoulders Stencil Display', sans-serif; font-weight: 900; font-size: clamp(2.8rem, 6vw, 4.5rem); line-height: 1; color: #e6e8eb">SCAN A BOX</h2>
        </div>
        <ol style="margin: 0; padding: 0; list-style: none; display: grid; grid-template-columns: repeat(auto-fit, minmax(240px, 1fr)); gap: 16px">
          <li v-for="s in scanSteps" :key="s.n" style="border-top: 3px solid #f2c230; padding-top: 18px; display: flex; flex-direction: column; gap: 6px">
            <div style="font-family: 'Big Shoulders Display', sans-serif; font-weight: 900; font-size: 2.4rem; line-height: 1; color: #f2c230">{{ s.n }}</div>
            <div style="font-weight: 600; color: #e6e8eb">{{ s.title }}</div>
            <div style="font-size: 14px; color: #9a9ea6">{{ s.body }}</div>
          </li>
        </ol>
        <RouterLink class="ra-btn" to="/b/218-01" style="align-self: flex-start; text-decoration: none; border: 2px solid #c9ccd1; padding: 13px 20px; text-transform: uppercase; letter-spacing: 1px">
          Example: RDNT-218-01 →
        </RouterLink>
      </div>
    </section>

    <section id="log" style="border-top: 1px solid #2c2e34; scroll-margin-top: 64px">
      <div style="max-width: 1200px; margin: 0 auto; padding: 88px 24px; display: flex; flex-direction: column; gap: 32px">
        <div style="display: flex; flex-wrap: wrap; justify-content: space-between; align-items: flex-end; gap: 16px">
          <div style="display: flex; flex-direction: column; gap: 8px">
            <div style="font-size: 12px; letter-spacing: 3px; color: #7c808a">{{ sections.log }}</div>
            <h2 style="margin: 0; font-family: 'Big Shoulders Stencil Display', sans-serif; font-weight: 900; font-size: clamp(2.8rem, 6vw, 4.5rem); line-height: 1; color: #e6e8eb">BUILD LOG</h2>
          </div>
          <RouterLink class="ra-link" to="/log" style="font-size: 13px; letter-spacing: 1px; text-transform: uppercase">All entries →</RouterLink>
        </div>
        <div v-if="logPosts && logPosts.length" style="display: grid; grid-template-columns: repeat(auto-fit, minmax(280px, 1fr)); gap: 16px">
          <RouterLink
            v-for="p in logPosts"
            :key="p.slug"
            class="ra-card"
            :to="`/log/${p.slug}`"
            style="text-decoration: none; border: 1px solid #2c2e34; padding: 24px; display: flex; flex-direction: column; gap: 12px"
          >
            <div style="display: flex; justify-content: space-between; font-size: 12px; letter-spacing: 2px; color: #7c808a"><span>{{ p.number }}</span><span>{{ fmtLogDate(p.publishedAt) }}</span></div>
            <div style="font-family: 'Big Shoulders Display', sans-serif; font-weight: 900; font-size: 1.9rem; line-height: 1.05; color: #e6e8eb">{{ p.title }}</div>
            <div style="font-size: 14px; color: #9a9ea6">{{ p.summary }}</div>
            <div style="font-size: 12px; color: #f2c230; margin-top: auto">Read →</div>
          </RouterLink>
        </div>
        <div v-else-if="logPosts && logPosts.length === 0" style="border: 1px dashed #3a3d44; padding: 32px; color: #7c808a; font-size: 14px">
          No log posts yet. <RouterLink class="ra-link" to="/log">See all entries →</RouterLink>
        </div>
        <div v-else style="border: 1px dashed #3a3d44; padding: 32px; color: #7c808a; font-size: 14px">Loading build log…</div>
      </div>
    </section>

    <section id="data" style="border-top: 1px solid #2c2e34; background: #18191d; scroll-margin-top: 64px">
      <div style="max-width: 1200px; margin: 0 auto; padding: 88px 24px; display: flex; flex-wrap: wrap; gap: 48px">
        <div style="flex: 1 1 360px; display: flex; flex-direction: column; gap: 14px">
          <div style="font-size: 12px; letter-spacing: 3px; color: #7c808a">{{ sections.data }}</div>
          <h2 style="margin: 0; font-family: 'Big Shoulders Stencil Display', sans-serif; font-weight: 900; font-size: clamp(2.8rem, 6vw, 4.5rem); line-height: 1; color: #e6e8eb">{{ dataTitle }}</h2>
          <p style="margin: 0; color: #b4b8bf">{{ dataLede }}</p>
          <div style="font-size: 13px; color: #7c808a">
            Data
            <a v-if="contentValues['data.licenceUrl']" :href="contentValues['data.licenceUrl']" target="_blank" rel="noopener" class="ra-link">{{ contentValues["data.licence"] }}</a>
            <span v-else>{{ contentValues["data.licence"] }}</span>
            ·
            <a v-if="contentValues['data.repoUrl']" :href="contentValues['data.repoUrl']" target="_blank" rel="noopener" class="ra-link">Generator repo</a>
            <span v-else>Generator code MIT</span>
          </div>
        </div>
        <div style="flex: 1 1 480px; display: flex; flex-direction: column; border-top: 1px solid #3a3d44">
          <div
            v-for="r in dataRows"
            :key="r.label"
            class="ra-row"
            style="display: flex; justify-content: space-between; align-items: center; gap: 12px; padding: 16px 8px; border-bottom: 1px solid #3a3d44; color: #7c808a"
          >
            <span>{{ r.label }}</span><span style="font-size: 12px">{{ r.fmt }} — coming soon</span>
          </div>
        </div>
      </div>
    </section>

    <section id="book" style="border-top: 1px solid #2c2e34; scroll-margin-top: 64px">
      <div style="max-width: 1200px; margin: 0 auto; padding: 88px 24px; display: flex; flex-wrap: wrap; gap: 48px">
        <div style="flex: 1 1 360px; display: flex; flex-direction: column; gap: 18px">
          <div style="font-size: 12px; letter-spacing: 3px; color: #7c808a">{{ sections.book }}</div>
          <h2 style="margin: 0; font-family: 'Big Shoulders Stencil Display', sans-serif; font-weight: 900; font-size: clamp(2.8rem, 6vw, 4.5rem); line-height: 1; color: #f2c230">{{ bookingTitle }}</h2>
          <p style="margin: 0; color: #b4b8bf">{{ bookingLede }}</p>
          <ul style="margin: 0; padding: 0; list-style: none; display: flex; flex-direction: column; gap: 10px; font-size: 14px">
            <li v-for="n in bookingNotes" :key="n" style="display: flex; gap: 10px"><span aria-hidden="true" style="color: #f2c230">▲</span><span>{{ n }}</span></li>
          </ul>
        </div>
        <form style="flex: 1 1 460px; display: flex; flex-direction: column; gap: 16px; border: 1px solid #2c2e34; padding: 28px" @submit.prevent="submitBooking" @input="bookingState = 'idle'">
          <div style="display: grid; grid-template-columns: repeat(auto-fit, minmax(180px, 1fr)); gap: 16px">
            <label style="display: flex; flex-direction: column; gap: 6px; font-size: 12px; letter-spacing: 1px; text-transform: uppercase; color: #9a9ea6">Crew / event<input v-model="booking.crew" required type="text" name="crew" style="background: #121214; color: #e6e8eb; border: 1px solid #3a3d44; padding: 12px; text-transform: none; letter-spacing: 0" /></label>
            <label style="display: flex; flex-direction: column; gap: 6px; font-size: 12px; letter-spacing: 1px; text-transform: uppercase; color: #9a9ea6">Date<input v-model="booking.date" required type="date" name="date" style="background: #121214; color: #e6e8eb; border: 1px solid #3a3d44; padding: 11px; color-scheme: dark" /></label>
            <label style="display: flex; flex-direction: column; gap: 6px; font-size: 12px; letter-spacing: 1px; text-transform: uppercase; color: #9a9ea6">Expected crowd<select v-model="booking.crowd" name="crowd" style="background: #121214; color: #e6e8eb; border: 1px solid #3a3d44; padding: 12px"><option v-for="o in crowdOptions" :key="o" :value="o">{{ o }}</option></select></label>
            <label style="display: flex; flex-direction: column; gap: 6px; font-size: 12px; letter-spacing: 1px; text-transform: uppercase; color: #9a9ea6">Power on site<select v-model="booking.power" name="power" style="background: #121214; color: #e6e8eb; border: 1px solid #3a3d44; padding: 12px"><option v-for="o in powerOptions" :key="o" :value="o">{{ o }}</option></select></label>
          </div>
          <label style="display: flex; flex-direction: column; gap: 6px; font-size: 12px; letter-spacing: 1px; text-transform: uppercase; color: #9a9ea6">Tell us about the night<textarea v-model="booking.message" name="message" rows="4" style="background: #121214; color: #e6e8eb; border: 1px solid #3a3d44; padding: 12px; resize: vertical; text-transform: none; letter-spacing: 0"></textarea></label>
          <button class="ra-btn" type="submit" :disabled="bookingState === 'sending'" :style="{ background: '#f2c230', color: '#121214', border: 0, fontWeight: 600, fontSize: '15px', padding: '16px 22px', textTransform: 'uppercase', letterSpacing: '1px', cursor: bookingState === 'sending' ? 'wait' : 'pointer' }">
            {{ bookingState === "sending" ? "Sending…" : "Send to the burrow" }}
          </button>
          <div v-if="bookingState === 'sent' || bookingState === 'error'" aria-live="polite" style="font-size: 13px; color: #f2c230">
            {{ bookingState === "sent" ? "Received. The burrow will reply to confirm." : "Something chewed through the cable — your request didn't send. Try again, or email booking@rodentacoustics.ca." }}
          </div>
          <div style="font-size: 12px; color: #7c808a">
            Goes to booking@rodentacoustics.ca. No location needed yet. ·
            <RouterLink class="ra-link" to="/terms">Booking terms</RouterLink> ·
            <RouterLink class="ra-link" to="/privacy">Privacy</RouterLink>
          </div>
        </form>
      </div>
    </section>
  </main>
</template>
