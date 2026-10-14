// Package printgen generates printable SVG plates and serves shared stencil
// assets. Plates use <text> elements (not outlined paths) so the operator
// can run "Object to Path" in Inkscape at cut time — keeps the Go code free
// of font metrics. Shared stencils and per-model box stencils are static
// assets under ./assets, copied verbatim from initial/print/stencils.
package printgen

import (
	"embed"
	"fmt"
	"io"
	"strings"

	qrcode "github.com/skip2/go-qrcode"
)

//go:embed assets/*.svg assets/box/*.svg
var assets embed.FS

// Origin is the public site the QR code points at. Overridable in tests.
var Origin = "https://rodentacoustics.ca"

// Box carries the minimal info a plate needs. The caller (admin handler)
// loads the model separately when it needs the name/tagline.
type Box struct {
	BoxID     string // 218-01
	Serial    string // RA-A218-001-26-0
	ModelSlug string // 218, mh2
	ModelName string // RDNT-218
	Rev       string // A, B, C…
}

// QRPlateSVG returns the 60×60mm QR plate for the box (positive: black on
// white). Pure vector — every QR module is a 1-unit rect in a path.
func QRPlateSVG(b Box) (string, error) {
	qr, err := qrcode.New(Origin+"/b/"+b.BoxID, qrcode.Medium)
	if err != nil {
		return "", fmt.Errorf("qr: %w", err)
	}
	return qrBitmapSVG(qr.Bitmap(), "#000", "#fff"), nil
}

// QRPlateInvertedSVG is the same plate with inverted colours for printing
// on dark substrates. Cut and engrave groups stay identical.
func QRPlateInvertedSVG(b Box) (string, error) {
	qr, err := qrcode.New(Origin+"/b/"+b.BoxID, qrcode.Medium)
	if err != nil {
		return "", fmt.Errorf("qr: %w", err)
	}
	return qrBitmapSVG(qr.Bitmap(), "#fff", "#000"), nil
}

// SpecPlateSVG returns the 120×70mm spec plate. All text is <text> so the
// operator outlines it in Inkscape before sending to the cutter. Layout
// mirrors initial/print/plates/<box>-spec.svg: two columns, model on the
// left, serial + rev + service year on the right, all of it readable from
// across the room.
func SpecPlateSVG(b Box) string {
	var out strings.Builder
	out.WriteString(`<?xml version="1.0" encoding="UTF-8"?>
<svg xmlns="http://www.w3.org/2000/svg" width="120mm" height="70mm" viewBox="0 0 120 70">
<title>Spec plate `)
	out.WriteString(escape(b.BoxID))
	out.WriteString(`</title>
<g id="engrave" fill="#000000">
  <text x="6" y="14" font-family="'Big Shoulders Stencil Display','Big Shoulders Display',Impact,sans-serif" font-weight="900" font-size="9" letter-spacing="0.4" fill="#000">RDNT</text>
  <text x="6" y="32" font-family="'Big Shoulders Display',Impact,sans-serif" font-weight="900" font-size="20" letter-spacing="0.5" fill="#000">`)
	out.WriteString(escape(b.ModelName))
	out.WriteString(`</text>
  <text x="6" y="44" font-family="'IBM Plex Mono',monospace" font-size="5" letter-spacing="0.5" fill="#000">BOX `)
	out.WriteString(escape(b.BoxID))
	out.WriteString(` · REV `)
	out.WriteString(escape(b.Rev))
	out.WriteString(`</text>
  <text x="6" y="56" font-family="'IBM Plex Mono',monospace" font-size="5" letter-spacing="0.5" fill="#000">SCAN PLATE → /b/`)
	out.WriteString(escape(b.BoxID))
	out.WriteString(`</text>
  <text x="114" y="56" text-anchor="end" font-family="'IBM Plex Mono',monospace" font-size="5" letter-spacing="0.5" fill="#000">S/N `)
	out.WriteString(escape(b.Serial))
	out.WriteString(`</text>
  <text x="6" y="64" font-family="'IBM Plex Mono',monospace" font-size="4" letter-spacing="0.3" fill="#000">rodentacoustics.ca</text>
</g>
<g id="cut" fill="none" stroke="#ff0000" stroke-width="0.1">
  <path d="M3 0h114q3 0 3 3v64q0 3 -3 3h-114q-3 0 -3 -3v-64q0 -3 3 -3Z"/>
  <path d="M3.4 5a1.6 1.6 0 1 0 3.2 0a1.6 1.6 0 1 0 -3.2 0Z"/>
  <path d="M113.4 5a1.6 1.6 0 1 0 3.2 0a1.6 1.6 0 1 0 -3.2 0Z"/>
  <path d="M3.4 65a1.6 1.6 0 1 0 3.2 0a1.6 1.6 0 1 0 -3.2 0Z"/>
  <path d="M113.4 65a1.6 1.6 0 1 0 3.2 0a1.6 1.6 0 1 0 -3.2 0Z"/>
</g>
</svg>`)
	return out.String()
}

// BoxStencilSVG returns the cut-only stencil for a box. The shape is per
// model (one file per model slug in assets/box), but the <title> is stamped
// with the actual box-id so the operator can match the stencil to the unit.
func BoxStencilSVG(b Box) (string, error) {
	path := "assets/box/" + b.ModelSlug + "-100mm.svg"
	data, err := assets.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("stencil for %s: %w", b.ModelSlug, err)
	}
	s := string(data)
	// Stamp the box-id in the title. The path data is untouched.
	if i := strings.Index(s, "<title>"); i >= 0 {
		j := strings.Index(s[i:], "</title>")
		if j >= 0 {
			s = s[:i+len("<title>")] + b.BoxID + s[i+j:]
		}
	}
	return s, nil
}

// SharedStencil returns the raw contents of a shared stencil asset by name
// (e.g. "rdnt-80mm", "case-03-60mm", "this-side-up-40mm").
func SharedStencil(name string) (string, error) {
	if !strings.HasSuffix(name, ".svg") {
		name += ".svg"
	}
	if strings.Contains(name, "/") || strings.Contains(name, "..") {
		return "", fmt.Errorf("invalid stencil name")
	}
	data, err := assets.ReadFile("assets/" + name)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// WriteAsset copies an embedded asset to w (used by the sheet endpoint to
// inline stencils into a composite print layout).
func WriteAsset(path string, w io.Writer) error {
	data, err := assets.ReadFile(path)
	if err != nil {
		return err
	}
	_, err = w.Write(data)
	return err
}

// qrBitmapSVG builds the SVG body for a QR bitmap. dark/light are CSS
// colours so the operator can invert in the cutter software if needed.
func qrBitmapSVG(bitmap [][]bool, dark, light string) string {
	n := len(bitmap)
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>
<svg xmlns="http://www.w3.org/2000/svg" width="60mm" height="60mm" viewBox="0 0 `)
	b.WriteString(itoa(n))
	b.WriteByte(' ')
	b.WriteString(itoa(n))
	b.WriteString(`" shape-rendering="crispEdges">
<g id="engrave"><rect width="100%" height="100%" fill="`)
	b.WriteString(light)
	b.WriteString(`"/><path fill="`)
	b.WriteString(dark)
	b.WriteString(`" d="`)
	for y, row := range bitmap {
		for x, on := range row {
			if on {
				b.WriteString("M")
				b.WriteString(itoa(x))
				b.WriteByte(' ')
				b.WriteString(itoa(y))
				b.WriteString("h1v1h-1z")
			}
		}
	}
	b.WriteString(`"/></g>
<g id="cut" fill="none" stroke="#ff0000" stroke-width="0.1">
  <path d="M3 0h54q3 0 3 3v54q0 3 -3 3h-54q-3 0 -3 -3v-54q0 -3 3 -3Z"/>
  <path d="M3.4 5a1.6 1.6 0 1 0 3.2 0a1.6 1.6 0 1 0 -3.2 0Z"/>
  <path d="M53.4 5a1.6 1.6 0 1 0 3.2 0a1.6 1.6 0 1 0 -3.2 0Z"/>
  <path d="M3.4 53a1.6 1.6 0 1 0 3.2 0a1.6 1.6 0 1 0 -3.2 0Z"/>
  <path d="M53.4 53a1.6 1.6 0 1 0 3.2 0a1.6 1.6 0 1 0 -3.2 0Z"/>
</g>
</svg>`)
	return b.String()
}

func itoa(n int) string { return fmt.Sprintf("%d", n) }
func escape(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", "\"", "&quot;").Replace(s)
}
