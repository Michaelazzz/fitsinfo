// Package fits parses the headers of FITS files (FITS standard 4.0).
package fits

import (
	"errors"
	"fmt"
	"strings"
)

// cardLen is the length in bytes of one header card.
const cardLen = 80

// Card is one parsed 80-byte header card.
type Card struct {
	Keyword  string // columns 1-8, trailing spaces removed
	Value    string // string values unquoted; other values exactly as written
	IsString bool   // Value came from a quoted string
	HasValue bool   // card has the "= " value indicator in columns 9-10
}

// parseCard parses one header card. b must be cardLen bytes long.
// A non-nil error is a warning: the returned Card is still a best-effort result.
func parseCard(b []byte) (Card, error) {
	var errs []error
	c := Card{Keyword: strings.TrimRight(string(b[:8]), " ")}
	if err := checkKeyword(c.Keyword); err != nil {
		errs = append(errs, err)
	}

	if b[8] != '=' || b[9] != ' ' {
		// Commentary card (COMMENT, HISTORY, blank keyword) or END: no value.
		return c, errors.Join(errs...)
	}
	c.HasValue = true

	rest := strings.TrimLeft(string(b[10:]), " ")
	if strings.HasPrefix(rest, "'") {
		c.IsString = true
		v, err := parseString(rest)
		if err != nil {
			errs = append(errs, fmt.Errorf("keyword %q: %w", c.Keyword, err))
		}
		c.Value = v
	} else {
		if i := strings.IndexByte(rest, '/'); i >= 0 {
			rest = rest[:i]
		}
		c.Value = strings.TrimSpace(rest)
	}
	return c, errors.Join(errs...)
}

// checkKeyword reports a keyword that uses characters other than A-Z, 0-9, '-' and '_'.
func checkKeyword(kw string) error {
	for _, r := range kw {
		if !(r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_') {
			return fmt.Errorf("invalid keyword %q", kw)
		}
	}
	return nil
}

// parseString decodes a quoted FITS string; s must start with a single quote.
// Two single quotes in a row stand for one literal quote. Trailing spaces are
// not significant and are removed; leading spaces are kept.
func parseString(s string) (string, error) {
	var sb strings.Builder
	for i := 1; i < len(s); i++ {
		if s[i] != '\'' {
			sb.WriteByte(s[i])
			continue
		}
		if i+1 < len(s) && s[i+1] == '\'' {
			sb.WriteByte('\'')
			i++
			continue
		}
		return strings.TrimRight(sb.String(), " "), nil
	}
	return strings.TrimRight(sb.String(), " "), errors.New("unterminated string value")
}
