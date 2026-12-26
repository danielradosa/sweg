# sweg

Go bindings for the Swiss Ephemeris C library (module `github.com/danielradosa/sweg`, package `sweg`). Its one known consumer is atrion (`~/dev/personal/atrion`). The GitHub repo is public.

## Commands

- `go vet ./... && go test -race ./...`: needs cgo and a C compiler, nothing else. The first build compiles the C sources; later ones are cached.
- `golangci-lint run ./...`: clean as of Dec 2026.
- Linux check: `docker run --rm -v $PWD:/src:ro -w /src golang:1.27 go test -race ./...`. Run it after touching the `#cgo` lines or the C files, because the thread-local bug below does not exist on macOS.
- CI (`.github/workflows/test.yml`) runs gofmt, vet and the tests on Linux and macOS.

## Architecture

- **The C sources are vendored at the repo root** (9 `.c`, 10 `.h`), from `aloistr/swisseph` commit `3084917` (2.10.03) with one change: `xaz[3]` instead of `xaz[2]` in `heliacal_ut_arc_vis` (`swehel.c`), a stack overflow that upstream fixed in 2.10.04. Keep other changes out of the C files and guard bad input in Go instead. cgo only compiles `.c` files that sit in the package folder, and Go's build cache does not notice changes in subfolders, so do not move them into one.
- `cgo.go` holds the `#cgo` flags, the mutex, and the string and slice helpers. `doc.go` holds the package documentation.
- One wrapper per C function, grouped by subject: `calc.go`, `stars.go`, `houses.go`, `eclipse.go`, `horizon.go` (rise/set, refraction, heliacal), `time.go`, `angle.go`, `settings.go`. Names drop `swe_` and are CamelCased: `swe_houses_ex2` is `HousesEx2`.
- `SetAstroModel` and `CalcEpsilon` have no C counterpart.
- `constants.go` is written by hand from `swephexp.h`. Do not define the constants as `C.SE_…`: cgo rounds float macros to six decimals.

## Rules for wrappers

- **C never gets a pointer to the caller's slice.** Every array goes through a local array of the size C expects, then `copy`. This keeps short and nil slices safe. Use the size from the C documentation, not the number of values that are useful.
- Where C treats a NULL pointer as "leave this out", pass NULL for a nil slice: `cuspSpeed` and `ascmcSpeed`, `geopos` in `LunEclipseHow`, `samod` in `GetAstroModels`.
- C `int` and `int32` results go through a local C variable and `set`, never through a cast `[]int`.
- Julian days go through `day`, except in the pure calendar functions. On dates like 1e300 or NaN the library overflows a buffer or loops forever with the lock held. Crossing searches also need `canSearch`.
- Strings go through `text`, which guarantees the closing zero byte. Return `string`, not `*byte`.
- Every function that touches the library's global state takes `mu`. A function that holds `mu` must not call another wrapper that takes it. The pure ones (`angle.go`, the calendar functions, `HouseName`, `Version`) do not lock.
- A new function with pointer arguments needs both a `#cgo noescape` and a `#cgo nocallback` line in `cgo.go`. cgo ignores `noescape` alone, and the buffers then move to the heap.

## Gotchas

- **`-DTLSOFF` must stay.** Without it the C library keeps its state per OS thread on Linux, and a goroutine that moves to another thread loses `SetEphePath`, `SetTopo` and `SetSidMode`. `TestSettingsReachAllThreads` catches this, on Linux only.
- The mutex covers single calls, not a setting followed by a calculation. Callers that need different settings at once must lock for themselves.
- The C code does not check its input everywhere. `HeliacalUt` rejects event types and asteroid numbers that would index past a table and crash the process; `SetAstroModels` and `GetAstroModels` reject model numbers the library does not know.
- The parsers for the ephemeris, star and EOP files have fixed buffers and trust the file (`swi_fixstar_load_record`, `read_const`, `do_fread`, the dpsi/deps loader in `sweph.c`). Never point `SetEphePath` at a folder that others can write to.
- `GetAstroModels` with an empty, non-nil `samod` resets the models. Pass nil to only read them.
- `Deltat` returns days, not seconds.
- `Close` keeps the ephemeris path.
- License: the bundled C code is AGPL-3.0 or commercial (`LICENSE-swisseph.txt`). The Go code has no license of its own yet.

## Upgrading the Swiss Ephemeris

Replace the 19 C files and the two license files from one upstream commit, update the commit in `README.md` and here, and `SeVersion` in `constants.go` (`TestVersion` checks it). Compare the macros in `swephexp.h` with `constants.go` and its prototypes with the wrappers. 2.10.04 (Dec 2026) changes the house code a lot, so compare results before and after.

## How a change reaches atrion

atrion pins a pseudo-version; this repo has no tags. Push here, then in atrion run `go get github.com/danielradosa/sweg@<commit>` and `go mod tidy`. Its Dockerfile and CI need at least the Go version in this `go.mod`: the official images set `GOTOOLCHAIN=local` and refuse newer modules. Pushing atrion's `main` deploys the live site.

Do not edit atrion from this repo without being asked.
