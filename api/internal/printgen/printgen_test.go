package printgen

import (
	"strings"
	"testing"
)

func TestQRPlateSVG(t *testing.T) {
	s, err := QRPlateSVG(Box{BoxID: "218-01", Serial: "RA-A218-001-26-0", ModelSlug: "218", ModelName: "RDNT-218", Rev: "A"})
	if err != nil {
		t.Fatal(err)
	}
	must := []string{
		`<?xml version="1.0"`,
		`width="60mm"`,
		`height="60mm"`,
		`id="engrave"`,
		`id="cut"`,
		`stroke="#ff0000"`,
		`stroke-width="0.1"`,
	}
	for _, m := range must {
		if !strings.Contains(s, m) {
			t.Errorf("missing %q in plate", m)
		}
	}
}

func TestQRPlateInvertedSVG(t *testing.T) {
	s, err := QRPlateInvertedSVG(Box{BoxID: "218-01", ModelSlug: "218", ModelName: "RDNT-218"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(s, `fill="#000"`) || !strings.Contains(s, `fill="#fff"`) {
		t.Errorf("inverted should swap dark/light: %.200s", s)
	}
}

func TestSpecPlateSVG(t *testing.T) {
	s := SpecPlateSVG(Box{BoxID: "218-01", Serial: "RA-A218-001-26-0", ModelSlug: "218", ModelName: "RDNT-218", Rev: "A"})
	must := []string{
		`width="120mm"`,
		`height="70mm"`,
		`>RDNT-218<`,
		`BOX 218-01 · REV A`,
		`S/N RA-A218-001-26-0`,
		`rodentacoustics.ca`,
		`id="cut"`,
	}
	for _, m := range must {
		if !strings.Contains(s, m) {
			t.Errorf("missing %q in spec plate", m)
		}
	}
}

func TestSpecPlateEscapes(t *testing.T) {
	s := SpecPlateSVG(Box{BoxID: "<weird>&\"", Serial: "S&N", ModelName: "X&Y", Rev: "A"})
	for _, bad := range []string{"<weird>&\"", "S&N", "X&Y"} {
		if strings.Contains(s, bad) {
			t.Errorf("unescaped: %q in %.200s", bad, s)
		}
	}
}

func TestBoxStencilSVG(t *testing.T) {
	s, err := BoxStencilSVG(Box{BoxID: "218-01", ModelSlug: "218"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(s, "<title>218-01</title>") {
		t.Errorf("title not stamped: %.200s", s)
	}
	if !strings.Contains(s, "id=\"cut\"") {
		t.Errorf("missing cut group")
	}
}

func TestBoxStencilUnknownModel(t *testing.T) {
	_, err := BoxStencilSVG(Box{BoxID: "x-01", ModelSlug: "nope"})
	if err == nil {
		t.Fatal("expected error for unknown model")
	}
}

func TestSharedStencil(t *testing.T) {
	for _, n := range []string{"rdnt-80mm", "case-03-60mm", "this-side-up-40mm", "handle-with-cheeks-40mm"} {
		s, err := SharedStencil(n)
		if err != nil {
			t.Errorf("%s: %v", n, err)
			continue
		}
		if !strings.Contains(s, "<svg") {
			t.Errorf("%s not an svg", n)
		}
	}
}

func TestSharedStencilRejectsTraversal(t *testing.T) {
	if _, err := SharedStencil("../models"); err == nil {
		t.Error("expected traversal to be rejected")
	}
	if _, err := SharedStencil("rdnt/../../etc"); err == nil {
		t.Error("expected traversal to be rejected")
	}
}
