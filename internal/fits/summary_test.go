package fits

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestWriteSummaryGolden(t *testing.T) {
	for _, name := range []string{
		"M17_SWex_unittest",
		"small_perplanebeam",
		"128_128_gaussian_model_one_component",
		"sensible-picture",
	} {
		t.Run(name, func(t *testing.T) {
			file := name + ".fits"
			hdus, _, err := ReadFile(filepath.Join(inputDir, file))
			if err != nil {
				t.Fatalf("ReadFile: %v", err)
			}
			want, err := os.ReadFile(filepath.Join("testdata", name+".golden"))
			if err != nil {
				t.Fatal(err)
			}

			var got bytes.Buffer
			WriteSummary(&got, file, hdus)
			if got.String() != string(want) {
				t.Errorf("summary mismatch\n--- got:\n%s\n--- want:\n%s", got.String(), want)
			}
		})
	}
}
