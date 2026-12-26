package sweg

// #include "swephexp.h"
import "C"

import (
	"bytes"
	"fmt"
)

// RiseTrans stores the next rise, set or transit of planet ipl after tjdUt in tret[0],
// or of starname if it is not empty. rsmi is SeCalcRise, SeCalcSet, SeCalcMtransit or
// SeCalcItransit. It returns -2 if the body does not rise or set.
// geopos holds longitude, latitude and height above sea in meters.
func RiseTrans(tjdUt float64, ipl int, starname []byte, epheflag, rsmi int, geopos []float64, atpress, attemp float64, tret []float64, serr []byte) int32 {
	var cGeopos [3]float64
	var cTret C.double
	var cStarname, cSerr text
	cStarname.load(starname)
	copy(cGeopos[:], geopos)
	mu.Lock()
	defer mu.Unlock()
	ret := C.swe_rise_trans(C.double(tjdUt), C.int32(ipl), cStarname.ptr(), C.int32(epheflag), C.int32(rsmi), (*C.double)(&cGeopos[0]), C.double(atpress), C.double(attemp), &cTret, cSerr.ptr())
	cStarname.storeName(starname)
	set(tret, float64(cTret))
	cSerr.store(serr)
	return int32(ret)
}

// RiseTransTrueHor is RiseTrans for a horizon at the altitude horhgt, in degrees. -100
// stands for the sea horizon as seen from the height in geopos.
func RiseTransTrueHor(tjdUt float64, ipl int, starname []byte, epheflag, rsmi int, geopos []float64, atpress, attemp, horhgt float64, tret []float64, serr []byte) int32 {
	var cGeopos [3]float64
	var cTret C.double
	var cStarname, cSerr text
	cStarname.load(starname)
	copy(cGeopos[:], geopos)
	mu.Lock()
	defer mu.Unlock()
	ret := C.swe_rise_trans_true_hor(C.double(tjdUt), C.int32(ipl), cStarname.ptr(), C.int32(epheflag), C.int32(rsmi), (*C.double)(&cGeopos[0]), C.double(atpress), C.double(attemp), C.double(horhgt), &cTret, cSerr.ptr())
	cStarname.storeName(starname)
	set(tret, float64(cTret))
	cSerr.store(serr)
	return int32(ret)
}

// Azalt converts ecliptic (SeEcl2hor) or equatorial (SeEqu2hor) coordinates xin to
// horizontal ones. xaz receives the azimuth from south, clockwise, and the true and
// apparent altitude.
func Azalt(tjdUt float64, calcFlag int, geopos []float64, atpress, attemp float64, xin, xaz []float64) {
	var cGeopos, cXin, cXaz [3]float64
	copy(cGeopos[:], geopos)
	copy(cXin[:], xin)
	mu.Lock()
	defer mu.Unlock()
	C.swe_azalt(C.double(tjdUt), C.int32(calcFlag), (*C.double)(&cGeopos[0]), C.double(atpress), C.double(attemp), (*C.double)(&cXin[0]), (*C.double)(&cXaz[0]))
	copy(xaz, cXaz[:])
}

// AzaltRev converts azimuth and true altitude to ecliptic (SeHor2ecl) or equatorial
// (SeHor2equ) coordinates.
func AzaltRev(tjdUt float64, calcFlag int, geopos, xin, xout []float64) {
	var cGeopos, cXin, cXout [3]float64
	copy(cGeopos[:], geopos)
	copy(cXin[:], xin)
	mu.Lock()
	defer mu.Unlock()
	C.swe_azalt_rev(C.double(tjdUt), C.int32(calcFlag), (*C.double)(&cGeopos[0]), (*C.double)(&cXin[0]), (*C.double)(&cXout[0]))
	copy(xout, cXout[:])
}

// Refrac converts a true altitude to an apparent one (SeTrueToApp) or back
// (SeAppToTrue).
func Refrac(inalt, atpress, attemp float64, calcFlag int32) float64 {
	mu.Lock()
	defer mu.Unlock()
	return float64(C.swe_refrac(C.double(inalt), C.double(atpress), C.double(attemp), C.int32(calcFlag)))
}

// RefracExtended is Refrac for an observer at height geoalt. dret receives the true and
// apparent altitude, the refraction and the dip of the horizon.
func RefracExtended(inalt, geoalt, atpress, attemp, lapseRate float64, calcFlag int, dret []float64) float64 {
	var cDret [20]float64
	mu.Lock()
	defer mu.Unlock()
	ret := C.swe_refrac_extended(C.double(inalt), C.double(geoalt), C.double(atpress), C.double(attemp), C.double(lapseRate), C.int32(calcFlag), (*C.double)(&cDret[0]))
	copy(dret, cDret[:])
	return float64(ret)
}

// SetLapseRate sets the atmospheric lapse rate that Azalt and RiseTrans use, in K/m.
func SetLapseRate(lapseRate float64) {
	mu.Lock()
	defer mu.Unlock()
	C.swe_set_lapse_rate(C.double(lapseRate))
}

// HeliacalUt finds the next heliacal event of a planet or star. typeEvent is
// SeHeliacalRising or another event constant. Numbered asteroids are not supported. dret receives the beginning, the optimum
// and the end of the visibility.
//
// geopos holds longitude, latitude and height in meters; datm pressure in hPa,
// temperature in °C, relative humidity in % and visibility in km; dobs the age and
// Snellen ratio of the observer and four values for optical instruments. Zero values
// select defaults.
func HeliacalUt(tjdstartUt float64, geopos, datm, dobs []float64, objectName []byte, typeEvent, iflag int, dret []float64, serr []byte) int32 {
	if err := checkHeliacal(objectName, typeEvent); err != "" {
		storeText(serr, []byte(err))
		return Err
	}
	var cGeopos [3]float64
	var cDatm [4]float64
	var cDobs [6]float64
	var cDret [50]float64
	var cObjectName, cSerr text
	copy(cGeopos[:], geopos)
	copy(cDatm[:], datm)
	copy(cDobs[:], dobs)
	cObjectName.load(objectName)
	mu.Lock()
	defer mu.Unlock()
	ret := C.swe_heliacal_ut(C.double(tjdstartUt), (*C.double)(&cGeopos[0]), (*C.double)(&cDatm[0]), (*C.double)(&cDobs[0]), cObjectName.ptr(), C.int32(typeEvent), C.int32(iflag), (*C.double)(&cDret[0]), cSerr.ptr())
	copy(dret, cDret[:])
	cSerr.store(serr)
	return int32(ret)
}

// checkHeliacal returns an error text for a search that the library cannot do. It looks
// up the start of the search in a table without checking the bounds, and would crash.
func checkHeliacal(objectName []byte, typeEvent int) string {
	if typeEvent < SeHeliacalRising || typeEvent > SeAcronychalSetting {
		return fmt.Sprintf("event type %d is not between %d and %d", typeEvent, SeHeliacalRising, SeAcronychalSetting)
	}
	// Signs count too: C reads a large negative number as a positive one.
	name := bytes.TrimLeft(cString(objectName), " \t\n\v\f\r+-")
	if len(name) > 0 && '0' <= name[0] && name[0] <= '9' {
		return "heliacal events are not available for numbered asteroids"
	}
	return ""
}

// HeliacalPhenoUt computes details of a heliacal event, in darr[0] to darr[29]. The
// inputs are described at HeliacalUt.
func HeliacalPhenoUt(tjdUt float64, geopos, datm, dobs []float64, objectName []byte, typeEvent, helflag int, darr []float64, serr []byte) int32 {
	var cGeopos [3]float64
	var cDatm [4]float64
	var cDobs [6]float64
	var cDarr [50]float64
	var cObjectName, cSerr text
	copy(cGeopos[:], geopos)
	copy(cDatm[:], datm)
	copy(cDobs[:], dobs)
	cObjectName.load(objectName)
	mu.Lock()
	defer mu.Unlock()
	ret := C.swe_heliacal_pheno_ut(C.double(tjdUt), (*C.double)(&cGeopos[0]), (*C.double)(&cDatm[0]), (*C.double)(&cDobs[0]), cObjectName.ptr(), C.int32(typeEvent), C.int32(helflag), (*C.double)(&cDarr[0]), cSerr.ptr())
	copy(darr, cDarr[:])
	cSerr.store(serr)
	return int32(ret)
}

// VisLimitMag stores the limiting visual magnitude at the position of an object in
// dret[0]. The inputs are described at HeliacalUt. It returns -2 if the object is below
// the horizon.
func VisLimitMag(tjdut float64, geopos, datm, dobs []float64, objectName []byte, helflag int, dret []float64, serr []byte) int32 {
	var cGeopos [3]float64
	var cDatm [4]float64
	var cDobs [6]float64
	var cDret [50]float64
	var cObjectName, cSerr text
	copy(cGeopos[:], geopos)
	copy(cDatm[:], datm)
	copy(cDobs[:], dobs)
	cObjectName.load(objectName)
	mu.Lock()
	defer mu.Unlock()
	ret := C.swe_vis_limit_mag(C.double(tjdut), (*C.double)(&cGeopos[0]), (*C.double)(&cDatm[0]), (*C.double)(&cDobs[0]), cObjectName.ptr(), C.int32(helflag), (*C.double)(&cDret[0]), cSerr.ptr())
	copy(dret, cDret[:])
	cSerr.store(serr)
	return int32(ret)
}

// HeliacalAngle computes the heliacal angle of an object of magnitude mag. dret
// receives the optimum altitude of the object, the arcus visionis and the difference.
func HeliacalAngle(tjdut float64, dgeo, datm, dobs []float64, helflag int, mag, aziObj, aziSun, aziMoon, altMoon float64, dret []float64, serr []byte) int32 {
	var cDgeo [3]float64
	var cDatm [4]float64
	var cDobs [6]float64
	var cDret [50]float64
	var cSerr text
	copy(cDgeo[:], dgeo)
	copy(cDatm[:], datm)
	copy(cDobs[:], dobs)
	mu.Lock()
	defer mu.Unlock()
	ret := C.swe_heliacal_angle(C.double(tjdut), (*C.double)(&cDgeo[0]), (*C.double)(&cDatm[0]), (*C.double)(&cDobs[0]), C.int32(helflag), C.double(mag), C.double(aziObj), C.double(aziSun), C.double(aziMoon), C.double(altMoon), (*C.double)(&cDret[0]), cSerr.ptr())
	copy(dret, cDret[:])
	cSerr.store(serr)
	return int32(ret)
}

// TopoArcusVisionis stores the topocentric arcus visionis of an object of magnitude
// mag in dret[0].
func TopoArcusVisionis(tjdut float64, dgeo, datm, dobs []float64, helflag int, mag, aziObj, altObj, aziSun, aziMoon, altMoon float64, dret []float64, serr []byte) int32 {
	var cDgeo [3]float64
	var cDatm [4]float64
	var cDobs [6]float64
	var cDret [50]float64
	var cSerr text
	copy(cDgeo[:], dgeo)
	copy(cDatm[:], datm)
	copy(cDobs[:], dobs)
	mu.Lock()
	defer mu.Unlock()
	ret := C.swe_topo_arcus_visionis(C.double(tjdut), (*C.double)(&cDgeo[0]), (*C.double)(&cDatm[0]), (*C.double)(&cDobs[0]), C.int32(helflag), C.double(mag), C.double(aziObj), C.double(altObj), C.double(aziSun), C.double(aziMoon), C.double(altMoon), (*C.double)(&cDret[0]), cSerr.ptr())
	copy(dret, cDret[:])
	cSerr.store(serr)
	return int32(ret)
}
