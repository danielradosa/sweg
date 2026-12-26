package sweg

// #include "swephexp.h"
import "C"

// SolEclipseWhere finds the place where a solar eclipse is greatest at tjd (UT). geopos
// receives its longitude and latitude and attr the attributes described at
// SolEclipseHow. It returns the eclipse type, 0 if there is no eclipse, or Err.
func SolEclipseWhere(tjd float64, ifl int, geopos, attr []float64, serr []byte) int32 {
	var cGeopos [10]float64
	var cAttr [20]float64
	var cSerr text
	mu.Lock()
	defer mu.Unlock()
	ret := C.swe_sol_eclipse_where(C.double(tjd), C.int32(ifl), (*C.double)(&cGeopos[0]), (*C.double)(&cAttr[0]), cSerr.ptr())
	copy(geopos, cGeopos[:])
	copy(attr, cAttr[:])
	cSerr.store(serr)
	return int32(ret)
}

// SolEclipseHow computes the attributes of a solar eclipse at tjd (UT) for one place.
// geopos holds longitude, latitude and height above sea in meters.
// attr[0] to attr[10] receive: the covered part of the diameter, the ratio of the
// diameters, the covered part of the disc, the width of the core shadow in km, the
// azimuth, true and apparent altitude of the Sun, its distance from the Moon, the NASA
// magnitude, and the saros series and member.
func SolEclipseHow(tjd float64, ifl int, geopos, attr []float64, serr []byte) int32 {
	var cGeopos [3]float64
	var cAttr [20]float64
	var cSerr text
	copy(cGeopos[:], geopos)
	mu.Lock()
	defer mu.Unlock()
	ret := C.swe_sol_eclipse_how(C.double(tjd), C.int32(ifl), (*C.double)(&cGeopos[0]), (*C.double)(&cAttr[0]), cSerr.ptr())
	copy(attr, cAttr[:])
	cSerr.store(serr)
	return int32(ret)
}

// SolEclipseWhenLoc finds the next solar eclipse visible from one place, or the previous
// one if backward is not 0. tret[0] receives the time of the maximum, tret[1] to
// tret[4] the four contacts, tret[5] and tret[6] sunrise and sunset.
func SolEclipseWhenLoc(tjdStart float64, ifl int, geopos, tret, attr []float64, backward int, serr []byte) int32 {
	var cGeopos [3]float64
	var cTret [10]float64
	var cAttr [20]float64
	var cSerr text
	copy(cGeopos[:], geopos)
	mu.Lock()
	defer mu.Unlock()
	ret := C.swe_sol_eclipse_when_loc(C.double(tjdStart), C.int32(ifl), (*C.double)(&cGeopos[0]), (*C.double)(&cTret[0]), (*C.double)(&cAttr[0]), C.int32(backward), cSerr.ptr())
	copy(tret, cTret[:])
	copy(attr, cAttr[:])
	cSerr.store(serr)
	return int32(ret)
}

// SolEclipseWhenGlob finds the next solar eclipse anywhere on Earth, or the previous one
// if backward is not 0. ifltype limits the search to some SeEcl types; 0 allows all.
func SolEclipseWhenGlob(tjdStart float64, ifl, ifltype int, tret []float64, backward int, serr []byte) int32 {
	var cTret [10]float64
	var cSerr text
	mu.Lock()
	defer mu.Unlock()
	ret := C.swe_sol_eclipse_when_glob(C.double(tjdStart), C.int32(ifl), C.int32(ifltype), (*C.double)(&cTret[0]), C.int32(backward), cSerr.ptr())
	copy(tret, cTret[:])
	cSerr.store(serr)
	return int32(ret)
}

// LunEclipseHow computes the attributes of a lunar eclipse at tjdUt for one place.
// attr[0] and attr[1] receive the umbral and penumbral magnitude. It returns the eclipse
// type, or 0 if there is no eclipse or the Moon is below the horizon there. A nil geopos
// leaves the horizon out.
func LunEclipseHow(tjdUt float64, ifl int, geopos, attr []float64, serr []byte) int32 {
	var cGeopos [3]float64
	var cAttr [20]float64
	var cSerr text
	var pGeopos *C.double
	if geopos != nil {
		copy(cGeopos[:], geopos)
		pGeopos = (*C.double)(&cGeopos[0])
	}
	mu.Lock()
	defer mu.Unlock()
	ret := C.swe_lun_eclipse_how(C.double(tjdUt), C.int32(ifl), pGeopos, (*C.double)(&cAttr[0]), cSerr.ptr())
	copy(attr, cAttr[:])
	cSerr.store(serr)
	return int32(ret)
}

// LunEclipseWhen finds the next lunar eclipse, or the previous one if backward is not 0.
// ifltype limits the search to some SeEcl types; 0 allows all.
func LunEclipseWhen(tjdStart float64, ifl, ifltype int, tret []float64, backward int, serr []byte) int32 {
	var cTret [10]float64
	var cSerr text
	mu.Lock()
	defer mu.Unlock()
	ret := C.swe_lun_eclipse_when(C.double(tjdStart), C.int32(ifl), C.int32(ifltype), (*C.double)(&cTret[0]), C.int32(backward), cSerr.ptr())
	copy(tret, cTret[:])
	cSerr.store(serr)
	return int32(ret)
}

// LunEclipseWhenLoc finds the next lunar eclipse visible from one place, or the previous
// one if backward is not 0.
func LunEclipseWhenLoc(tjdStart float64, ifl int, geopos, tret, attr []float64, backward int, serr []byte) int32 {
	var cGeopos [3]float64
	var cTret [10]float64
	var cAttr [20]float64
	var cSerr text
	copy(cGeopos[:], geopos)
	mu.Lock()
	defer mu.Unlock()
	ret := C.swe_lun_eclipse_when_loc(C.double(tjdStart), C.int32(ifl), (*C.double)(&cGeopos[0]), (*C.double)(&cTret[0]), (*C.double)(&cAttr[0]), C.int32(backward), cSerr.ptr())
	copy(tret, cTret[:])
	copy(attr, cAttr[:])
	cSerr.store(serr)
	return int32(ret)
}

// LunOccultWhere is SolEclipseWhere for the occultation of planet ipl by the Moon, or of
// starname if it is not empty.
func LunOccultWhere(tjd float64, ipl int, starname []byte, ifl int, geopos, attr []float64, serr []byte) int32 {
	var cGeopos [10]float64
	var cAttr [20]float64
	var cStarname, cSerr text
	cStarname.load(starname)
	mu.Lock()
	defer mu.Unlock()
	ret := C.swe_lun_occult_where(C.double(tjd), C.int32(ipl), cStarname.ptr(), C.int32(ifl), (*C.double)(&cGeopos[0]), (*C.double)(&cAttr[0]), cSerr.ptr())
	cStarname.storeName(starname)
	copy(geopos, cGeopos[:])
	copy(attr, cAttr[:])
	cSerr.store(serr)
	return int32(ret)
}

// LunOccultWhenLoc is SolEclipseWhenLoc for the occultation of planet ipl by the Moon, or
// of starname if it is not empty.
func LunOccultWhenLoc(tjdStart float64, ipl int, starname []byte, ifl int, geopos, tret, attr []float64, backward int, serr []byte) int32 {
	var cGeopos [3]float64
	var cTret [10]float64
	var cAttr [20]float64
	var cStarname, cSerr text
	cStarname.load(starname)
	copy(cGeopos[:], geopos)
	mu.Lock()
	defer mu.Unlock()
	ret := C.swe_lun_occult_when_loc(C.double(tjdStart), C.int32(ipl), cStarname.ptr(), C.int32(ifl), (*C.double)(&cGeopos[0]), (*C.double)(&cTret[0]), (*C.double)(&cAttr[0]), C.int32(backward), cSerr.ptr())
	cStarname.storeName(starname)
	copy(tret, cTret[:])
	copy(attr, cAttr[:])
	cSerr.store(serr)
	return int32(ret)
}

// LunOccultWhenGlob is SolEclipseWhenGlob for the occultation of planet ipl by the Moon, or
// of starname if it is not empty.
func LunOccultWhenGlob(tjdStart float64, ipl int, starname []byte, ifl, ifltype int, tret []float64, backward int, serr []byte) int32 {
	var cTret [10]float64
	var cStarname, cSerr text
	cStarname.load(starname)
	mu.Lock()
	defer mu.Unlock()
	ret := C.swe_lun_occult_when_glob(C.double(tjdStart), C.int32(ipl), cStarname.ptr(), C.int32(ifl), C.int32(ifltype), (*C.double)(&cTret[0]), C.int32(backward), cSerr.ptr())
	cStarname.storeName(starname)
	copy(tret, cTret[:])
	cSerr.store(serr)
	return int32(ret)
}
