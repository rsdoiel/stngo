
Action items
============

Next
----

- [x] Extend parsing to support ISO 8601 date/time standard this would increase flexibility in notating a log file
  Done 2026-12-15: date lines YYYYMMDD; entry times as ISO clocks (HH:MM:SS, HHMM, T prefix), with a zone
  (Z or an offset) or a full date and time (2026-10-16T08:30), taken as written, no morning/afternoon
  guess. Plain H:MM and HH:MM are unchanged. Not done: week and ordinal dates, durations and the `/`
  interval form; the Python, Julia and C ports still read only the plain forms; stn.5.html is not rebuilt.
- [ ] TestParseEntry hardcodes -07:00, so the package tests fail when run in any other time zone
  (TZ=UTC go test). Found 2026-12-15; it fails the same on the code before the ISO work.

Bugs
----

None known.

## Someday Maybe

+ Output iCal/RSS feed of content for a given time range
+ Added Excel .xlsx import/export
+ Add JavaScript support


## Modernization (2026-11-16)

To match the workspace standard (knowledge and opml are the models; Go 1.27.3 across repositories). Do one repository at a time; run the tests and `make -n release` after each step.

- [x] Go 1.27.3: change `go 1.26.4` in go.mod, the `Go >=` lines in codemeta.json, README.md and INSTALL.md; run `go mod tidy`, `go vet ./...` and the tests.
- [x] Makefile: add `check-go-version` (go.mod, codemeta.json and the Go in use agree); `check-release` calls it.
- [x] Drop the armv7l target and 32-bit Pi wording (dropped 2026-10-27).
- [x] release.ps1: take knowledge's (existing-draft check, checksums).
