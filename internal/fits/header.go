package fits

import (
	"errors"
	"fmt"
	"io"
)

// blockLen is the length in bytes of one FITS block.
const blockLen = 2880

// Hard errors for a header that can't be read.
var (
	ErrMissingEnd = errors.New("missing END card")
	ErrTruncated  = errors.New("truncated file: partial 2880-byte block")
)

// Header holds every card of one HDU header, in file order, including
// repeats, commentary cards and the END card.
type Header struct {
	Cards []Card
}

// Get returns the first card with the given keyword.
func (h Header) Get(key string) (Card, bool) {
	for _, c := range h.Cards {
		if c.Keyword == key {
			return c, true
		}
	}
	return Card{}, false
}

// readHeader reads 2880-byte blocks from r until the block holding the END
// card, and leaves r positioned just after that block. Card-level problems
// and repeated keywords are returned as warnings; a missing END or a partial
// block is a hard error.
func readHeader(r io.Reader) (Header, []string, error) {
	var h Header
	var warns []string
	seen := map[string]bool{}
	warned := map[string]bool{}
	block := make([]byte, blockLen)

	for {
		if _, err := io.ReadFull(r, block); err != nil {
			switch {
			case errors.Is(err, io.EOF):
				return h, warns, ErrMissingEnd
			case errors.Is(err, io.ErrUnexpectedEOF):
				return h, warns, ErrTruncated
			default:
				return h, warns, err
			}
		}
		for off := 0; off < blockLen; off += cardLen {
			c, err := parseCard(block[off : off+cardLen])
			if err != nil {
				warns = append(warns, fmt.Sprintf("card %d: %v", len(h.Cards)+1, err))
			}
			h.Cards = append(h.Cards, c)

			switch c.Keyword {
			case "COMMENT", "HISTORY", "":
			default:
				if seen[c.Keyword] && !warned[c.Keyword] {
					warns = append(warns, fmt.Sprintf("repeated keyword %q: using the first occurrence", c.Keyword))
					warned[c.Keyword] = true
				}
				seen[c.Keyword] = true
			}

			if c.Keyword == "END" {
				return h, warns, nil
			}
		}
	}
}
