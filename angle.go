package sweg

// #include "swephexp.h"
import "C"

// Degnorm returns x normalized to the range [0, 360).
func Degnorm(x float64) float64 {
	return float64(C.swe_degnorm(C.double(x)))
}

// Radnorm returns x normalized to the range [0, 2π).
func Radnorm(x float64) float64 {
	return float64(C.swe_radnorm(C.double(x)))
}

// DegMidp returns the midpoint of two angles in degrees.
func DegMidp(x1, x0 float64) float64 {
	return float64(C.swe_deg_midp(C.double(x1), C.double(x0)))
}

// RadMidp returns the midpoint of two angles in radians.
func RadMidp(x1, x0 float64) float64 {
	return float64(C.swe_rad_midp(C.double(x1), C.double(x0)))
}

// Difdegn returns p1 - p2 in degrees, normalized to [0, 360).
func Difdegn(p1, p2 float64) float64 {
	return float64(C.swe_difdegn(C.double(p1), C.double(p2)))
}

// Difdeg2n returns p1 - p2 in degrees, normalized to [-180, 180).
func Difdeg2n(p1, p2 float64) float64 {
	return float64(C.swe_difdeg2n(C.double(p1), C.double(p2)))
}

// Difrad2n returns p1 - p2 in radians, normalized to [-π, π).
func Difrad2n(p1, p2 float64) float64 {
	return float64(C.swe_difrad2n(C.double(p1), C.double(p2)))
}

// SplitDeg splits a decimal angle into degrees, minutes, seconds and a fraction of a
// second. isgn receives the sign, or the zodiac sign from 0 to 11 if roundflag has
// SeSplitDegZodiacal. Each result is stored in the first element of its slice.
func SplitDeg(ddeg float64, roundflag int, ideg, imin, isec []int, dsecfr []float64, isgn []int32) {
	var cIdeg, cImin, cIsec, cIsgn C.int32
	var cDsecfr C.double
	C.swe_split_deg(C.double(ddeg), C.int32(roundflag), &cIdeg, &cImin, &cIsec, &cDsecfr, &cIsgn)
	set(ideg, int(cIdeg))
	set(imin, int(cImin))
	set(isec, int(cIsec))
	set(dsecfr, float64(cDsecfr))
	set(isgn, int32(cIsgn))
}

// Cotrans converts equatorial coordinates xpo (longitude, latitude, distance) to ecliptic
// ones for the obliquity eps. With -eps it converts ecliptic to equatorial.
func Cotrans(xpo, xpn []float64, eps float64) {
	var cXpo, cXpn [3]float64
	copy(cXpo[:], xpo)
	C.swe_cotrans((*C.double)(&cXpo[0]), (*C.double)(&cXpn[0]), C.double(eps))
	copy(xpn, cXpn[:])
}

// CotransSp is Cotrans for a position followed by its speeds.
func CotransSp(xpo, xpn []float64, eps float64) {
	var cXpo, cXpn [6]float64
	copy(cXpo[:], xpo)
	C.swe_cotrans_sp((*C.double)(&cXpo[0]), (*C.double)(&cXpn[0]), C.double(eps))
	copy(xpn, cXpn[:])
}

// D2l rounds x to the nearest integer.
func D2l(x float64) int32 {
	return int32(C.swe_d2l(C.double(x)))
}

// Csnorm is Degnorm for centiseconds of arc.
func Csnorm(p int32) int32 {
	return int32(C.swe_csnorm(C.centisec(p)))
}

// Difcsn is Difdegn for centiseconds of arc.
func Difcsn(p1 int, p2 int32) int32 {
	return int32(C.swe_difcsn(C.centisec(p1), C.centisec(p2)))
}

// Difcs2n is Difdeg2n for centiseconds of arc.
func Difcs2n(p1 int, p2 int32) int32 {
	return int32(C.swe_difcs2n(C.centisec(p1), C.centisec(p2)))
}

// Csroundsec rounds centiseconds of arc to whole seconds, but never up to the next sign.
func Csroundsec(x int32) int32 {
	return int32(C.swe_csroundsec(C.centisec(x)))
}

// Cs2timestr formats centiseconds of time as hours, minutes and seconds separated by
// sep. suppressZero leaves out seconds that are zero.
func Cs2timestr(t int, sep byte, suppressZero bool) string {
	var buf text
	var suppress C.AS_BOOL
	if suppressZero {
		suppress = 1
	}
	return C.GoString(C.swe_cs2timestr(C.centisec(t), C.int(sep), suppress, buf.ptr()))
}

// Cs2lonlatstr formats centiseconds of arc as a geographic coordinate. pchar and mchar
// mark positive and negative values, for example 'E' and 'W'.
func Cs2lonlatstr(t int, pchar, mchar byte) string {
	var buf text
	return C.GoString(C.swe_cs2lonlatstr(C.centisec(t), C.char(pchar), C.char(mchar), buf.ptr()))
}

// Cs2degstr formats centiseconds of arc as degrees, minutes and seconds within a sign.
func Cs2degstr(t int) string {
	var buf text
	return C.GoString(C.swe_cs2degstr(C.centisec(t), buf.ptr()))
}
