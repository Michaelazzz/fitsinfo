# Milestone 1: parse all HDU headers and print the summary

## Context
The repo has only `go.mod` (module `github.com/Michaelazzz/fitsinfo`, go 1.22) and 7 FITS files in
`testdata/` (at repo root). No Go code yet. Goal: `fitsinfo f1.fits [f2.fits ...]` prints the
per-HDU summary described in CLAUDE.md, stdlib only, parsing FITS by hand.

Decisions made with the user:
- Table dims: `NAXIS1: 20 (bytes per row)`, `NAXIS2: 11 (rows)`.
- No WCS keywords in an HDU → omit the `WCS keywords:` heading entirely.
- Repeated keyword → all cards are kept in order; lookups use the first occurrence.
  - Commentary keywords (`COMMENT`, `HISTORY`, blank keyword) are exempt from duplicate checks.
  - A repeated `XTENSION` keeps both cards and gives **no** warning.
  - Any other repeated value keyword still gets a warning.
- Golden files need the user's approval before they're used as test expectations.
- This plan is saved to `PLAN.md` at the repo root as soon as it's approved.

## What testdata/ actually contains (inspected)
| File | HDUs | Notes |
|---|---|---|
| 128_128_gaussian_model_{one,three}_component.fits | 1 IMAGE (-32, 128×128) | 7 cards, no comments, no WCS |
| sensible-picture{,-noisey,-noisey-nans}.fits | 1 (8, 500×500) | COMMENT cards containing `'`; no WCS |
| M17_SWex_unittest.fits | 1 (-32, 31×31×5) | full WCS ×3 axes, 2 header blocks |
| small_perplanebeam.fits | PRIMARY (-32, 20×21×11) + BINTABLE (20×11) | only multi-HDU file |

All are multiples of 2880 and all have END. So there are **no** fixtures for IMAGE/TABLE extensions,
missing END, truncation, or malformed cards. These get synthetic in-memory fixtures built in the
tests (testdata/ is read-only).

## Edge cases I expect to be tricky
1. **Duplicate `XTENSION`** in the BINTABLE header of small_perplanebeam.fits (card 13 repeats
   it). → keep both cards, type comes from the first, no warning. The test checks that there are
   no warnings for this file.
2. **Blank cards** (all spaces) mid-header in that same BINTABLE. Skip them silently; they're legal.
3. **Reaching HDU 1**: the primary data is 20×21×11×4 = 18480 bytes → padded to 20160. Header is
   61 cards → 2 blocks. Getting either rounding wrong lands on garbage instead of `XTENSION`
   (which sits at byte 25920). Data size = |BITPIX|/8 × GCOUNT × (PCOUNT + ∏NAXISn), 0 if NAXIS=0.
4. **Comments with no space after `/`** (`T /Standard FITS`) and **`/` inside strings**
   (`BUNIT = 'Jy/beam '`): value/comment split must be quote-aware.
5. **COMMENT/HISTORY cards containing `'`**: only cards with `= ` in columns 9–10 are value
   cards; others must not be fed to the string parser.
6. **Keywords with `-`** (`DATE-OBS`, `OBSGEO-X`): valid keyword chars are `A-Z 0-9 - _`.
7. **Numeric values verbatim**: `-2.166666666667E-04` must print exactly as written → keep the raw
   token; only parse ints for BITPIX/NAXISn/PCOUNT/GCOUNT.
8. **String values**: `'deg     '` → `deg`; `''` inside a string → `'`.
9. **WCS ordering**: cards are interleaved per axis (CTYPE1, CRVAL1, CDELT1, CRPIX1, CUNIT1, CTYPE2…)
   but output groups by keyword then index. Index ranges 1..NAXIS; don't print CRPIX/PC/PV.
10. **END on the last card of a block** (36th) vs. padding-only blocks: must stop reading exactly
    after END's block; tested with a synthetic header.

## Layout
- `internal/fits/card.go`, `header.go`, `file.go`, `summary.go` (+ `_test.go` each)
- `internal/fits/testdata/*.golden` — expected summaries
- `cmd/fitsinfo/main.go`, `cmd/fitsinfo/main_test.go`
- Tests read inputs from `../../testdata/` (input FITS stay where they are).

## Steps (each ends with `go test ./...` and `gofmt -l .` clean)

### 0. Save this plan as `PLAN.md` at the repo root.

### 1. Card parsing — `internal/fits/card.go`
`type Card struct { Keyword, Value string; IsString, HasValue bool }`
`func parseCard(b []byte) (Card, error)` — error is a *warning*, card still returned best-effort.
- Keyword = cols 1–8 trimmed; value only if cols 9–10 == `"= "`.
- String: scan from first `'`, `''` → `'`, stop at lone `'`, trim trailing spaces. Unclosed → warning.
- Other: text up to first `/`, trimmed.
**Test** (`card_test.go`, table-driven): `SIMPLE = T /Standard FITS`, `CUNIT1 = 'deg     '`,
`BUNIT = 'Jy/beam ' /unit`, `X = 'it''s'`, COMMENT with `'`, blank card, `DATE-OBS`, numeric
`-2.166666666667E-04` verbatim, unclosed string → warning, bad keyword chars → warning.

### 2. Header reading — `internal/fits/header.go`
`type Header struct { Cards []Card }` (all cards kept, in order) with `Get(key) (Card, bool)`
returning the first card with that keyword.
`func readHeader(r io.Reader) (Header, warnings []string, err error)` reads 2880-byte blocks,
80-byte cards, stops after END's block. EOF before END → hard error "missing END";
partial block → hard error "truncated".
Duplicate check: skips commentary keywords (`COMMENT`, `HISTORY`, blank) and `XTENSION`.
Any other repeated keyword gives one warning.
**Test**: synthetic headers built by a test helper `makeHeader(cards ...string) []byte`
(pads cards to 80, block to 2880):
- END on card 36 (exactly one block)
- header spanning 2 blocks
- no END → error
- short last block → error
- repeated COMMENT/HISTORY/blank → no warning
- repeated XTENSION → both cards in `Cards`, `Get` returns the first, no warning
- repeated other keyword (e.g. `BUNIT`) → `Get` returns the first, one warning

### 3. HDU walk — `internal/fits/file.go`
`type HDU struct { Index int; Type string; Header Header }`
`func ReadFile(path string) ([]HDU, []string, error)`:
- stat size; not multiple of 2880 → hard error.
- loop: readHeader; type = `PRIMARY` for index 0 else XTENSION value; parse BITPIX/NAXIS/NAXISn/
  PCOUNT(0)/GCOUNT(1) as ints (missing/bad mandatory → hard error); seek past padded data;
  data running past EOF → hard error "truncated"; stop at EOF.
**Test**: `small_perplanebeam.fits` → 2 HDUs, types `PRIMARY`,`BINTABLE`, no warnings; each single-HDU file → 1 HDU; synthetic PRIMARY + IMAGE + TABLE file → 3 HDUs with
correct types; synthetic file whose data is cut short → error.

### 4. Summary formatting — `internal/fits/summary.go`
`func WriteSummary(w io.Writer, name string, hdus []HDU)` — writes `-----`, name, then per HDU the
indented block from CLAUDE.md (4-space steps). Dimensions labelled `NAXISn`; for `BINTABLE`/`TABLE`
add ` (bytes per row)` / ` (rows)`. WCS: for kw in CTYPE, CRVAL, CDELT, CUNIT, for i in 1..NAXIS,
print if present; heading omitted if none.
**Test** (`summary_test.go`, golden): for each of M17_SWex_unittest, small_perplanebeam,
128_128_gaussian_model_one_component, sensible-picture → compare to
`internal/fits/testdata/<name>.golden`. I'll write the golden files by hand from the header dumps
above (not by copying program output), so they actually check something.
**Approval gate:** after writing the four golden files I stop and show them to you. I won't write
the summary code or move on to step 5 until you've approved them or asked for changes.

### 5. CLI — `cmd/fitsinfo/main.go`
`run(args []string, stdout, stderr io.Writer) int` called by `main`. Per file: ReadFile; on error
print `fitsinfo: <file>: <err>` to stderr, remember failure, continue; else print warnings
(`fitsinfo: <file>: warning: …`) to stderr and WriteSummary to stdout. No args → usage, exit 2.
Exit 1 if any file failed.
**Test** (`main_test.go`, two cases): (a) two good files → stdout equals the two golden files
concatenated (proves `-----` only before each file), exit 0; (b) good file + nonexistent file →
good summary on stdout, error on stderr, exit 1.

## Verification
- `go test ./...` and `gofmt -l .` (empty) after every step.
- Manual: `go run ./cmd/fitsinfo testdata/*.fits` and eyeball against the header dumps;
  `go run ./cmd/fitsinfo testdata/small_perplanebeam.fits 2>/dev/null` to confirm warnings stay
  off stdout.
