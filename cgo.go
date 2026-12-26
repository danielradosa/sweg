package sweg

/*
// Without TLSOFF the library keeps its state per thread, and a goroutine that moves to
// another thread loses its settings.
#cgo CFLAGS: -DTLSOFF
#cgo !windows LDFLAGS: -lm
#cgo linux LDFLAGS: -ldl

// These functions neither keep the pointers they get nor call back into Go, so Go may
// leave the buffers on the stack. cgo needs both directives for that.
#cgo noescape swe_calc
#cgo nocallback swe_calc
#cgo noescape swe_calc_ut
#cgo nocallback swe_calc_ut
#cgo noescape swe_calc_pctr
#cgo nocallback swe_calc_pctr
#cgo noescape swe_solcross
#cgo nocallback swe_solcross
#cgo noescape swe_solcross_ut
#cgo nocallback swe_solcross_ut
#cgo noescape swe_mooncross
#cgo nocallback swe_mooncross
#cgo noescape swe_mooncross_ut
#cgo nocallback swe_mooncross_ut
#cgo noescape swe_mooncross_node
#cgo nocallback swe_mooncross_node
#cgo noescape swe_mooncross_node_ut
#cgo nocallback swe_mooncross_node_ut
#cgo noescape swe_helio_cross
#cgo nocallback swe_helio_cross
#cgo noescape swe_helio_cross_ut
#cgo nocallback swe_helio_cross_ut
#cgo noescape swe_pheno
#cgo nocallback swe_pheno
#cgo noescape swe_pheno_ut
#cgo nocallback swe_pheno_ut
#cgo noescape swe_nod_aps
#cgo nocallback swe_nod_aps
#cgo noescape swe_nod_aps_ut
#cgo nocallback swe_nod_aps_ut
#cgo noescape swe_get_orbital_elements
#cgo nocallback swe_get_orbital_elements
#cgo noescape swe_orbit_max_min_true_distance
#cgo nocallback swe_orbit_max_min_true_distance
#cgo noescape swe_fixstar
#cgo nocallback swe_fixstar
#cgo noescape swe_fixstar_ut
#cgo nocallback swe_fixstar_ut
#cgo noescape swe_fixstar_mag
#cgo nocallback swe_fixstar_mag
#cgo noescape swe_fixstar2
#cgo nocallback swe_fixstar2
#cgo noescape swe_fixstar2_ut
#cgo nocallback swe_fixstar2_ut
#cgo noescape swe_fixstar2_mag
#cgo nocallback swe_fixstar2_mag
#cgo noescape swe_houses
#cgo nocallback swe_houses
#cgo noescape swe_houses_ex
#cgo nocallback swe_houses_ex
#cgo noescape swe_houses_ex2
#cgo nocallback swe_houses_ex2
#cgo noescape swe_houses_armc
#cgo nocallback swe_houses_armc
#cgo noescape swe_houses_armc_ex2
#cgo nocallback swe_houses_armc_ex2
#cgo noescape swe_house_pos
#cgo nocallback swe_house_pos
#cgo noescape swe_gauquelin_sector
#cgo nocallback swe_gauquelin_sector
#cgo noescape swe_sol_eclipse_where
#cgo nocallback swe_sol_eclipse_where
#cgo noescape swe_sol_eclipse_how
#cgo nocallback swe_sol_eclipse_how
#cgo noescape swe_sol_eclipse_when_loc
#cgo nocallback swe_sol_eclipse_when_loc
#cgo noescape swe_sol_eclipse_when_glob
#cgo nocallback swe_sol_eclipse_when_glob
#cgo noescape swe_lun_eclipse_how
#cgo nocallback swe_lun_eclipse_how
#cgo noescape swe_lun_eclipse_when
#cgo nocallback swe_lun_eclipse_when
#cgo noescape swe_lun_eclipse_when_loc
#cgo nocallback swe_lun_eclipse_when_loc
#cgo noescape swe_lun_occult_where
#cgo nocallback swe_lun_occult_where
#cgo noescape swe_lun_occult_when_loc
#cgo nocallback swe_lun_occult_when_loc
#cgo noescape swe_lun_occult_when_glob
#cgo nocallback swe_lun_occult_when_glob
#cgo noescape swe_rise_trans
#cgo nocallback swe_rise_trans
#cgo noescape swe_rise_trans_true_hor
#cgo nocallback swe_rise_trans_true_hor
#cgo noescape swe_azalt
#cgo nocallback swe_azalt
#cgo noescape swe_azalt_rev
#cgo nocallback swe_azalt_rev
#cgo noescape swe_refrac_extended
#cgo nocallback swe_refrac_extended
#cgo noescape swe_heliacal_ut
#cgo nocallback swe_heliacal_ut
#cgo noescape swe_heliacal_pheno_ut
#cgo nocallback swe_heliacal_pheno_ut
#cgo noescape swe_vis_limit_mag
#cgo nocallback swe_vis_limit_mag
#cgo noescape swe_heliacal_angle
#cgo nocallback swe_heliacal_angle
#cgo noescape swe_topo_arcus_visionis
#cgo nocallback swe_topo_arcus_visionis
#cgo noescape swe_revjul
#cgo nocallback swe_revjul
#cgo noescape swe_date_conversion
#cgo nocallback swe_date_conversion
#cgo noescape swe_utc_time_zone
#cgo nocallback swe_utc_time_zone
#cgo noescape swe_utc_to_jd
#cgo nocallback swe_utc_to_jd
#cgo noescape swe_jdet_to_utc
#cgo nocallback swe_jdet_to_utc
#cgo noescape swe_jdut1_to_utc
#cgo nocallback swe_jdut1_to_utc
#cgo noescape swe_deltat_ex
#cgo nocallback swe_deltat_ex
#cgo noescape swe_time_equ
#cgo nocallback swe_time_equ
#cgo noescape swe_lmt_to_lat
#cgo nocallback swe_lmt_to_lat
#cgo noescape swe_lat_to_lmt
#cgo nocallback swe_lat_to_lmt
#cgo noescape swe_split_deg
#cgo nocallback swe_split_deg
#cgo noescape swe_cotrans
#cgo nocallback swe_cotrans
#cgo noescape swe_cotrans_sp
#cgo nocallback swe_cotrans_sp
#cgo noescape swe_set_ephe_path
#cgo nocallback swe_set_ephe_path
#cgo noescape swe_set_jpl_file
#cgo nocallback swe_set_jpl_file
#cgo noescape swe_get_ayanamsa_ex
#cgo nocallback swe_get_ayanamsa_ex
#cgo noescape swe_get_ayanamsa_ex_ut
#cgo nocallback swe_get_ayanamsa_ex_ut
#cgo noescape swe_set_astro_models
#cgo nocallback swe_set_astro_models
#cgo noescape swe_cs2timestr
#cgo nocallback swe_cs2timestr
#cgo noescape swe_cs2lonlatstr
#cgo nocallback swe_cs2lonlatstr
#cgo noescape swe_cs2degstr
#cgo nocallback swe_cs2degstr
#cgo noescape swe_get_astro_models
#cgo nocallback swe_get_astro_models
#cgo noescape swe_get_planet_name
#cgo nocallback swe_get_planet_name
#cgo noescape swe_get_current_file_data
#cgo nocallback swe_get_current_file_data
#cgo noescape swe_version
#cgo nocallback swe_version
#cgo noescape swe_get_library_path
#cgo nocallback swe_get_library_path

#include "swephexp.h"
*/
import "C"

import (
	"bytes"
	"math"
	"sync"
	"unsafe"
)

// mu guards the global state of the C library.
var mu sync.Mutex

// maxDay is far outside every ephemeris, but the library still rejects it properly.
const maxDay = 1e9

// day converts a Julian day for C. On absurd ones such as 1e300 or NaN the library
// overflows a buffer or loops forever, so they become a day that it rejects.
func day(jd float64) C.double {
	if math.Abs(jd) < maxDay {
		return C.double(jd)
	}
	if jd < 0 {
		return -maxDay
	}
	return maxDay
}

// text is a C string buffer. It holds the longest string the library writes back, the
// two names of a fixed star.
type text [2*SeMaxStname + 1]byte

func (t *text) ptr() *C.char { return (*C.char)(unsafe.Pointer(t)) }

// load fills t with b up to its first zero byte. The library copies most strings into
// buffers of AsMaxch bytes, so longer ones are cut off.
func (t *text) load(b []byte) { copy(t[:AsMaxch-1], cString(b)) }

func (t *text) store(b []byte) { storeText(b, t[:]) }

// storeName is store for a star name. It keeps b if the name does not fit, because half
// a name would not be found when b is used again.
func (t *text) storeName(b []byte) {
	if len(cString(t[:])) < len(b) {
		t.store(b)
	}
}

// storeText copies the C string in src to dst and fills the rest of dst with zeros.
func storeText(dst, src []byte) {
	if len(dst) == 0 {
		return
	}
	n := copy(dst[:len(dst)-1], cString(src))
	clear(dst[n:])
}

// cString returns b up to its first zero byte.
func cString(b []byte) []byte {
	s, _, _ := bytes.Cut(b, []byte{0})
	return s
}

// set stores v in the first element of dst, if there is one.
func set[T any](dst []T, v T) {
	if len(dst) > 0 {
		dst[0] = v
	}
}
