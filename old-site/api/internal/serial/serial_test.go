package serial

import "testing"

// The six issued serials are the cross-language test vectors: the JS port in
// the web app must agree with every assertion in this file.
var issued = []struct {
	serial string
	boxID  string
}{
	{"RA-A218-001-26-0", "218-01"},
	{"RA-A218-002-26-8", "218-02"},
	{"RA-A218-003-26-6", "218-03"},
	{"RA-A218-004-26-4", "218-04"},
	{"RA-AMH2-005-26-9", "MH2-01"},
	{"RA-AMH2-006-26-7", "MH2-02"},
}

func TestIssuedSerialsValidate(t *testing.T) {
	for _, tc := range issued {
		if !Validate(tc.serial) {
			t.Errorf("issued serial %s does not validate", tc.serial)
		}
	}
}

func TestValidateAcceptsUnformatted(t *testing.T) {
	if !Validate("ra a218 001 26 0") {
		t.Error("lowercase/spaced form should validate")
	}
	if !Validate("RAA218001260") {
		t.Error("bare form should validate")
	}
}

func TestValidateRejectsBadCheckDigit(t *testing.T) {
	if Validate("RA-A218-001-26-1") {
		t.Error("wrong check digit must not validate")
	}
}

func TestValidateRejectsMalformed(t *testing.T) {
	for _, s := range []string{"", "218-01", "RA-218-001-26-0", "RA-A218-01-26-0", "RA-A218-001-260-0", "XX-A218-001-26-0"} {
		if Validate(s) {
			t.Errorf("%q should not validate", s)
		}
	}
}

func TestParse(t *testing.T) {
	p, ok := Parse("RA-AMH2-005-26-9")
	if !ok {
		t.Fatal("parse failed")
	}
	if p.Series != "A" || p.Model != "MH2" || p.Number != 5 || p.Year != 26 || p.Check != 9 {
		t.Errorf("unexpected parse: %+v", p)
	}
}

func TestMintRoundTrip(t *testing.T) {
	for _, tc := range issued {
		p, _ := Parse(tc.serial)
		got, err := Mint(p.Series, p.Model, p.Number, p.Year)
		if err != nil {
			t.Fatalf("mint: %v", err)
		}
		if got != tc.serial {
			t.Errorf("Mint round trip: got %s, want %s", got, tc.serial)
		}
	}
}

func TestMintRejectsBadInput(t *testing.T) {
	if _, err := Mint("AB", "218", 1, 26); err == nil {
		t.Error("two-letter series must fail")
	}
	if _, err := Mint("A", "2", 1, 26); err == nil {
		t.Error("one-char model must fail")
	}
	if _, err := Mint("A", "218", 1000, 26); err == nil {
		t.Error("number > 999 must fail")
	}
}
