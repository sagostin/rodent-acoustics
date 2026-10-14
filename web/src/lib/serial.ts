// Serial system: RA-<series><model>-<nnn>-<yy>-<check>, Luhn check digit
// (letters as A=10…Z=35). This is the instant-feedback port of the
// authoritative Go implementation in api/internal/serial — keep in lockstep.
// Cross-language test vectors: the six issued serials in serial.test.ts.

export interface ParsedSerial {
  series: string; // A = clone, B = built in the burrow, M = bought-in monitor rig
  model: string;  // 218, MH2, JM, TH…
  number: number; // production №, rig-wide, never reused
  year: number;   // two-digit service year
  check: number;
}

const RE = /^RA([A-Z])([A-Z0-9]{2,4})(\d{3})(\d{2})(\d)$/;

export function normalize(s: string): string {
  return s.toUpperCase().replace(/\s+/g, "").replace(/-/g, "");
}

// Luhn over a payload with letters as A=10…Z=35. Mirrors internal/serial in
// the Go API; also used by the scan page for instant check-digit feedback.
export function luhn(payload: string): number {
  let digits = "";
  for (const c of payload) {
    digits += /[0-9]/.test(c) ? c : String(c.charCodeAt(0) - 55);
  }
  let sum = 0;
  for (let j = 0; j < digits.length; j++) {
    let d = Number(digits[digits.length - 1 - j]);
    if (j % 2 === 0) {
      d *= 2;
      if (d > 9) d -= 9;
    }
    sum += d;
  }
  return (10 - (sum % 10)) % 10;
}

export function parse(s: string): ParsedSerial | null {
  const m = normalize(s).match(RE);
  if (!m) return null;
  return {
    series: m[1],
    model: m[2],
    number: Number(m[3]),
    year: Number(m[4]),
    check: Number(m[5]),
  };
}

export function checkDigit(s: string): number | null {
  const p = parse(s);
  if (!p) return null;
  const pad = (n: number, w: number) => String(n).padStart(w, "0");
  return luhn(`${p.series}${p.model}${pad(p.number, 3)}${pad(p.year, 2)}`);
}

export function validate(s: string): boolean {
  const p = parse(s);
  if (!p) return false;
  return checkDigit(s) === p.check;
}
