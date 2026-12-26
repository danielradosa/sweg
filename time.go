package sweg

// #include "swephexp.h"
import "C"

// Julday returns the Julian day of a date. gregflag is SeGregCal or SeJulCal. Years are
// astronomical: 0 is 1 BCE, -1 is 2 BCE.
func Julday(year, month, day int, hour float64, gregflag int32) float64 {
	return float64(C.swe_julday(C.int(year), C.int(month), C.int(day), C.double(hour), C.int(gregflag)))
}

// Revjul converts a Julian day to a date and a decimal hour. It is the reverse of
// Julday. Each result is stored in the first element of its slice.
func Revjul(jd float64, gregflag int, jyear, jmon, jday []int, jut []float64) {
	var cJyear, cJmon, cJday C.int
	var cJut C.double
	C.swe_revjul(C.double(jd), C.int(gregflag), &cJyear, &cJmon, &cJday, &cJut)
	set(jyear, int(cJyear))
	set(jmon, int(cJmon))
	set(jday, int(cJday))
	set(jut, float64(cJut))
}

// DateConversion stores the Julian day of a date in tjd[0]. c is 'g' for the Gregorian
// and 'j' for the Julian calendar. It returns Err for a date that does not exist.
func DateConversion(y, m, d int, utime float64, c byte, tjd []float64) int32 {
	var cTjd C.double
	ret := C.swe_date_conversion(C.int(y), C.int(m), C.int(d), C.double(utime), C.char(c), &cTjd)
	set(tjd, float64(cTjd))
	return int32(ret)
}

// DayOfWeek returns the day of the week of a Julian day, from 0 for Monday to 6 for
// Sunday.
func DayOfWeek(jd float64) int32 {
	return int32(C.swe_day_of_week(C.double(jd)))
}

// UtcTimeZone converts local time to UTC. dTimezone is the offset in hours, positive
// east of Greenwich; with the sign reversed it converts UTC to local time.
// Each result is stored in the first element of its slice.
func UtcTimeZone(iyear, imonth, iday, ihour, imin int, dsec, dTimezone float64, iyearOut, imonthOut, idayOut, ihourOut, iminOut []int, dsecOut []float64) {
	var cIyearOut, cImonthOut, cIdayOut, cIhourOut, cIminOut C.int32
	var cDsecOut C.double
	C.swe_utc_time_zone(C.int32(iyear), C.int32(imonth), C.int32(iday), C.int32(ihour), C.int32(imin), C.double(dsec), C.double(dTimezone), &cIyearOut, &cImonthOut, &cIdayOut, &cIhourOut, &cIminOut, &cDsecOut)
	set(iyearOut, int(cIyearOut))
	set(imonthOut, int(cImonthOut))
	set(idayOut, int(cIdayOut))
	set(ihourOut, int(cIhourOut))
	set(iminOut, int(cIminOut))
	set(dsecOut, float64(cDsecOut))
}

// UtcToJd converts a UTC date, leap seconds included, to Julian days in ephemeris time
// (dret[0]) and universal time (dret[1]).
func UtcToJd(iyear, imonth, iday, ihour, imin int, dsec float64, gregflag int, dret []float64, serr []byte) int32 {
	var cDret [2]float64
	var cSerr text
	mu.Lock()
	defer mu.Unlock()
	ret := C.swe_utc_to_jd(C.int32(iyear), C.int32(imonth), C.int32(iday), C.int32(ihour), C.int32(imin), C.double(dsec), C.int32(gregflag), (*C.double)(&cDret[0]), cSerr.ptr())
	copy(dret, cDret[:])
	cSerr.store(serr)
	return int32(ret)
}

// JdetToUtc converts a Julian day in ephemeris time to a UTC date.
// Each result is stored in the first element of its slice.
func JdetToUtc(tjdEt float64, gregflag int, iyear, imonth, iday, ihour, imin []int, dsec []float64) {
	var cIyear, cImonth, cIday, cIhour, cImin C.int32
	var cDsec C.double
	mu.Lock()
	defer mu.Unlock()
	C.swe_jdet_to_utc(C.double(tjdEt), C.int32(gregflag), &cIyear, &cImonth, &cIday, &cIhour, &cImin, &cDsec)
	set(iyear, int(cIyear))
	set(imonth, int(cImonth))
	set(iday, int(cIday))
	set(ihour, int(cIhour))
	set(imin, int(cImin))
	set(dsec, float64(cDsec))
}

// Jdut1ToUtc converts a Julian day in universal time to a UTC date.
// Each result is stored in the first element of its slice.
func Jdut1ToUtc(tjdUt float64, gregflag int, iyear, imonth, iday, ihour, imin []int, dsec []float64) {
	var cIyear, cImonth, cIday, cIhour, cImin C.int32
	var cDsec C.double
	mu.Lock()
	defer mu.Unlock()
	C.swe_jdut1_to_utc(C.double(tjdUt), C.int32(gregflag), &cIyear, &cImonth, &cIday, &cIhour, &cImin, &cDsec)
	set(iyear, int(cIyear))
	set(imonth, int(cImonth))
	set(iday, int(cIday))
	set(ihour, int(cIhour))
	set(imin, int(cImin))
	set(dsec, float64(cDsec))
}

// Deltat returns ephemeris time minus universal time at tjd (UT), in days.
func Deltat(tjd float64) float64 {
	mu.Lock()
	defer mu.Unlock()
	return float64(C.swe_deltat(C.double(tjd)))
}

// DeltatEx is Deltat for the ephemeris selected by iflag.
func DeltatEx(tjd float64, iflag int, serr []byte) float64 {
	var cSerr text
	mu.Lock()
	defer mu.Unlock()
	ret := C.swe_deltat_ex(C.double(tjd), C.int32(iflag), cSerr.ptr())
	cSerr.store(serr)
	return float64(ret)
}

// TimeEqu stores the equation of time at tjd (UT), in days, in te[0].
func TimeEqu(tjd float64, te []float64, serr []byte) int32 {
	var cTe C.double
	var cSerr text
	mu.Lock()
	defer mu.Unlock()
	ret := C.swe_time_equ(C.double(tjd), &cTe, cSerr.ptr())
	set(te, float64(cTe))
	cSerr.store(serr)
	return int32(ret)
}

// LmtToLat converts local mean time to local apparent time.
func LmtToLat(tjdLmt, geolon float64, tjdLat []float64, serr []byte) int32 {
	var cTjdLat C.double
	var cSerr text
	mu.Lock()
	defer mu.Unlock()
	ret := C.swe_lmt_to_lat(C.double(tjdLmt), C.double(geolon), &cTjdLat, cSerr.ptr())
	set(tjdLat, float64(cTjdLat))
	cSerr.store(serr)
	return int32(ret)
}

// LatToLmt converts local apparent time to local mean time.
func LatToLmt(tjdLat, geolon float64, tjdLmt []float64, serr []byte) int32 {
	var cTjdLmt C.double
	var cSerr text
	mu.Lock()
	defer mu.Unlock()
	ret := C.swe_lat_to_lmt(C.double(tjdLat), C.double(geolon), &cTjdLmt, cSerr.ptr())
	set(tjdLmt, float64(cTjdLmt))
	cSerr.store(serr)
	return int32(ret)
}

// Sidtime returns the sidereal time at Greenwich at tjdUt, in hours.
func Sidtime(tjdUt float64) float64 {
	mu.Lock()
	defer mu.Unlock()
	return float64(C.swe_sidtime(C.double(tjdUt)))
}

// Sidtime0 is Sidtime for a given obliquity and nutation in longitude, in degrees.
func Sidtime0(tjdUt, eps, nut float64) float64 {
	mu.Lock()
	defer mu.Unlock()
	return float64(C.swe_sidtime0(C.double(tjdUt), C.double(eps), C.double(nut)))
}
