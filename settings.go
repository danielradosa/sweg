package sweg

/*
#include "swephexp.h"
#include "sweph.h"

static void sweg_set_astro_model(int slot, int model) {
	swi_init_swed_if_start();
	swed.astro_models[slot] = model;
}
*/
import "C"

import (
	"fmt"
	"strconv"
	"strings"
	"unsafe"
)

// SetEphePath sets the directory of the ephemeris files (.se1). The environment variable
// SE_EPHE_PATH overrides it. Without files the library uses its built-in Moshier
// ephemeris.
func SetEphePath(path []byte) {
	var cPath text
	cPath.load(path)
	mu.Lock()
	defer mu.Unlock()
	C.swe_set_ephe_path(cPath.ptr())
}

// SetJplFile sets the file name of the JPL ephemeris, for SeflgJpleph.
func SetJplFile(fname []byte) {
	var cFname text
	cFname.load(fname)
	mu.Lock()
	defer mu.Unlock()
	C.swe_set_jpl_file(cFname.ptr())
}

// SetTopo sets the place of the observer, for SeflgTopoctr.
func SetTopo(geolon, geolat, geoalt float64) {
	mu.Lock()
	defer mu.Unlock()
	C.swe_set_topo(C.double(geolon), C.double(geolat), C.double(geoalt))
}

// SetSidMode selects the ayanamsa for SeflgSidereal. t0 and ayanT0 are only used with
// SeSidmUser.
func SetSidMode(sidMode int, t0, ayanT0 float64) {
	mu.Lock()
	defer mu.Unlock()
	C.swe_set_sid_mode(C.int32(sidMode), C.double(t0), C.double(ayanT0))
}

// GetAyanamsaEx stores the ayanamsa at tjdEt, a Julian day in ephemeris time, in
// daya[0].
func GetAyanamsaEx(tjdEt float64, iflag int, daya []float64, serr []byte) int32 {
	var cDaya C.double
	var cSerr text
	mu.Lock()
	defer mu.Unlock()
	ret := C.swe_get_ayanamsa_ex(C.double(tjdEt), C.int32(iflag), &cDaya, cSerr.ptr())
	set(daya, float64(cDaya))
	cSerr.store(serr)
	return int32(ret)
}

// GetAyanamsaExUt is GetAyanamsaEx in universal time.
func GetAyanamsaExUt(tjdUt float64, iflag int, daya []float64, serr []byte) int32 {
	var cDaya C.double
	var cSerr text
	mu.Lock()
	defer mu.Unlock()
	ret := C.swe_get_ayanamsa_ex_ut(C.double(tjdUt), C.int32(iflag), &cDaya, cSerr.ptr())
	set(daya, float64(cDaya))
	cSerr.store(serr)
	return int32(ret)
}

// GetAyanamsa returns the ayanamsa without nutation at tjdEt. GetAyanamsaEx is more
// precise.
func GetAyanamsa(tjdEt float64) float64 {
	mu.Lock()
	defer mu.Unlock()
	return float64(C.swe_get_ayanamsa(C.double(tjdEt)))
}

// GetAyanamsaUt is GetAyanamsa in universal time.
func GetAyanamsaUt(tjdUt float64) float64 {
	mu.Lock()
	defer mu.Unlock()
	return float64(C.swe_get_ayanamsa_ut(C.double(tjdUt)))
}

// GetAyanamsaName returns the name of a sidereal mode, or "" if there is no such mode.
func GetAyanamsaName(isidmode int32) string {
	if isidmode < 0 {
		return ""
	}
	return C.GoString(C.swe_get_ayanamsa_name(C.int32(isidmode)))
}

// SetAstroModel selects the model for nutation ("NUT") or sidereal time ("SIDT") and
// leaves the other models alone. model is one of the SemodNut or SemodSidt constants, 0
// is the default. Select models before the first calculation: the library may reuse
// values it has already computed for the same date.
func SetAstroModel(modelType string, model int32) error {
	slots := map[string]struct{ index, count int32 }{
		"NUT":  {SeModelNut, SemodNnut},
		"SIDT": {SeModelSidt, SemodNsidt},
	}
	slot, ok := slots[modelType]
	if !ok {
		return fmt.Errorf("sweg: unknown model type %q", modelType)
	}
	if model < 0 || model > slot.count {
		return fmt.Errorf("sweg: %s model %d is not between 0 and %d", modelType, model, slot.count)
	}
	mu.Lock()
	defer mu.Unlock()
	C.sweg_set_astro_model(C.int(slot.index), C.int(model))
	return nil
}

// SetAstroModels selects all astronomical models at once. samod is a list of model
// numbers in the order of the SeModel constants, such as "0,0,0,4,0,0,0,0", or a version
// such as "SE2.06" whose models to use. An empty samod restores the defaults.
func SetAstroModels(samod []byte, iflag int32) error {
	if err := checkModels(string(cString(samod))); err != nil {
		return err
	}
	var cSamod text
	cSamod.load(samod)
	mu.Lock()
	defer mu.Unlock()
	C.swe_set_astro_models(cSamod.ptr(), C.int32(iflag))
	return nil
}

// checkModels returns an error for a samod that the library would ignore, or that has a
// model number it does not know and would compute garbage for.
func checkModels(samod string) error {
	if samod == "" || strings.HasPrefix(samod, "SE") {
		return nil
	}
	counts := [NseModels]int{
		SeModelDeltat:        SemodNdeltat,
		SeModelPrecLongterm:  SemodNprec,
		SeModelPrecShortterm: SemodNprec,
		SeModelNut:           SemodNnut,
		SeModelBias:          SemodNbias,
		SeModelJplhorMode:    SemodNjplhor,
		SeModelJplhoraMode:   SemodNjplhora,
		SeModelSidt:          SemodNsidt,
	}
	models := strings.Split(strings.TrimSuffix(samod, ","), ",")
	if len(models) > len(counts) {
		return fmt.Errorf("sweg: %d models in %q, want at most %d", len(models), samod, len(counts))
	}
	for i, model := range models {
		if n, err := strconv.Atoi(model); err != nil || n < 0 || n > counts[i] {
			return fmt.Errorf("sweg: model %q in %q is not a number from 0 to %d", model, samod, counts[i])
		}
	}
	return nil
}

// GetAstroModels describes the models in use in sdet, which needs about 2000 bytes. A
// samod that is not nil is first applied as by SetAstroModels, so an empty one restores
// the defaults. If samod is "+", the models stay as they are and sdet also lists all
// available ones.
func GetAstroModels(samod, sdet []byte, iflag int32) error {
	list := string(cString(samod))
	if list != "+" {
		if err := checkModels(list); err != nil {
			return err
		}
	}
	var cSamod text
	var pSamod *C.char
	if samod != nil {
		cSamod.load(samod)
		pSamod = cSamod.ptr()
	}
	cSdet := make([]byte, 16<<10)
	mu.Lock()
	defer mu.Unlock()
	C.swe_get_astro_models(pSamod, (*C.char)(unsafe.Pointer(&cSdet[0])), C.int32(iflag))
	storeText(sdet, cSdet)
	return nil
}

// SetInterpolateNut turns the interpolation of nutation on (1) or off (0). It makes many
// calculations for close dates faster.
func SetInterpolateNut(doInterpolate int32) {
	mu.Lock()
	defer mu.Unlock()
	C.swe_set_interpolate_nut(C.AS_BOOL(doInterpolate))
}

// GetTidAcc returns the tidal acceleration of the Moon in use.
func GetTidAcc() float64 {
	mu.Lock()
	defer mu.Unlock()
	return float64(C.swe_get_tid_acc())
}

// SetTidAcc sets the tidal acceleration of the Moon that Deltat uses.
func SetTidAcc(tAcc float64) {
	mu.Lock()
	defer mu.Unlock()
	C.swe_set_tid_acc(C.double(tAcc))
}

// SetDeltaTUserdef makes Deltat return dt, in days. SeDeltatAutomatic undoes it.
func SetDeltaTUserdef(dt float64) {
	mu.Lock()
	defer mu.Unlock()
	C.swe_set_delta_t_userdef(C.double(dt))
}

// GetPlanetName returns the name of body ipl.
func GetPlanetName(ipl int) string {
	var buf text
	mu.Lock()
	defer mu.Unlock()
	return C.GoString(C.swe_get_planet_name(C.int(ipl), buf.ptr()))
}

// GetCurrentFileData returns the path of the ephemeris file last used, its range in
// tfstart[0] and tfend[0] and its JPL ephemeris number in denum[0]. ifno is 0 for
// planets, 1 for the Moon, 2 for main asteroids, 3 for other asteroids and 4 for stars.
// The path is empty if no such file was used.
func GetCurrentFileData(ifno int, tfstart, tfend []float64, denum []int32) string {
	var cTfstart, cTfend C.double
	var cDenum C.int
	mu.Lock()
	defer mu.Unlock()
	path := C.GoString(C.swe_get_current_file_data(C.int(ifno), &cTfstart, &cTfend, &cDenum))
	set(tfstart, float64(cTfstart))
	set(tfend, float64(cTfend))
	set(denum, int32(cDenum))
	return path
}

// Version returns the version of the Swiss Ephemeris.
func Version() string {
	var buf text
	return C.GoString(C.swe_version(buf.ptr()))
}

// GetLibraryPath returns the path of the binary that contains the Swiss Ephemeris.
func GetLibraryPath() string {
	var buf text
	return C.GoString(C.swe_get_library_path(buf.ptr()))
}

// Close closes all files, frees the memory of the library and resets the observer, the
// sidereal mode, the tidal acceleration and the astronomical models. The ephemeris path
// stays set, and the package can be used again afterwards.
func Close() {
	mu.Lock()
	defer mu.Unlock()
	C.swe_close()
}
