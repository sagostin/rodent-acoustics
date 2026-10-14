// Work-in-progress gate — pure decision logic, kept DOM-free so vitest
// (node environment) can cover it the same way serial.test.ts covers the
// serial rules. The component lives in components/WipGate.vue.

/** localStorage key recording that the visitor has dismissed the splash. */
export const WIP_DISMISS_KEY = "ra-wip-dismissed";

/** The site.mode SiteContent value that keeps the splash up. Anything else
 *  ("live", "", a typo from the admin editor) means the gate stays down —
 *  fail open, never trap visitors behind a mis-typed key. */
export function isWipMode(mode: string): boolean {
  return mode.trim().toLowerCase() === "wip";
}

/** The gate shows only in wip mode and only before the visitor has
 *  dismissed it this browser. */
export function shouldShowGate(mode: string, dismissed: boolean): boolean {
  return isWipMode(mode) && !dismissed;
}
