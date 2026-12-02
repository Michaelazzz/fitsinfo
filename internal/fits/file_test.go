package fits

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// inputDir holds the read-only FITS inputs at the repo root.
const inputDir = "../../testdata"

// writeFile writes the concatenated parts to a temporary file and returns its path.
func writeFile(t *testing.T, parts ...[]byte) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "test.fits")
	if err := os.WriteFile(path, bytes.Join(parts, nil), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// dataBlocks returns n blocks of non-blank bytes, so that a reader that
// fails to skip the data lands on something that is not a header.
func dataBlocks(n int) []byte {
	return bytes.Repeat([]byte{0xAB}, n*blockLen)
}

func hduTypes(hdus []HDU) []string {
	var types []string
	for _, h := range hdus {
		types = append(types, h.Type)
	}
	return types
}

func TestReadFileMultiHDU(t *testing.T) {
	hdus, warns, err := ReadFile(filepath.Join(inputDir, "small_perplanebeam.fits"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got, want := strings.Join(hduTypes(hdus), ","), "PRIMARY,BINTABLE"; got != want {
		t.Errorf("types = %s, want %s", got, want)
	}
	for i, h := range hdus {
		if h.Index != i {
			t.Errorf("hdus[%d].Index = %d", i, h.Index)
		}
	}
	if len(warns) != 1 || !strings.Contains(warns[0], "XTENSION") {
		t.Errorf("warnings = %q, want exactly one naming XTENSION", warns)
	}
}

func TestReadFileSingleHDU(t *testing.T) {
	for _, name := range []string{
		"128_128_gaussian_model_one_component.fits",
		"128_128_gaussian_model_three_components.fits",
		"M17_SWex_unittest.fits",
		"sensible-picture.fits",
		"sensible-picture-noisey.fits",
		"sensible-picture-noisey-nans.fits",
	} {
		t.Run(name, func(t *testing.T) {
			hdus, warns, err := ReadFile(filepath.Join(inputDir, name))
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(warns) != 0 {
				t.Errorf("unexpected warnings: %q", warns)
			}
			if got := strings.Join(hduTypes(hdus), ","); got != "PRIMARY" {
				t.Errorf("types = %s, want PRIMARY", got)
			}
		})
	}
}

func TestReadFileSyntheticExtensions(t *testing.T) {
	path := writeFile(t,
		// 16-bit 10×300 image: 6000 bytes → 3 data blocks.
		makeHeader(t,
			"SIMPLE  =                    T",
			"BITPIX  =                   16",
			"NAXIS   =                    2",
			"NAXIS1  =                   10",
			"NAXIS2  =                  300",
			"EXTEND  =                    T",
			"END",
		),
		dataBlocks(3),
		// 3 planes of 4×4 floats: 192 bytes → 1 data block.
		makeHeader(t,
			"XTENSION= 'IMAGE   '",
			"BITPIX  =                  -32",
			"NAXIS   =                    3",
			"NAXIS1  =                    4",
			"NAXIS2  =                    4",
			"NAXIS3  =                    3",
			"PCOUNT  =                    0",
			"GCOUNT  =                    1",
			"END",
		),
		dataBlocks(1),
		// Empty image: NAXIS = 0 → no data blocks, next header follows at once.
		makeHeader(t,
			"XTENSION= 'IMAGE   '",
			"BITPIX  =                    8",
			"NAXIS   =                    0",
			"PCOUNT  =                    0",
			"GCOUNT  =                    1",
			"END",
		),
		// ASCII table, 5 rows of 20 bytes → 1 data block.
		makeHeader(t,
			"XTENSION= 'TABLE   '",
			"BITPIX  =                    8",
			"NAXIS   =                    2",
			"NAXIS1  =                   20",
			"NAXIS2  =                    5",
			"PCOUNT  =                    0",
			"GCOUNT  =                    1",
			"TFIELDS =                    0",
			"END",
		),
		dataBlocks(1),
		// Binary table, 10 rows of 8 bytes + 3000-byte heap = 3080 → 2 data blocks.
		makeHeader(t,
			"XTENSION= 'BINTABLE'",
			"BITPIX  =                    8",
			"NAXIS   =                    2",
			"NAXIS1  =                    8",
			"NAXIS2  =                   10",
			"PCOUNT  =                 3000",
			"GCOUNT  =                    1",
			"TFIELDS =                    0",
			"END",
		),
		dataBlocks(2),
	)

	hdus, warns, err := ReadFile(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(warns) != 0 {
		t.Errorf("unexpected warnings: %q", warns)
	}
	if got, want := strings.Join(hduTypes(hdus), ","), "PRIMARY,IMAGE,IMAGE,TABLE,BINTABLE"; got != want {
		t.Errorf("types = %s, want %s", got, want)
	}
}

func TestReadFileNoData(t *testing.T) {
	path := writeFile(t, makeHeader(t,
		"SIMPLE  =                    T",
		"BITPIX  =                    8",
		"NAXIS   =                    0",
		"END",
	))
	hdus, _, err := ReadFile(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(hdus) != 1 {
		t.Errorf("got %d HDUs, want 1", len(hdus))
	}
}

func TestReadFileDataTruncated(t *testing.T) {
	// 3000 bytes of data need 2 blocks; only 1 is present.
	path := writeFile(t,
		makeHeader(t,
			"SIMPLE  =                    T",
			"BITPIX  =                    8",
			"NAXIS   =                    1",
			"NAXIS1  =                 3000",
			"END",
		),
		dataBlocks(1),
	)
	_, _, err := ReadFile(path)
	if !errors.Is(err, ErrDataTruncated) {
		t.Errorf("err = %v, want ErrDataTruncated", err)
	}
}

func TestReadFileSizeNotMultipleOfBlock(t *testing.T) {
	data := makeHeader(t,
		"SIMPLE  =                    T",
		"BITPIX  =                    8",
		"NAXIS   =                    0",
		"END",
	)
	path := writeFile(t, data, []byte("extra"))
	_, _, err := ReadFile(path)
	if !errors.Is(err, ErrTruncated) {
		t.Errorf("err = %v, want ErrTruncated", err)
	}
}

func TestReadFileMissingEnd(t *testing.T) {
	path := writeFile(t, makeHeader(t,
		"SIMPLE  =                    T",
		"BITPIX  =                    8",
		"NAXIS   =                    0",
	))
	_, _, err := ReadFile(path)
	if !errors.Is(err, ErrMissingEnd) {
		t.Errorf("err = %v, want ErrMissingEnd", err)
	}
}

func TestReadFileBadMandatoryKeyword(t *testing.T) {
	tests := []struct {
		name    string
		keyword string // must appear in the error
		cards   []string
	}{
		{"missing BITPIX", "BITPIX", []string{
			"SIMPLE  =                    T",
			"NAXIS   =                    0",
			"END",
		}},
		{"invalid BITPIX", "BITPIX", []string{
			"SIMPLE  =                    T",
			"BITPIX  =                   12",
			"NAXIS   =                    0",
			"END",
		}},
		{"missing NAXIS", "NAXIS", []string{
			"SIMPLE  =                    T",
			"BITPIX  =                    8",
			"END",
		}},
		{"missing NAXIS2", "NAXIS2", []string{
			"SIMPLE  =                    T",
			"BITPIX  =                    8",
			"NAXIS   =                    2",
			"NAXIS1  =                   10",
			"END",
		}},
		{"non-integer NAXIS1", "NAXIS1", []string{
			"SIMPLE  =                    T",
			"BITPIX  =                    8",
			"NAXIS   =                    1",
			"NAXIS1  =                  1.5",
			"END",
		}},
		{"negative NAXIS1", "NAXIS1", []string{
			"SIMPLE  =                    T",
			"BITPIX  =                    8",
			"NAXIS   =                    1",
			"NAXIS1  =                   -1",
			"END",
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := writeFile(t, makeHeader(t, tt.cards...))
			_, _, err := ReadFile(path)
			if err == nil || !strings.Contains(err.Error(), tt.keyword) {
				t.Errorf("err = %v, want an error naming %s", err, tt.keyword)
			}
		})
	}
}

func TestReadFileExtensionWithoutXtension(t *testing.T) {
	path := writeFile(t,
		makeHeader(t,
			"SIMPLE  =                    T",
			"BITPIX  =                    8",
			"NAXIS   =                    0",
			"END",
		),
		makeHeader(t,
			"BITPIX  =                    8",
			"NAXIS   =                    0",
			"END",
		),
	)
	_, _, err := ReadFile(path)
	if err == nil || !strings.Contains(err.Error(), "XTENSION") {
		t.Errorf("err = %v, want an error naming XTENSION", err)
	}
}

func TestReadFileNonexistent(t *testing.T) {
	_, _, err := ReadFile(filepath.Join(t.TempDir(), "nope.fits"))
	if !errors.Is(err, os.ErrNotExist) {
		t.Errorf("err = %v, want os.ErrNotExist", err)
	}
}
