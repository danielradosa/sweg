package sweg

// #include "swephexp.h"
import "C"

// Fixstar computes the position of a fixed star at tjd, a Julian day in ephemeris
// time, with the layout described at Calc. It needs the star file SeStarfile in the
// ephemeris path.
//
// star is a traditional name such as "Aldebaran" or a comma and a nomenclature name
// such as ",alTau". The full name is written back if star has room for it.
func Fixstar(star []byte, tjd float64, iflag int, xx []float64, serr []byte) int32 {
	var cXx [6]float64
	var cStar, cSerr text
	cStar.load(star)
	mu.Lock()
	defer mu.Unlock()
	ret := C.swe_fixstar(cStar.ptr(), C.double(tjd), C.int32(iflag), (*C.double)(&cXx[0]), cSerr.ptr())
	cStar.storeName(star)
	copy(xx, cXx[:])
	cSerr.store(serr)
	return int32(ret)
}

// FixstarUt is Fixstar in universal time.
func FixstarUt(star []byte, tjdUt float64, iflag int, xx []float64, serr []byte) int32 {
	var cXx [6]float64
	var cStar, cSerr text
	cStar.load(star)
	mu.Lock()
	defer mu.Unlock()
	ret := C.swe_fixstar_ut(cStar.ptr(), C.double(tjdUt), C.int32(iflag), (*C.double)(&cXx[0]), cSerr.ptr())
	cStar.storeName(star)
	copy(xx, cXx[:])
	cSerr.store(serr)
	return int32(ret)
}

// FixstarMag stores the magnitude of a fixed star in mag[0].
func FixstarMag(star []byte, mag []float64, serr []byte) int32 {
	var cMag C.double
	var cStar, cSerr text
	cStar.load(star)
	mu.Lock()
	defer mu.Unlock()
	ret := C.swe_fixstar_mag(cStar.ptr(), &cMag, cSerr.ptr())
	cStar.storeName(star)
	set(mag, float64(cMag))
	cSerr.store(serr)
	return int32(ret)
}

// Fixstar2 is a faster Fixstar that keeps the whole star file in memory.
func Fixstar2(star []byte, tjd float64, iflag int, xx []float64, serr []byte) int32 {
	var cXx [6]float64
	var cStar, cSerr text
	cStar.load(star)
	mu.Lock()
	defer mu.Unlock()
	ret := C.swe_fixstar2(cStar.ptr(), C.double(tjd), C.int32(iflag), (*C.double)(&cXx[0]), cSerr.ptr())
	cStar.storeName(star)
	copy(xx, cXx[:])
	cSerr.store(serr)
	return int32(ret)
}

// Fixstar2Ut is Fixstar2 in universal time.
func Fixstar2Ut(star []byte, tjdUt float64, iflag int, xx []float64, serr []byte) int32 {
	var cXx [6]float64
	var cStar, cSerr text
	cStar.load(star)
	mu.Lock()
	defer mu.Unlock()
	ret := C.swe_fixstar2_ut(cStar.ptr(), C.double(tjdUt), C.int32(iflag), (*C.double)(&cXx[0]), cSerr.ptr())
	cStar.storeName(star)
	copy(xx, cXx[:])
	cSerr.store(serr)
	return int32(ret)
}

// Fixstar2Mag is FixstarMag on the star file kept in memory.
func Fixstar2Mag(star []byte, mag []float64, serr []byte) int32 {
	var cMag C.double
	var cStar, cSerr text
	cStar.load(star)
	mu.Lock()
	defer mu.Unlock()
	ret := C.swe_fixstar2_mag(cStar.ptr(), &cMag, cSerr.ptr())
	cStar.storeName(star)
	set(mag, float64(cMag))
	cSerr.store(serr)
	return int32(ret)
}
