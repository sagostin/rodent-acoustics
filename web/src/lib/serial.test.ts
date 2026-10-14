import { describe, expect, it } from "vitest";
import { checkDigit, normalize, parse, validate } from "./serial";

// The six issued serials are the cross-language test vectors shared with
// api/internal/serial/serial_test.go — both sides must agree on all of them.
const issued = [
  "RA-A218-001-26-0",
  "RA-A218-002-26-8",
  "RA-A218-003-26-6",
  "RA-A218-004-26-4",
  "RA-AMH2-005-26-9",
  "RA-AMH2-006-26-7",
];

describe("serial", () => {
  it("validates all issued serials", () => {
    for (const s of issued) expect(validate(s)).toBe(true);
  });

  it("accepts unformatted input", () => {
    expect(validate("ra a218 001 26 0")).toBe(true);
    expect(validate("RAA218001260")).toBe(true);
  });

  it("rejects a wrong check digit and reports the right one", () => {
    expect(validate("RA-A218-001-26-1")).toBe(false);
    expect(checkDigit("RA-A218-001-26-1")).toBe(0);
  });

  it("rejects malformed serials", () => {
    for (const s of ["", "218-01", "RA-218-001-26-0", "RA-A218-01-26-0", "RA-A218-001-260-0"]) {
      expect(validate(s)).toBe(false);
    }
  });

  it("parses segments", () => {
    expect(parse("RA-AMH2-005-26-9")).toEqual({
      series: "A", model: "MH2", number: 5, year: 26, check: 9,
    });
  });

  it("normalizes", () => {
    expect(normalize(" ra-a218-001-26-0 ")).toBe("RAA218001260");
  });
});
