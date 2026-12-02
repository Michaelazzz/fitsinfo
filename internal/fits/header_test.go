package fits

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"testing"
)

// makeHeader pads each card to 80 bytes and the result to a whole number of
// 2880-byte blocks.
func makeHeader(t *testing.T, cards ...string) []byte {
	t.Helper()
	var b []byte
	for _, c := range cards {
		b = append(b, rawCard(t, c)...)
	}
	if r := len(b) % blockLen; r != 0 {
		b = append(b, bytes.Repeat([]byte(" "), blockLen-r)...)
	}
	return b
}

// fillerCards returns n distinct value cards KEY1, KEY2, ...
func fillerCards(n int) []string {
	cards := make([]string, n)
	for i := range cards {
		cards[i] = fmt.Sprintf("%-8s=                    %d", fmt.Sprintf("KEY%d", i+1), i)
	}
	return cards
}

func keywords(h Header) []string {
	var kws []string
	for _, c := range h.Cards {
		kws = append(kws, c.Keyword)
	}
	return kws
}

func TestReadHeaderEndOnLastCardOfBlock(t *testing.T) {
	cards := append(fillerCards(35), "END")
	data := makeHeader(t, cards...)
	if len(data) != blockLen {
		t.Fatalf("test setup: header is %d bytes, want %d", len(data), blockLen)
	}
	// A following block must be left unread.
	next := bytes.Repeat([]byte{0}, blockLen)
	r := bytes.NewReader(append(data, next...))

	h, warns, err := readHeader(r)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(warns) != 0 {
		t.Errorf("unexpected warnings: %v", warns)
	}
	if got := len(h.Cards); got != 36 {
		t.Errorf("got %d cards, want 36", got)
	}
	if r.Len() != blockLen {
		t.Errorf("%d bytes left unread, want %d", r.Len(), blockLen)
	}
}

func TestReadHeaderTwoBlocks(t *testing.T) {
	cards := append(fillerCards(40), "END")
	data := makeHeader(t, cards...)
	if len(data) != 2*blockLen {
		t.Fatalf("test setup: header is %d bytes, want %d", len(data), 2*blockLen)
	}
	next := bytes.Repeat([]byte{0}, blockLen)
	r := bytes.NewReader(append(data, next...))

	h, warns, err := readHeader(r)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(warns) != 0 {
		t.Errorf("unexpected warnings: %v", warns)
	}
	if got := len(h.Cards); got != 41 {
		t.Errorf("got %d cards, want 41", got)
	}
	if c, ok := h.Get("KEY40"); !ok || c.Value != "39" {
		t.Errorf("Get(KEY40) = %+v, %v; want value 39", c, ok)
	}
	if r.Len() != blockLen {
		t.Errorf("%d bytes left unread, want %d", r.Len(), blockLen)
	}
}

func TestReadHeaderMissingEnd(t *testing.T) {
	data := makeHeader(t, fillerCards(3)...)
	_, _, err := readHeader(bytes.NewReader(data))
	if !errors.Is(err, ErrMissingEnd) {
		t.Errorf("err = %v, want ErrMissingEnd", err)
	}
}

func TestReadHeaderEmptyInput(t *testing.T) {
	_, _, err := readHeader(bytes.NewReader(nil))
	if !errors.Is(err, ErrMissingEnd) {
		t.Errorf("err = %v, want ErrMissingEnd", err)
	}
}

func TestReadHeaderShortBlock(t *testing.T) {
	data := makeHeader(t, append(fillerCards(3), "END")...)
	_, _, err := readHeader(bytes.NewReader(data[:blockLen-100]))
	if !errors.Is(err, ErrTruncated) {
		t.Errorf("err = %v, want ErrTruncated", err)
	}
}

func TestReadHeaderCommentaryMayRepeat(t *testing.T) {
	data := makeHeader(t,
		"SIMPLE  =                    T",
		"COMMENT one",
		"COMMENT two",
		"HISTORY one",
		"HISTORY two",
		"",
		"",
		"END",
	)
	h, warns, err := readHeader(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(warns) != 0 {
		t.Errorf("unexpected warnings: %v", warns)
	}
	want := []string{"SIMPLE", "COMMENT", "COMMENT", "HISTORY", "HISTORY", "", "", "END"}
	if got := keywords(h); strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("keywords = %q, want %q", got, want)
	}
}

func TestReadHeaderRepeatedKeyword(t *testing.T) {
	for _, kw := range []string{"XTENSION", "BUNIT"} {
		t.Run(kw, func(t *testing.T) {
			data := makeHeader(t,
				fmt.Sprintf("%-8s= 'first'", kw),
				"NAXIS   =                    0",
				fmt.Sprintf("%-8s= 'second'", kw),
				fmt.Sprintf("%-8s= 'third'", kw),
				"END",
			)
			h, warns, err := readHeader(bytes.NewReader(data))
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(warns) != 1 || !strings.Contains(warns[0], kw) {
				t.Errorf("warnings = %q, want exactly one naming %s", warns, kw)
			}
			if got := len(h.Cards); got != 5 {
				t.Errorf("got %d cards, want all 5 kept", got)
			}
			if c, ok := h.Get(kw); !ok || c.Value != "first" {
				t.Errorf("Get(%s) = %+v, %v; want the first occurrence", kw, c, ok)
			}
		})
	}
}

func TestReadHeaderPassesOnCardWarnings(t *testing.T) {
	data := makeHeader(t,
		"SIMPLE  =                    T",
		"OBJECT  = 'abc",
		"END",
	)
	h, warns, err := readHeader(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(warns) != 1 {
		t.Errorf("warnings = %q, want one for the unterminated string", warns)
	}
	if c, ok := h.Get("OBJECT"); !ok || c.Value != "abc" {
		t.Errorf("Get(OBJECT) = %+v, %v; want best-effort value abc", c, ok)
	}
}

func TestHeaderGetMissing(t *testing.T) {
	h := Header{Cards: []Card{{Keyword: "SIMPLE", Value: "T", HasValue: true}}}
	if _, ok := h.Get("NAXIS"); ok {
		t.Error("Get(NAXIS) found a card that isn't there")
	}
}
