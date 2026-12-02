package fits

import (
	"fmt"
	"io"
	"strconv"
)

// wcsKeywords are the WCS keyword roots printed in the summary, in output order.
var wcsKeywords = []string{"CTYPE", "CRVAL", "CDELT", "CUNIT"}

// WriteSummary writes the summary of one file's HDUs to w: a "-----"
// separator, the file name, then one indented block per HDU.
func WriteSummary(w io.Writer, name string, hdus []HDU) {
	fmt.Fprintln(w, "-----")
	fmt.Fprintln(w, name)
	for _, hdu := range hdus {
		writeHDU(w, hdu)
	}
}

func writeHDU(w io.Writer, hdu HDU) {
	h := hdu.Header
	fmt.Fprintf(w, "    HDU %d: %s\n", hdu.Index, hdu.Type)
	if c, ok := h.Get("BITPIX"); ok {
		fmt.Fprintf(w, "        BITPIX: %s\n", c.Value)
	}
	c, ok := h.Get("NAXIS")
	if !ok {
		return
	}
	fmt.Fprintf(w, "        NAXIS: %s\n", c.Value)
	naxis, _ := strconv.Atoi(c.Value) // validated by ReadFile

	if naxis > 0 {
		isTable := hdu.Type == "BINTABLE" || hdu.Type == "TABLE"
		fmt.Fprintln(w, "        Dimensions:")
		for i := 1; i <= naxis; i++ {
			kw := "NAXIS" + strconv.Itoa(i)
			c, _ := h.Get(kw)
			label := ""
			if isTable && i == 1 {
				label = " (bytes per row)"
			} else if isTable && i == 2 {
				label = " (rows)"
			}
			fmt.Fprintf(w, "            %s: %s%s\n", kw, c.Value, label)
		}
	}

	heading := false
	for _, root := range wcsKeywords {
		for i := 1; i <= naxis; i++ {
			kw := root + strconv.Itoa(i)
			c, ok := h.Get(kw)
			if !ok {
				continue
			}
			if !heading {
				fmt.Fprintln(w, "        WCS keywords:")
				heading = true
			}
			fmt.Fprintf(w, "            %s: %s\n", kw, c.Value)
		}
	}
}
