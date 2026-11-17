import { describe, expect, it } from "vitest";
import { isWipMode, shouldShowGate, WIP_DISMISS_KEY } from "./wip";

describe("wip gate", () => {
  it("shows only in wip mode", () => {
    expect(isWipMode("wip")).toBe(true);
    expect(isWipMode("live")).toBe(false);
    expect(isWipMode("")).toBe(false);
  });

  it("fails open on odd admin input", () => {
    // A typo in /admin/content must never trap visitors behind the splash.
    expect(isWipMode("WIP")).toBe(true);
    expect(isWipMode(" wip ")).toBe(true);
    expect(isWipMode("wipp")).toBe(false);
  });

  it("stays down once dismissed", () => {
    expect(shouldShowGate("wip", false)).toBe(true);
    expect(shouldShowGate("wip", true)).toBe(false);
    expect(shouldShowGate("live", false)).toBe(false);
  });

  it("has a stable, namespaced dismiss key", () => {
    // Renaming this key would re-show the splash to every past visitor.
    expect(WIP_DISMISS_KEY).toBe("ra-wip-dismissed");
  });
});
