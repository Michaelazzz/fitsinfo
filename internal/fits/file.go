package fits

import (
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
)

// ErrDataTruncated is a hard error: an HDU's data runs past the end of the file.
var ErrDataTruncated = errors.New("truncated file: data runs past end of file")

// HDU is one header-data unit: its position in the file, its type and its header.
type HDU struct {
	Index  int    // 0 for the primary HDU
	Type   string // "PRIMARY" for index 0, otherwise the XTENSION value
	Header Header
}

// ReadFile reads every HDU header in the FITS file at path, skipping over
// each HDU's data to reach the next one. Warnings are card-level problems
// worth reporting; a non-nil error means the file's structure is broken.
func ReadFile(path string) ([]HDU, []string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, nil, err
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		return nil, nil, err
	}
	size := info.Size()
	if size%blockLen != 0 {
		return nil, nil, fmt.Errorf("%w (file is %d bytes)", ErrTruncated, size)
	}

	var hdus []HDU
	var warns []string
	var pos int64
	for i := 0; pos < size; i++ {
		h, hw, err := readHeader(f)
		for _, w := range hw {
			warns = append(warns, fmt.Sprintf("HDU %d: %s", i, w))
		}
		if err != nil {
			return hdus, warns, fmt.Errorf("HDU %d: %w", i, err)
		}

		hdu := HDU{Index: i, Type: "PRIMARY", Header: h}
		if i > 0 {
			c, ok := h.Get("XTENSION")
			if !ok {
				return hdus, warns, fmt.Errorf("HDU %d: missing XTENSION", i)
			}
			hdu.Type = c.Value
		}

		dataLen, err := dataSize(h)
		if err != nil {
			return hdus, warns, fmt.Errorf("HDU %d: %w", i, err)
		}
		padded := (dataLen + blockLen - 1) / blockLen * blockLen
		if pos, err = f.Seek(padded, io.SeekCurrent); err != nil {
			return hdus, warns, err
		}
		if pos > size {
			return hdus, warns, fmt.Errorf("HDU %d: %w", i, ErrDataTruncated)
		}
		hdus = append(hdus, hdu)
	}
	return hdus, warns, nil
}

// dataSize returns the unpadded size in bytes of the HDU's data:
// |BITPIX|/8 × GCOUNT × (PCOUNT + NAXIS1 × … × NAXISn), or 0 when NAXIS is 0.
// PCOUNT and GCOUNT default to 0 and 1.
func dataSize(h Header) (int64, error) {
	bitpix, err := intKeyword(h, "BITPIX")
	if err != nil {
		return 0, err
	}
	switch bitpix {
	case 8, 16, 32, 64, -32, -64:
	default:
		return 0, fmt.Errorf("invalid BITPIX %d", bitpix)
	}

	naxis, err := intKeyword(h, "NAXIS")
	if err != nil {
		return 0, err
	}
	if naxis < 0 || naxis > 999 {
		return 0, fmt.Errorf("invalid NAXIS %d", naxis)
	}

	product := int64(1)
	for n := 1; n <= naxis; n++ {
		kw := "NAXIS" + strconv.Itoa(n)
		v, err := intKeyword(h, kw)
		if err != nil {
			return 0, err
		}
		if v < 0 {
			return 0, fmt.Errorf("invalid %s %d", kw, v)
		}
		if product, err = mul(product, int64(v)); err != nil {
			return 0, err
		}
	}
	if naxis == 0 {
		return 0, nil
	}

	pcount, err := optionalInt(h, "PCOUNT", 0)
	if err != nil {
		return 0, err
	}
	gcount, err := optionalInt(h, "GCOUNT", 1)
	if err != nil {
		return 0, err
	}
	if pcount < 0 || gcount < 0 {
		return 0, fmt.Errorf("invalid PCOUNT %d or GCOUNT %d", pcount, gcount)
	}

	if product > math.MaxInt64-int64(pcount) {
		return 0, errors.New("data size too large")
	}
	size, err := mul(product+int64(pcount), int64(gcount))
	if err != nil {
		return 0, err
	}
	return mul(size, int64(abs(bitpix)/8))
}

// optionalInt is intKeyword for a keyword that may be absent, giving def.
func optionalInt(h Header, kw string, def int) (int, error) {
	if _, ok := h.Get(kw); !ok {
		return def, nil
	}
	return intKeyword(h, kw)
}

// intKeyword returns the integer value of the required keyword kw.
func intKeyword(h Header, kw string) (int, error) {
	c, ok := h.Get(kw)
	if !ok {
		return 0, fmt.Errorf("missing %s", kw)
	}
	if c.IsString {
		return 0, fmt.Errorf("%s is not an integer: '%s'", kw, c.Value)
	}
	v, err := strconv.Atoi(c.Value)
	if err != nil {
		return 0, fmt.Errorf("%s is not an integer: %s", kw, c.Value)
	}
	return v, nil
}

// mul multiplies two non-negative sizes, reporting overflow as an error.
func mul(a, b int64) (int64, error) {
	if a != 0 && b > math.MaxInt64/a {
		return 0, errors.New("data size too large")
	}
	return a * b, nil
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
