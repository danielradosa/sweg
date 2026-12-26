// Package sweg binds the Swiss Ephemeris, the C library for planetary positions,
// houses, eclipses and fixed stars. The C sources are compiled into the package, so a
// C compiler is all it needs.
//
// Each function mirrors one C function: swe_calc_ut is [CalcUt], swe_houses_ex2 is
// [HousesEx2]. The Swiss Ephemeris programmer's manual documents them in full. Results
// are written into slices that the caller passes:
//
//   - A result that does not fit is cut off, so a slice may be shorter than the C array
//     it stands for, or nil. A slice that is read gets zeros for what is missing.
//   - serr receives an error or warning text, padded with zero bytes. Make it [AsMaxch]
//     bytes long.
//
// The library keeps its settings in global variables. Every function is safe for
// concurrent use, but a setting such as [SetTopo] or [SetSidMode] applies to the whole
// process: goroutines that need different settings must hold a lock of their own from
// the setting to the last calculation that depends on it.
package sweg
