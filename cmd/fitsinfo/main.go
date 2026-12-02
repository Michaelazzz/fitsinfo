// Command fitsinfo prints a summary of the HDUs in one or more FITS files.
package main

import (
	"fmt"
	"io"
	"io/fs"
	"os"

	"github.com/Michaelazzz/fitsinfo/internal/fits"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run summarises each file in args to stdout, with warnings and errors on
// stderr. A failing file is reported and skipped. It returns the exit code:
// 0 on success, 1 if any file failed, 2 for a usage error.
func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "usage: fitsinfo file.fits [file.fits ...]")
		return 2
	}
	code := 0
	for _, name := range args {
		hdus, warns, err := fits.ReadFile(name)
		if err != nil {
			// A PathError repeats the file name we already print; keep only its cause.
			if pe, ok := err.(*fs.PathError); ok {
				err = pe.Err
			}
			fmt.Fprintf(stderr, "fitsinfo: %s: %v\n", name, err)
			code = 1
			continue
		}
		for _, w := range warns {
			fmt.Fprintf(stderr, "fitsinfo: %s: warning: %s\n", name, w)
		}
		fits.WriteSummary(stdout, name, hdus)
	}
	return code
}
