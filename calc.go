package sweg

// #include "swephexp.h"
import "C"

import "math"

// Calc computes the position of body ipl at tjd, a Julian day in ephemeris time.
// xx receives six values: longitude, latitude, distance and their daily speeds.
// The speeds are 0 unless iflag has SeflgSpeed.
// It returns the flags that were used, or Err.
func Calc(tjd float64, ipl, iflag int, xx []float64, serr []byte) int32 {
	var cXx [6]float64
	var cSerr text
	mu.Lock()
	defer mu.Unlock()
	ret := C.swe_calc(day(tjd), C.int(ipl), C.int32(iflag), (*C.double)(&cXx[0]), cSerr.ptr())
	copy(xx, cXx[:])
	cSerr.store(serr)
	return int32(ret)
}

// CalcUt is Calc for a Julian day in universal time.
func CalcUt(tjdUt float64, ipl, iflag int, xx []float64, serr []byte) int32 {
	var cXx [6]float64
	var cSerr text
	mu.Lock()
	defer mu.Unlock()
	ret := C.swe_calc_ut(day(tjdUt), C.int32(ipl), C.int32(iflag), (*C.double)(&cXx[0]), cSerr.ptr())
	copy(xx, cXx[:])
	cSerr.store(serr)
	return int32(ret)
}

// CalcPctr computes the position of body ipl as seen from the center of body iplctr.
// The result has the layout described at Calc.
func CalcPctr(tjd float64, ipl, iplctr, iflag int, xxret []float64, serr []byte) int32 {
	var cXxret [6]float64
	var cSerr text
	mu.Lock()
	defer mu.Unlock()
	ret := C.swe_calc_pctr(day(tjd), C.int32(ipl), C.int32(iplctr), C.int32(iflag), (*C.double)(&cXxret[0]), cSerr.ptr())
	copy(xxret, cXxret[:])
	cSerr.store(serr)
	return int32(ret)
}

// Epsilon is the obliquity of the ecliptic, in degrees.
type Epsilon struct {
	Teps float64 // true obliquity, which includes nutation
	Eps  float64 // mean obliquity
	Seps float64 // sine of the mean obliquity
	Ceps float64 // cosine of the mean obliquity
}

// CalcEpsilon computes the obliquity of the ecliptic at tjd, a Julian day in
// ephemeris time. HousePos and the HousesArmc functions expect Teps.
func CalcEpsilon(tjd float64, iflag int32) Epsilon {
	var xx [6]float64
	Calc(tjd, SeEclNut, int(iflag), xx[:], nil)
	sin, cos := math.Sincos(xx[1] * Degtorad)
	return Epsilon{Teps: xx[0], Eps: xx[1], Seps: sin, Ceps: cos}
}

// canSearch reports whether a crossing of longitude x can be searched from jd on. The
// library would loop forever on values that are not finite. Callers also reduce x to one
// turn, because it never reaches a longitude like 1e18 either.
func canSearch(x, jd float64, serr []byte) bool {
	if math.Abs(x) <= math.MaxFloat64 && math.Abs(jd) < maxDay {
		return true
	}
	storeText(serr, []byte("the longitude or the start date is out of range"))
	return false
}

// Solcross returns when the Sun next crosses longitude x2cross after jdEt, in ephemeris
// time. A result before jdEt means an error. SeflgHelctr is not possible.
func Solcross(x2cross, jdEt float64, flag int, serr []byte) float64 {
	if flag&SeflgHelctr != 0 {
		storeText(serr, []byte("the Sun has no heliocentric position"))
		return math.Inf(-1)
	}
	if !canSearch(x2cross, jdEt, serr) {
		return math.Inf(-1)
	}
	var cSerr text
	mu.Lock()
	defer mu.Unlock()
	ret := C.swe_solcross(C.double(math.Mod(x2cross, 360)), day(jdEt), C.int32(flag), cSerr.ptr())
	cSerr.store(serr)
	return float64(ret)
}

// SolcrossUt is Solcross in universal time.
func SolcrossUt(x2cross, jdUt float64, flag int, serr []byte) float64 {
	if flag&SeflgHelctr != 0 {
		storeText(serr, []byte("the Sun has no heliocentric position"))
		return math.Inf(-1)
	}
	if !canSearch(x2cross, jdUt, serr) {
		return math.Inf(-1)
	}
	var cSerr text
	mu.Lock()
	defer mu.Unlock()
	ret := C.swe_solcross_ut(C.double(math.Mod(x2cross, 360)), day(jdUt), C.int32(flag), cSerr.ptr())
	cSerr.store(serr)
	return float64(ret)
}

// Mooncross returns when the Moon next crosses longitude x2cross after jdEt, in
// ephemeris time. A result before jdEt means an error.
func Mooncross(x2cross, jdEt float64, flag int, serr []byte) float64 {
	if !canSearch(x2cross, jdEt, serr) {
		return math.Inf(-1)
	}
	var cSerr text
	mu.Lock()
	defer mu.Unlock()
	ret := C.swe_mooncross(C.double(math.Mod(x2cross, 360)), day(jdEt), C.int32(flag), cSerr.ptr())
	cSerr.store(serr)
	return float64(ret)
}

// MooncrossUt is Mooncross in universal time.
func MooncrossUt(x2cross, jdUt float64, flag int, serr []byte) float64 {
	if !canSearch(x2cross, jdUt, serr) {
		return math.Inf(-1)
	}
	var cSerr text
	mu.Lock()
	defer mu.Unlock()
	ret := C.swe_mooncross_ut(C.double(math.Mod(x2cross, 360)), day(jdUt), C.int32(flag), cSerr.ptr())
	cSerr.store(serr)
	return float64(ret)
}

// MooncrossNode returns when the Moon next crosses one of its nodes after jdEt, in
// ephemeris time, with its position at that moment in xlon[0] and xlat[0].
// A result before jdEt means an error.
func MooncrossNode(jdEt float64, flag int, xlon, xlat []float64, serr []byte) float64 {
	if !canSearch(0, jdEt, serr) {
		return math.Inf(-1)
	}
	var cXlon, cXlat C.double
	var cSerr text
	mu.Lock()
	defer mu.Unlock()
	ret := C.swe_mooncross_node(day(jdEt), C.int32(flag), &cXlon, &cXlat, cSerr.ptr())
	set(xlon, float64(cXlon))
	set(xlat, float64(cXlat))
	cSerr.store(serr)
	return float64(ret)
}

// MooncrossNodeUt is MooncrossNode in universal time.
func MooncrossNodeUt(jdUt float64, flag int, xlon, xlat []float64, serr []byte) float64 {
	if !canSearch(0, jdUt, serr) {
		return math.Inf(-1)
	}
	var cXlon, cXlat C.double
	var cSerr text
	mu.Lock()
	defer mu.Unlock()
	ret := C.swe_mooncross_node_ut(day(jdUt), C.int32(flag), &cXlon, &cXlat, cSerr.ptr())
	set(xlon, float64(cXlon))
	set(xlat, float64(cXlat))
	cSerr.store(serr)
	return float64(ret)
}

// HelioCross finds when planet ipl next crosses the heliocentric longitude x2cross, or
// last crossed it if dir is negative, and stores the time in jdCross[0]. The result
// is approximate.
func HelioCross(ipl int, x2cross, jdEt float64, iflag, dir int, jdCross []float64, serr []byte) int32 {
	if !canSearch(x2cross, jdEt, serr) {
		return Err
	}
	var cJdCross C.double
	var cSerr text
	mu.Lock()
	defer mu.Unlock()
	ret := C.swe_helio_cross(C.int32(ipl), C.double(math.Mod(x2cross, 360)), day(jdEt), C.int32(iflag), C.int32(dir), &cJdCross, cSerr.ptr())
	set(jdCross, float64(cJdCross))
	cSerr.store(serr)
	return int32(ret)
}

// HelioCrossUt is HelioCross in universal time.
func HelioCrossUt(ipl int, x2cross, jdUt float64, iflag, dir int, jdCross []float64, serr []byte) int32 {
	if !canSearch(x2cross, jdUt, serr) {
		return Err
	}
	var cJdCross C.double
	var cSerr text
	mu.Lock()
	defer mu.Unlock()
	ret := C.swe_helio_cross_ut(C.int32(ipl), C.double(math.Mod(x2cross, 360)), day(jdUt), C.int32(iflag), C.int32(dir), &cJdCross, cSerr.ptr())
	set(jdCross, float64(cJdCross))
	cSerr.store(serr)
	return int32(ret)
}

// Pheno computes the phase angle, phase, elongation, apparent diameter and apparent
// magnitude of body ipl, in attr[0] to attr[4].
func Pheno(tjd float64, ipl, iflag int, attr []float64, serr []byte) int32 {
	var cAttr [20]float64
	var cSerr text
	mu.Lock()
	defer mu.Unlock()
	ret := C.swe_pheno(day(tjd), C.int32(ipl), C.int32(iflag), (*C.double)(&cAttr[0]), cSerr.ptr())
	copy(attr, cAttr[:])
	cSerr.store(serr)
	return int32(ret)
}

// PhenoUt is Pheno in universal time.
func PhenoUt(tjdUt float64, ipl, iflag int, attr []float64, serr []byte) int32 {
	var cAttr [20]float64
	var cSerr text
	mu.Lock()
	defer mu.Unlock()
	ret := C.swe_pheno_ut(day(tjdUt), C.int32(ipl), C.int32(iflag), (*C.double)(&cAttr[0]), cSerr.ptr())
	copy(attr, cAttr[:])
	cSerr.store(serr)
	return int32(ret)
}

// NodAps computes the ascending and descending node, the perihelion and the aphelion
// of body ipl. Each has the layout described at Calc. The SeNodbit constants select
// the method.
func NodAps(tjdEt float64, ipl, iflag, method int, xnasc, xndsc, xperi, xaphe []float64, serr []byte) int32 {
	var cXnasc, cXndsc, cXperi, cXaphe [6]float64
	var cSerr text
	mu.Lock()
	defer mu.Unlock()
	ret := C.swe_nod_aps(day(tjdEt), C.int32(ipl), C.int32(iflag), C.int32(method), (*C.double)(&cXnasc[0]), (*C.double)(&cXndsc[0]), (*C.double)(&cXperi[0]), (*C.double)(&cXaphe[0]), cSerr.ptr())
	copy(xnasc, cXnasc[:])
	copy(xndsc, cXndsc[:])
	copy(xperi, cXperi[:])
	copy(xaphe, cXaphe[:])
	cSerr.store(serr)
	return int32(ret)
}

// NodApsUt is NodAps in universal time.
func NodApsUt(tjdUt float64, ipl, iflag, method int, xnasc, xndsc, xperi, xaphe []float64, serr []byte) int32 {
	var cXnasc, cXndsc, cXperi, cXaphe [6]float64
	var cSerr text
	mu.Lock()
	defer mu.Unlock()
	ret := C.swe_nod_aps_ut(day(tjdUt), C.int32(ipl), C.int32(iflag), C.int32(method), (*C.double)(&cXnasc[0]), (*C.double)(&cXndsc[0]), (*C.double)(&cXperi[0]), (*C.double)(&cXaphe[0]), cSerr.ptr())
	copy(xnasc, cXnasc[:])
	copy(xndsc, cXndsc[:])
	copy(xperi, cXperi[:])
	copy(xaphe, cXaphe[:])
	cSerr.store(serr)
	return int32(ret)
}

// GetOrbitalElements computes the osculating orbital elements of body ipl, in dret[0] to
// dret[16].
func GetOrbitalElements(tjdEt float64, ipl, iflag int, dret []float64, serr []byte) int32 {
	var cDret [50]float64
	var cSerr text
	mu.Lock()
	defer mu.Unlock()
	ret := C.swe_get_orbital_elements(day(tjdEt), C.int32(ipl), C.int32(iflag), (*C.double)(&cDret[0]), cSerr.ptr())
	copy(dret, cDret[:])
	cSerr.store(serr)
	return int32(ret)
}

// OrbitMaxMinTrueDistance computes the greatest, smallest and current distance of
// body ipl, in astronomical units.
func OrbitMaxMinTrueDistance(tjdEt float64, ipl, iflag int, dmax, dmin, dtrue []float64, serr []byte) int32 {
	var cDmax, cDmin, cDtrue C.double
	var cSerr text
	mu.Lock()
	defer mu.Unlock()
	ret := C.swe_orbit_max_min_true_distance(day(tjdEt), C.int32(ipl), C.int32(iflag), &cDmax, &cDmin, &cDtrue, cSerr.ptr())
	set(dmax, float64(cDmax))
	set(dmin, float64(cDmin))
	set(dtrue, float64(cDtrue))
	cSerr.store(serr)
	return int32(ret)
}
