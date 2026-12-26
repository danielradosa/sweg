package sweg

// #include "swephexp.h"
import "C"

// Houses computes the house cusps for the house system hsys, a letter such as 'P' for
// Placidus or 'W' for whole signs. cusps[1] to cusps[12] receive the house cusps (to cusps[36] for Gauquelin sectors) and
// ascmc the points indexed by SeAsc, SeMc and so on.
// It returns Err if the system cannot be computed at this latitude; the result is
// then Porphyry houses.
func Houses(tjdUt, geolat, geolon float64, hsys int, cusps, ascmc []float64) int32 {
	var cCusps [37]float64
	var cAscmc [10]float64
	mu.Lock()
	defer mu.Unlock()
	ret := C.swe_houses(C.double(tjdUt), C.double(geolat), C.double(geolon), C.int(hsys), (*C.double)(&cCusps[0]), (*C.double)(&cAscmc[0]))
	copy(cusps, cCusps[:])
	copy(ascmc, cAscmc[:])
	return int32(ret)
}

// HousesEx is Houses with calculation flags, for example SeflgSidereal.
func HousesEx(tjdUt float64, iflag int, geolat, geolon float64, hsys int, cusps, ascmc []float64) int32 {
	var cCusps [37]float64
	var cAscmc [10]float64
	mu.Lock()
	defer mu.Unlock()
	ret := C.swe_houses_ex(C.double(tjdUt), C.int32(iflag), C.double(geolat), C.double(geolon), C.int(hsys), (*C.double)(&cCusps[0]), (*C.double)(&cAscmc[0]))
	copy(cusps, cCusps[:])
	copy(ascmc, cAscmc[:])
	return int32(ret)
}

// HousesEx2 is HousesEx with the speeds of the cusps and points. cuspSpeed and
// ascmcSpeed may be nil.
func HousesEx2(tjdUt float64, iflag int, geolat, geolon float64, hsys int, cusps, ascmc, cuspSpeed, ascmcSpeed []float64, serr []byte) int32 {
	var cCusps, cCuspSpeed [37]float64
	var cAscmc, cAscmcSpeed [10]float64
	var cSerr text
	var pCuspSpeed *C.double
	if cuspSpeed != nil {
		pCuspSpeed = (*C.double)(&cCuspSpeed[0])
	}
	var pAscmcSpeed *C.double
	if ascmcSpeed != nil {
		pAscmcSpeed = (*C.double)(&cAscmcSpeed[0])
	}
	mu.Lock()
	defer mu.Unlock()
	ret := C.swe_houses_ex2(C.double(tjdUt), C.int32(iflag), C.double(geolat), C.double(geolon), C.int(hsys), (*C.double)(&cCusps[0]), (*C.double)(&cAscmc[0]), pCuspSpeed, pAscmcSpeed, cSerr.ptr())
	copy(cusps, cCusps[:])
	copy(ascmc, cAscmc[:])
	copy(cuspSpeed, cCuspSpeed[:])
	copy(ascmcSpeed, cAscmcSpeed[:])
	cSerr.store(serr)
	return int32(ret)
}

// HousesArmc is Houses for a right ascension of the meridian armc and a true obliquity
// eps instead of a date and a longitude. For Sunshine houses ('I'), ascmc[9] must hold
// the declination of the Sun.
func HousesArmc(armc, geolat, eps float64, hsys int, cusps, ascmc []float64) int32 {
	var cCusps [37]float64
	var cAscmc [10]float64
	copy(cAscmc[:], ascmc)
	mu.Lock()
	defer mu.Unlock()
	ret := C.swe_houses_armc(C.double(armc), C.double(geolat), C.double(eps), C.int(hsys), (*C.double)(&cCusps[0]), (*C.double)(&cAscmc[0]))
	copy(cusps, cCusps[:])
	copy(ascmc, cAscmc[:])
	return int32(ret)
}

// HousesArmcEx2 is HousesArmc with the speeds of the cusps and points. cuspSpeed and
// ascmcSpeed may be nil.
func HousesArmcEx2(armc, geolat, eps float64, hsys int, cusps, ascmc, cuspSpeed, ascmcSpeed []float64, serr []byte) int32 {
	var cCusps, cCuspSpeed [37]float64
	var cAscmc, cAscmcSpeed [10]float64
	var cSerr text
	copy(cAscmc[:], ascmc)
	var pCuspSpeed *C.double
	if cuspSpeed != nil {
		pCuspSpeed = (*C.double)(&cCuspSpeed[0])
	}
	var pAscmcSpeed *C.double
	if ascmcSpeed != nil {
		pAscmcSpeed = (*C.double)(&cAscmcSpeed[0])
	}
	mu.Lock()
	defer mu.Unlock()
	ret := C.swe_houses_armc_ex2(C.double(armc), C.double(geolat), C.double(eps), C.int(hsys), (*C.double)(&cCusps[0]), (*C.double)(&cAscmc[0]), pCuspSpeed, pAscmcSpeed, cSerr.ptr())
	copy(cusps, cCusps[:])
	copy(ascmc, cAscmc[:])
	copy(cuspSpeed, cCuspSpeed[:])
	copy(ascmcSpeed, cAscmcSpeed[:])
	cSerr.store(serr)
	return int32(ret)
}

// HousePos returns the house position of a body, from 1 to 12.999 (36.999 for Gauquelin
// sectors), or 0 on error. xpin holds the ecliptic longitude and latitude of the body,
// eps is the true obliquity.
func HousePos(armc, geolat, eps float64, hsys int, xpin []float64, serr []byte) float64 {
	var cXpin [2]float64
	var cSerr text
	copy(cXpin[:], xpin)
	mu.Lock()
	defer mu.Unlock()
	ret := C.swe_house_pos(C.double(armc), C.double(geolat), C.double(eps), C.int(hsys), (*C.double)(&cXpin[0]), cSerr.ptr())
	cSerr.store(serr)
	return float64(ret)
}

// HouseName returns the name of house system hsys.
func HouseName(hsys int32) string {
	return C.GoString(C.swe_house_name(C.int(hsys)))
}

// GauquelinSector stores the Gauquelin sector of body ipl, or of starname if it is not
// empty, in dgsect[0].
func GauquelinSector(tUt float64, ipl int, starname []byte, iflag, imeth int, geopos []float64, atpress, attemp float64, dgsect []float64, serr []byte) int32 {
	var cGeopos [3]float64
	var cDgsect C.double
	var cStarname, cSerr text
	cStarname.load(starname)
	copy(cGeopos[:], geopos)
	mu.Lock()
	defer mu.Unlock()
	ret := C.swe_gauquelin_sector(C.double(tUt), C.int32(ipl), cStarname.ptr(), C.int32(iflag), C.int32(imeth), (*C.double)(&cGeopos[0]), C.double(atpress), C.double(attemp), &cDgsect, cSerr.ptr())
	cStarname.storeName(starname)
	set(dgsect, float64(cDgsect))
	cSerr.store(serr)
	return int32(ret)
}
