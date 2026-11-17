// Every path here is a frozen URL from the static site — QR plates are
// physically printed pointing at /b/<box-id>. Do not rename public routes;
// see docs/architecture.md#url-contract.
import { createRouter, createWebHistory, type RouteMeta, type RouteRecordRaw } from "vue-router";
import { ensureSession } from "../lib/auth";

declare module "vue-router" {
  interface RouteMeta {
    title: string;
    chrome?: "full" | "compact" | "none";
    active?: "" | "rig" | "stacks" | "scan" | "log" | "data" | "about";
  }
}

const meta = (
  title: string,
  extra: Partial<RouteMeta> = {},
): RouteMeta => ({ title, ...extra });

const HomeView = () => import("../views/HomeView.vue");
const ScanView = () => import("../views/ScanView.vue");
const UnitView = () => import("../views/UnitView.vue");
const ModelView = () => import("../views/ModelView.vue");
const CoiView = () => import("../views/CoiView.vue");
const CertificateView = () => import("../views/CertificateView.vue");
const FundView = () => import("../views/FundView.vue");
const ServiceView = () => import("../views/ServiceView.vue");
const StacksView = () => import("../views/StacksView.vue");
const MethodView = () => import("../views/MethodView.vue");
const AboutView = () => import("../views/AboutView.vue");
const KitView = () => import("../views/KitView.vue");
const FaqView = () => import("../views/FaqView.vue");
const TermsView = () => import("../views/TermsView.vue");
const PrivacyView = () => import("../views/PrivacyView.vue");
const EarCareView = () => import("../views/EarCareView.vue");
const CrewView = () => import("../views/CrewView.vue");
const FoundView = () => import("../views/FoundView.vue");
const LogView = () => import("../views/LogView.vue");
const LogPostView = () => import("../views/LogPostView.vue");
const NotFoundView = () => import("../views/NotFoundView.vue");
const AdminLogin = () => import("../views/admin/AdminLogin.vue");
const AdminShell = () => import("../views/admin/AdminShell.vue");
const AdminBookings = () => import("../views/admin/AdminBookings.vue");
const AdminUnits = () => import("../views/admin/AdminUnits.vue");
const AdminModels = () => import("../views/admin/AdminModels.vue");
const AdminService = () => import("../views/admin/AdminService.vue");
const AdminFund = () => import("../views/admin/AdminFund.vue");
const AdminLog = () => import("../views/admin/AdminLog.vue");
const AdminContent = () => import("../views/admin/AdminContent.vue");
const AdminStacks = () => import("../views/admin/AdminStacks.vue");
const AdminFAQ = () => import("../views/admin/AdminFAQ.vue");
const AdminFiles = () => import("../views/admin/AdminFiles.vue");

const routes: RouteRecordRaw[] = [
  { path: "/", component: HomeView, meta: meta("Rodent Acoustics") },
  { path: "/scan", component: ScanView, meta: meta("Scan or verify a box", { chrome: "compact" }) },
  { path: "/coi", component: CoiView, meta: meta("Certificate of Inauthenticity", { active: "rig" }) },
  { path: "/coi/:serial", component: CertificateView, meta: meta("Certificate", { chrome: "none" }) },
  { path: "/b/:boxId", component: UnitView, meta: meta("Box", { chrome: "compact" }) },
  { path: "/m/:slug", component: ModelView, meta: meta("Model", { active: "rig" }) },
  { path: "/stacks", component: StacksView, meta: meta("Stack configs", { active: "stacks" }) },
  { path: "/fund", component: FundView, meta: meta("Wear fund", { active: "data" }) },
  { path: "/service", component: ServiceView, meta: meta("Service log", { active: "data" }) },
  { path: "/method", component: MethodView, meta: meta("Methodology", { active: "data" }) },
  { path: "/about", component: AboutView, meta: meta("About", { active: "about" }) },
  { path: "/kit", component: KitView, meta: meta("Promoter kit") },
  { path: "/faq", component: FaqView, meta: meta("FAQ") },
  { path: "/terms", component: TermsView, meta: meta("Booking terms") },
  { path: "/privacy", component: PrivacyView, meta: meta("Privacy") },
  { path: "/ear-care", component: EarCareView, meta: meta("Ear care") },
  { path: "/crew", component: CrewView, meta: meta("Join the burrow") },
  { path: "/found", component: FoundView, meta: meta("Box not found") },
  // Build log — additive route (Phase 3), nav "Log" points here.
  { path: "/log", component: LogView, meta: meta("Build log", { active: "log" }) },
  { path: "/log/:slug", component: LogPostView, meta: meta("Build log post", { active: "log", chrome: "compact" }) },
  // Admin portal — new in Phase 3, not part of the frozen URL contract.
  // chrome: "none" because AdminShell renders its own chrome.
  { path: "/admin/login", component: AdminLogin, meta: meta("Burrow login", { chrome: "none" }) },
  {
    path: "/admin",
    component: AdminShell,
    meta: meta("Burrow admin", { chrome: "none" }),
    children: [
      { path: "", redirect: "/admin/bookings" },
      { path: "bookings", component: AdminBookings, meta: meta("Bookings", { chrome: "none" }) },
      { path: "units", component: AdminUnits, meta: meta("Units", { chrome: "none" }) },
      { path: "models", component: AdminModels, meta: meta("Model catalog", { chrome: "none" }) },
      { path: "service", component: AdminService, meta: meta("Service entries", { chrome: "none" }) },
      { path: "fund", component: AdminFund, meta: meta("Wear fund", { chrome: "none" }) },
      { path: "log", component: AdminLog, meta: meta("Build log", { chrome: "none" }) },
      { path: "content", component: AdminContent, meta: meta("Site content", { chrome: "none" }) },
      { path: "stacks", component: AdminStacks, meta: meta("Stack configs", { chrome: "none" }) },
      { path: "faq", component: AdminFAQ, meta: meta("FAQ", { chrome: "none" }) },
      { path: "files", component: AdminFiles, meta: meta("Files", { chrome: "none" }) },
    ],
  },
  { path: "/:pathMatch(.*)*", component: NotFoundView, meta: meta("Not found") },
];

export const router = createRouter({
  history: createWebHistory(),
  routes,
  scrollBehavior(to, _from, saved) {
    if (saved) return saved;
    // Sections on the home page carry scroll-margin-top: 64px, so a plain
    // hash scroll lands correctly under the sticky header.
    if (to.hash) return { el: to.hash };
    return { top: 0 };
  },
});

router.afterEach((to) => {
  document.title = to.path === "/"
    ? "Rodent Acoustics"
    : `${to.meta.title} · Rodent Acoustics`;
});

// Admin guard: everything under /admin except the login page needs a session.
router.beforeEach(async (to) => {
  if (!to.path.startsWith("/admin") || to.path === "/admin/login") return true;
  if (await ensureSession()) return true;
  return { path: "/admin/login", query: { next: to.fullPath } };
});
