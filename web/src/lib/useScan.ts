// Serial / box-ID lookup and in-browser QR scanning — composable port of
// initial/public/static/scan.js. Same states, same regexes, same behaviour.
// Lookup stays synchronous over the live register (src/lib/register.ts):
// seed data for instant feedback, swapped for /api/v1/units once it answers.
import { computed, onBeforeUnmount, ref, type Ref } from "vue";
import type { Unit } from "../data/units";
import { currentUnits, useRegister } from "./register";
import { luhn } from "../lib/serial";

export type ScanState = "empty" | "format" | "check" | "unknown" | "ok";

export interface ScanResult {
  state: ScanState;
  expected?: number;
  unit?: Unit;
}

// Mirrors lookup() in the original scan.js exactly.
export function lookup(raw: string): ScanResult {
  const spaced = raw.toUpperCase().replace(/\s+/g, "");
  const q = spaced.replace(/-/g, "");
  if (!q) return { state: "empty" };
  const s = q.match(/^RA([A-Z])([A-Z0-9]{2,4})(\d{3})(\d{2})(\d)$/);
  if (s && (spaced.indexOf("-") < 0 || /^RA-?[A-Z][A-Z0-9]{2,4}-\d{3}-\d{2}-\d$/.test(spaced))) {
    const want = luhn(s[1] + s[2] + s[3] + s[4]);
    if (want !== Number(s[5])) return { state: "check", expected: want };
    const hit = currentUnits().find((u) => u.serial.replace(/-/g, "") === q);
    return hit ? { state: "ok", unit: hit } : { state: "unknown" };
  }
  const byId = currentUnits().find((u) => u.boxId.replace(/-/g, "").toUpperCase() === q);
  if (byId) return { state: "ok", unit: byId };
  return { state: "format" };
}

declare global {
  interface Window {
    BarcodeDetector?: new (opts: { formats: string[] }) => {
      detect(src: CanvasImageSource): Promise<{ rawValue: string }[]>;
    };
  }
}

export function useScan(input: Ref<string>) {
  useRegister(); // refresh the register from the API in the background
  const result = computed<ScanResult>(() => lookup(input.value));
  const camMsg = ref("Point at the plate under the spec plate");
  const cameraSupported =
    typeof window !== "undefined" && "BarcodeDetector" in window && !!navigator.mediaDevices;
  const cameraActive = ref(false);

  let stream: MediaStream | null = null;
  let stopped = false;

  function stopCamera() {
    stopped = true;
    stream?.getTracks().forEach((t) => t.stop());
    stream = null;
    cameraActive.value = false;
  }

  onBeforeUnmount(stopCamera);

  async function startCamera(video: HTMLVideoElement, onHit: (unit: Unit) => void) {
    if (!cameraSupported) return;
    stopped = false;
    const detector = new window.BarcodeDetector!({ formats: ["qr_code"] });
    try {
      stream = await navigator.mediaDevices.getUserMedia({ video: { facingMode: "environment" } });
    } catch {
      camMsg.value = "No camera access. Type the serial below.";
      return;
    }
    video.srcObject = stream;
    cameraActive.value = true;
    await video.play();
    camMsg.value = "Looking for a plate…";
    const tick = async () => {
      if (stopped) return;
      try {
        const codes = await detector.detect(video);
        const hit = codes
          .map((c) => c.rawValue)
          .find((v) => /\/b\/[\w-]+\/?$/.test(v));
        if (hit) {
          const id = hit.replace(/\/$/, "").split("/").pop()!;
          input.value = id;
          const r = lookup(id);
          stopCamera();
          if (r.state === "ok" && r.unit) onHit(r.unit);
          return;
        }
      } catch {
        // detection hiccup — keep scanning
      }
      if (!stopped) requestAnimationFrame(tick);
    };
    tick();
  }

  return { result, camMsg, cameraSupported, cameraActive, startCamera, stopCamera };
}
