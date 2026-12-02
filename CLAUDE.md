# fitsinfo

A Go CLI that reads FITS files and prints a summary of their structure.

## Goal
`fitsinfo file1.fits [file2.fits ...]` prints, per file: each HDU's type,
BITPIX, NAXIS and dimensions, and key WCS keywords (CTYPEn, CRVALn, CDELTn, CUNITn).

## Constraints
- Go standard library only. Do not add a FITS library: parsing the format
  by hand is a deliberate part of this project.
- Follow the FITS 4.0 standard: 2880-byte blocks, 80-char header cards.
- Never modify files in testdata/.

## Workflow
- Run `go test ./...` after every change; all tests must pass before you finish.
- Run `gofmt -l .` and fix anything it reports.
- Keep changes small. Don't add features I haven't asked for.

## Layout
- cmd/fitsinfo/  — main package, CLI only
- internal/fits/ — parsing logic, with tests next to it