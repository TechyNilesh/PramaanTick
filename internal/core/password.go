// Package core unlocks e-Aadhaar PDFs, checks their digital signature and
// writes copies. It never changes the original file.
package core

import (
	"errors"
	"regexp"
	"strings"
	"unicode"
)

var (
	ErrName = errors.New("enter the name in English letters, exactly as printed on the Aadhaar")
	ErrYear = errors.New("enter the date of birth as DD/MM/YYYY, or just the year")

	yearRe = regexp.MustCompile(`^(?:\d{1,2}[/.\- ]\d{1,2}[/.\- ])?((?:19|20)\d{2})$`)
	isoRe  = regexp.MustCompile(`^((?:19|20)\d{2})-\d{2}-\d{2}$`)
)

// Password follows UIDAI's rule: the first four characters of the name in
// capitals (spaces skipped, dots kept, short names used whole) and the birth year.
func Password(name, dob string) (string, error) {
	var b strings.Builder
	n, letters := 0, 0
	for _, r := range name {
		if unicode.IsSpace(r) {
			continue
		}
		if r > unicode.MaxASCII {
			return "", ErrName
		}
		if unicode.IsLetter(r) {
			letters++
		}
		b.WriteRune(unicode.ToUpper(r))
		if n++; n == 4 {
			break
		}
	}
	if letters == 0 {
		return "", ErrName
	}
	dob = strings.TrimSpace(dob)
	m := yearRe.FindStringSubmatch(dob)
	if m == nil {
		m = isoRe.FindStringSubmatch(dob)
	}
	if m == nil {
		return "", ErrYear
	}
	return b.String() + m[1], nil
}
