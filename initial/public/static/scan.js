// Serial / box ID lookup and in-browser QR scanning. No network calls:
// the register is embedded in the page, and decoding happens on the phone.
(function () {
  "use strict";
  var data = JSON.parse(document.getElementById("ra-units").textContent);
  var units = data.units;
  var $ = function (id) { return document.getElementById(id); };
  var states = ["ra-empty", "ra-format", "ra-check", "ra-unknown", "ra-ok"];

  // Luhn over the payload, letters as A=10…Z=35. Mirrors internal/serial.
  function luhn(payload) {
    var digits = "";
    for (var i = 0; i < payload.length; i++) {
      var c = payload[i];
      digits += /[0-9]/.test(c) ? c : String(c.charCodeAt(0) - 55);
    }
    var sum = 0;
    for (var j = 0; j < digits.length; j++) {
      var d = Number(digits[digits.length - 1 - j]);
      if (j % 2 === 0) { d *= 2; if (d > 9) d -= 9; }
      sum += d;
    }
    return (10 - (sum % 10)) % 10;
  }

  function show(id) {
    states.forEach(function (s) { $(s).hidden = s !== id; });
  }

  function lookup(raw) {
    var spaced = raw.toUpperCase().replace(/\s+/g, "");
    var q = spaced.replace(/-/g, "");
    if (!q) return { state: "ra-empty" };
    var s = q.match(/^RA([A-Z])([A-Z0-9]{2,4})(\d{3})(\d{2})(\d)$/);
    if (s && (spaced.indexOf("-") < 0 || /^RA-?[A-Z][A-Z0-9]{2,4}-\d{3}-\d{2}-\d$/.test(spaced))) {
      var want = luhn(s[1] + s[2] + s[3] + s[4]);
      if (want !== Number(s[5])) return { state: "ra-check", expected: want };
      var hit = units.find(function (u) { return u.serial.replace(/-/g, "") === q; });
      return hit ? { state: "ra-ok", unit: hit } : { state: "ra-unknown" };
    }
    var byId = units.find(function (u) { return u.id.replace(/-/g, "") === q; });
    if (byId) return { state: "ra-ok", unit: byId };
    return { state: "ra-format" };
  }

  function render(raw) {
    var r = lookup(raw);
    show(r.state);
    if (r.state === "ra-check") $("ra-expected").textContent = r.expected;
    if (r.state === "ra-ok") {
      $("ra-ok").href = r.unit.href;
      $("ra-n").textContent = r.unit.n;
      $("ra-id").textContent = r.unit.id;
      $("ra-meta").textContent = r.unit.serial + " · " + r.unit.model;
    }
    return r;
  }

  var input = $("ra-q");
  input.addEventListener("input", function () { render(input.value); });
  var param = new URLSearchParams(location.search).get("s");
  if (param) { input.value = param; render(param); }

  // Camera: BarcodeDetector where the browser has it (Chrome on Android).
  var start = $("ra-start");
  if (!("BarcodeDetector" in window) || !navigator.mediaDevices) {
    start.disabled = true;
    start.textContent = "Use your camera app to scan";
    start.style.opacity = "0.6";
    return;
  }
  start.addEventListener("click", function () {
    var video = $("ra-video");
    var detector = new window.BarcodeDetector({ formats: ["qr_code"] });
    navigator.mediaDevices.getUserMedia({ video: { facingMode: "environment" } }).then(function (stream) {
      video.srcObject = stream;
      video.hidden = false;
      video.play();
      start.hidden = true;
      $("ra-cam-msg").textContent = "Looking for a plate…";
      var stop = function () { stream.getTracks().forEach(function (t) { t.stop(); }); };
      var tick = function () {
        detector.detect(video).then(function (codes) {
          var hit = codes.map(function (c) { return c.rawValue; }).find(function (v) { return /\/b\/[\w-]+\/?$/.test(v); });
          if (!hit) return requestAnimationFrame(tick);
          var id = hit.replace(/\/$/, "").split("/").pop();
          input.value = id;
          var r = render(id);
          stop();
          if (r.state === "ra-ok") location.href = r.unit.href;
        }).catch(function () { requestAnimationFrame(tick); });
      };
      tick();
    }).catch(function () {
      $("ra-cam-msg").textContent = "No camera access. Type the serial below.";
    });
  });
})();
