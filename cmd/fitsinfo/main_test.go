package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// goldenDir holds the approved expected summaries, relative to this package.
const goldenDir = "../../internal/fits/testdata"

// chdirInputs switches into the repo's testdata/ for the rest of the test, so
// file arguments (and therefore the printed names) match the golden files.
// It returns the absolute path of the golden directory.
func chdirInputs(t *testing.T) string {
	t.Helper()
	golden, err := filepath.Abs(goldenDir)
	if err != nil {
		t.Fatal(err)
	}
	old, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir("../../testdata"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chdir(old) })
	return golden
}

func readGolden(t *testing.T, dir, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, name+".golden"))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestRunTwoFiles(t *testing.T) {
	golden := chdirInputs(t)
	var stdout, stderr bytes.Buffer
	code := run([]string{"M17_SWex_unittest.fits", "small_perplanebeam.fits"}, &stdout, &stderr)

	if code != 0 {
		t.Errorf("exit code = %d, want 0", code)
	}
	want := readGolden(t, golden, "M17_SWex_unittest") + readGolden(t, golden, "small_perplanebeam")
	if stdout.String() != want {
		t.Errorf("stdout mismatch\n--- got:\n%s\n--- want:\n%s", stdout.String(), want)
	}
	// small_perplanebeam.fits repeats XTENSION: a warning, on stderr only.
	if !strings.Contains(stderr.String(), "small_perplanebeam.fits: warning:") ||
		!strings.Contains(stderr.String(), "XTENSION") {
		t.Errorf("stderr = %q, want an XTENSION warning for small_perplanebeam.fits", stderr.String())
	}
}

func TestRunMissingFile(t *testing.T) {
	golden := chdirInputs(t)
	var stdout, stderr bytes.Buffer
	code := run([]string{"128_128_gaussian_model_one_component.fits", "nope.fits"}, &stdout, &stderr)

	if code != 1 {
		t.Errorf("exit code = %d, want 1", code)
	}
	want := readGolden(t, golden, "128_128_gaussian_model_one_component")
	if stdout.String() != want {
		t.Errorf("stdout mismatch\n--- got:\n%s\n--- want:\n%s", stdout.String(), want)
	}
	if !strings.HasPrefix(stderr.String(), "fitsinfo: nope.fits: ") {
		t.Errorf("stderr = %q, want an error for nope.fits", stderr.String())
	}
	if n := strings.Count(stderr.String(), "nope.fits"); n != 1 {
		t.Errorf("stderr = %q names the file %d times, want 1", stderr.String(), n)
	}
}
