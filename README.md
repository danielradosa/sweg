# sweg

A complete [Swiss Ephemeris](https://www.astro.com/swisseph/) wrapper for Go.

Swiss Ephemeris is the de-facto astronomical engine for astrology and high-precision
ephemeris work — planetary positions, houses, eclipses, fixed stars, and more.
`sweg` exposes its full C API to Go through cgo, so you can call it with native Go types.

```go
jd := sweg.Julday(2025, 1, 1, 12.0, sweg.SeGregCal)   // Julian day, 2025-01-01 12:00 UT

xx := make([]float64, 6)              // results: lon, lat, dist, + their speeds
serr := make([]byte, sweg.AsMaxch)    // error message buffer

sweg.CalcUt(jd, sweg.SeSun, sweg.SeflgSwieph|sweg.SeflgSpeed, xx, serr)
fmt.Printf("Sun longitude: %.4f°\n", xx[0])   // → 281.3234°  (Capricorn)
```

---

## Requirements

- **Go 1.27+**
- **cgo enabled** (`CGO_ENABLED=1`) and a working **C compiler** (clang/gcc)

## Install

```bash
go get github.com/danielradosa/sweg
```

That is all: the Swiss Ephemeris C sources (2.10.03) are part of the package and are
compiled into your binary. There is no library to install and nothing to find at run time.
It is tested on macOS and Linux, including Alpine.

## Quick start

```go
package main

import (
	"bytes"
	"fmt"

	"github.com/danielradosa/sweg"
)

func main() {
	defer sweg.Close() // releases Swiss Ephemeris resources

	// Optional: point at high-precision ephemeris data files (.se1).
	// Without them, the library uses its built-in fallback automatically.
	// sweg.SetEphePath([]byte("/path/to/ephe"))

	jd := sweg.Julday(2025, 1, 1, 12.0, sweg.SeGregCal)

	xx := make([]float64, 6)
	serr := make([]byte, sweg.AsMaxch)

	ret := sweg.CalcUt(jd, sweg.SeSun, sweg.SeflgSwieph|sweg.SeflgSpeed, xx, serr)
	if ret < 0 {
		fmt.Printf("error: %s\n", bytes.TrimRight(serr, "\x00"))
		return
	}
	fmt.Printf("Sun: lon=%.6f°  lat=%.6f°  dist=%.6f AU  speed=%.6f°/day\n",
		xx[0], xx[1], xx[2], xx[3])
}
```

## How the API works

`sweg` mirrors the original C API one-to-one, so a few conventions carry over:

| C idiom | In `sweg` | What you do |
|---|---|---|
| Output array (`double*`) | `[]float64` | Pass a pre-sized slice, e.g. `make([]float64, 6)`; results are written into it |
| Error message (`char*`) | `serr []byte` | Pass `make([]byte, sweg.AsMaxch)`, or `nil` if you don't need the text |
| String input (`char*`) | `[]byte` | Pass `[]byte("Sirius")`; no zero byte needed |
| String result (`char*`) | `string` | `Version()`, `GetPlanetName(sweg.SeMars)` |
| Return code (`int`) | `int32` | Most calc functions return `< 0` on error (message is in `serr`) |

So the pattern is always: allocate your output slices, call the function, check the
return code, read the slices.

C never touches your slices directly. A result that doesn't fit is cut off, and an input
slice that is too short is filled up with zeros.

## What's included

All 106 functions of the public C API, plus `SetAstroModel` and `CalcEpsilon`. The
most-used groups:

| Area | Functions |
|---|---|
| **Planet & body positions** | `Calc`, `CalcUt`, `CalcPctr`, `NodAps`, `NodApsUt`, `GetOrbitalElements` |
| **Crossings** | `Solcross`, `Mooncross`, `MooncrossNode`, `HelioCross`, each also with `Ut` |
| **Fixed stars** | `Fixstar`, `FixstarUt`, `FixstarMag`, `Fixstar2`, `Fixstar2Ut` |
| **Houses & angles** | `Houses`, `HousesEx`, `HousesEx2`, `HousePos`, `HouseName`, `GauquelinSector` |
| **Eclipses & occultations** | `SolEclipseWhen*`, `LunEclipseWhen*`, `LunOccultWhen*`, `…How`, `…Where` |
| **Rise / set / transit / horizon** | `RiseTrans`, `RiseTransTrueHor`, `Azalt`, `AzaltRev`, `Refrac` |
| **Heliacal phenomena** | `HeliacalUt`, `HeliacalPhenoUt`, `VisLimitMag`, `HeliacalAngle` |
| **Dates & time** | `Julday`, `Revjul`, `UtcToJd`, `DateConversion`, `Deltat`, `Sidtime`, `TimeEqu` |
| **Sidereal / ayanamsa** | `SetSidMode`, `GetAyanamsa`, `GetAyanamsaUt`, `GetAyanamsaName` |
| **Setup & config** | `SetEphePath`, `SetJplFile`, `SetTopo`, `SetTidAcc`, `Version`, `GetPlanetName`, `Close` |
| **Coordinate & math utilities** | `Degnorm`, `SplitDeg`, `Cotrans`, `CalcEpsilon`, `DegMidp` |

Constants are exported in Go-idiomatic CamelCase, e.g. bodies `SeSun`, `SeMoon`,
`SeTrueNode`; flags `SeflgSwieph`, `SeflgSpeed`, `SeflgSidereal`; calendars
`SeGregCal`, `SeJulCal`. See [`constants.go`](constants.go) for the full list.

## Thread safety

Swiss Ephemeris keeps global state and isn't thread-safe. `sweg` guards every call
that touches it with an internal mutex, so it's safe to call from multiple goroutines —
calls are serialized rather than run in parallel.

Settings such as `SetTopo`, `SetSidMode` or `SetEphePath` apply to the whole process. If
goroutines need different settings, hold a lock of your own from the setting to the last
calculation that depends on it.

## Ephemeris data files

The library trusts these files and does not check their contents, so only use files from
Astrodienst or another source you trust.

For maximum precision and the widest date range, download the Swiss Ephemeris data
files (`.se1`) from [Astrodienst](https://www.astro.com/ftp/swisseph/ephe/) and point
to them with `SetEphePath`. Without them, the library falls back to its built-in
(Moshier) ephemeris automatically — lower precision, but no setup required.

## Credits & license

Swiss Ephemeris is created and copyrighted by
[Astrodienst AG, Zürich](https://www.astro.com/swisseph/). It is dual-licensed under
the **AGPL-3.0** ([text](agpl-3.0.txt)) or a **commercial license**. Its
[license conditions](LICENSE-swisseph.txt) govern the bundled C sources and any software
you distribute, or run as a public service, that is built with them. Review them before
shipping a product.

The C files come from [aloistr/swisseph](https://github.com/aloistr/swisseph) at commit
`3084917`, with one fix for a buffer overflow in `swehel.c` taken from version 2.10.04.
