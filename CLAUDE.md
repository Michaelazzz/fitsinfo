# fitsinfo

A Go CLI that reads FITS files and prints a summary of their structure.

## Goal
`fitsinfo file1.fits [file2.fits ...]` prints, per file: each HDU's type,
BITPIX, NAXIS and dimensions, and key WCS keywords (CTYPEn, CRVALn, CDELTn, CUNITn).
Example Output
```
-----
file1.fits
    HDU 0: PRIMARY
        BITPIX: ...
        NAXIS: ...
        Dimensions:
            NAXIS1: ...
            NAXIS2: ...
            ...: ...
        WCS keywords:
            CTYPE1: ...
            CTYPE2: ...
            CRVAL1: ...
            ...: ...
    HDU 1: BINTABLE
        ...
-----
file2.fits
...
```

### Output rules
- HDU type: `PRIMARY` for the first HDU, otherwise the `XTENSION` value
  (`IMAGE`, `BINTABLE`, `TABLE`).
- Omit WCS keywords that are absent from the header. Do not print placeholders.
- For table HDUs, print the raw NAXIS values with a label that makes their
  meaning clear (rows × row-bytes).
- Each HDU gets its own indented sub-block under the filename, headed
  `HDU <index>: <type>` (index from 0).
- Label dimensions by keyword name: `NAXIS1`, `NAXIS2`, … `NAXISn`.
- WCS keywords print with their real index (e.g. `CTYPE1: RA---SIN`), grouped
  by keyword: all CTYPEn, then CRVALn, then CDELTn, then CUNITn.
- String values: strip the quotes and trailing padding (`'deg     '` → `deg`).
  Numeric values: print exactly as written in the header.
- `-----` goes before each file only (no trailing separator after the last).
- Warnings and errors go to stderr; the summary goes to stdout.
- A repeated keyword is a warning (keep all cards; the first occurrence is
  the one used). COMMENT, HISTORY and blank keywords may repeat freely.
- When writing tests first, add minimal stubs (zero-value returns) so the tests compile and fail on their assertions, not on missing symbols.

## Constraints
- Go standard library only. Do not add a FITS library: parsing the format
  by hand is a deliberate part of this project.
- Follow the FITS 4.0 standard: 2880-byte blocks, 80-char header cards.
- Files in testdata/ are read-only inputs: don't modify or delete them.
- Anything needed to parse correctly is in scope (e.g. PCOUNT/GCOUNT to skip
  an HDU's data and reach the next one).
- Don't commit; I'll review and commit.

## Error handling
- Structural problems are hard errors: missing END, truncated file / length
  not a multiple of 2880.
- Card-level oddities (malformed card syntax, etc.) are warnings; continue
  with a best-effort result.
- Multiple files: report a failing file's error on stderr, continue with the
  remaining files, and exit non-zero at the end if any file failed.

## Workflow
- Run `go test ./...` after every change; all tests must pass before you finish.
- Run `gofmt -l .` and fix anything it reports.
- Keep changes small. Don't add features I haven't asked for.

## Layout
- cmd/fitsinfo/  — main package, CLI only
- internal/fits/ — parsing logic, with tests next to it
- internal/fits/testdata/ — golden (expected-output) files

## Testing
- Unit tests in internal/fits/ cover the parsing.
- cmd/fitsinfo/ gets end-to-end tests, kept to one or two cases.
