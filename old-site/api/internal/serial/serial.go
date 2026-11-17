// Package serial implements the Rodent Acoustics serial system.
//
// Format: RA-<series><model>-<nnn>-<yy>-<check>, e.g. RA-A218-001-26-0.
// The check digit is Luhn over the payload, letters as A=10…Z=35.
// This is the authoritative implementation; web/src/composables/useScan.ts
// is a port for instant typed feedback and must stay in lockstep.
package serial

import (
	"fmt"
	"regexp"
	"strings"
)

// payload is series+model+nnn+yy after stripping "RA" and dashes.
var re = regexp.MustCompile(`^RA([A-Z])([A-Z0-9]{2,4})(\d{3})(\d{2})(\d)$`)

// Parsed is a serial broken into its segments.
type Parsed struct {
	Series string // A = clone, B = built in the burrow
	Model  string // 218, MH2, JM, TH…
	Number int    // production №, rig-wide, never reused
	Year   int    // two-digit service year
	Check  int
}

// Normalize uppercases and removes spaces and dashes.
func Normalize(s string) string {
	s = strings.ToUpper(strings.TrimSpace(s))
	s = strings.ReplaceAll(s, " ", "")
	return strings.ReplaceAll(s, "-", "")
}

// luhn mirrors the check-digit routine in scan.js exactly.
func luhn(payload string) int {
	digits := ""
	for _, c := range payload {
		if c >= '0' && c <= '9' {
			digits += string(c)
		} else {
			digits += fmt.Sprint(int(c) - 55) // A=10…Z=35
		}
	}
	sum := 0
	for j := 0; j < len(digits); j++ {
		d := int(digits[len(digits)-1-j] - '0')
		if j%2 == 0 {
			d *= 2
			if d > 9 {
				d -= 9
			}
		}
		sum += d
	}
	return (10 - (sum % 10)) % 10
}

// Parse splits a normalized serial into segments. ok is false if the shape
// is wrong; check-digit validity is reported separately via Validate.
func Parse(s string) (p Parsed, ok bool) {
	m := re.FindStringSubmatch(Normalize(s))
	if m == nil {
		return Parsed{}, false
	}
	p = Parsed{Series: m[1], Model: m[2]}
	fmt.Sscanf(m[3], "%d", &p.Number)
	fmt.Sscanf(m[4], "%d", &p.Year)
	fmt.Sscanf(m[5], "%d", &p.Check)
	return p, true
}

// CheckDigit returns the expected check digit for a serial's payload.
// ok is false if the serial shape is invalid.
func CheckDigit(s string) (int, bool) {
	p, ok := Parse(s)
	if !ok {
		return 0, false
	}
	return luhn(fmt.Sprintf("%s%s%03d%02d", p.Series, p.Model, p.Number, p.Year)), true
}

// Validate reports whether the serial is well-formed and the check digit matches.
func Validate(s string) bool {
	p, ok := Parse(s)
	if !ok {
		return false
	}
	want, _ := CheckDigit(s)
	return want == p.Check
}

// Mint builds a new serial with a computed check digit.
// model is the model code ("218", "MH2"); n is the rig-wide production №;
// year is the two-digit service year.
func Mint(series, model string, n, year int) (string, error) {
	if len(series) != 1 || series[0] < 'A' || series[0] > 'Z' {
		return "", fmt.Errorf("series must be one letter A-Z")
	}
	if len(model) < 2 || len(model) > 4 {
		return "", fmt.Errorf("model code must be 2-4 chars")
	}
	if n < 0 || n > 999 || year < 0 || year > 99 {
		return "", fmt.Errorf("number 000-999 and year 00-99")
	}
	payload := fmt.Sprintf("%s%s%03d%02d", series, model, n, year)
	return fmt.Sprintf("RA-%s-%03d-%02d-%d", series+model, n, year, luhn(payload)), nil
}
