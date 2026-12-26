package sweg

import (
	"bytes"
	"math"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
)

const j2000 = 2451545.0

func near(t *testing.T, what string, got, want, tolerance float64) {
	t.Helper()
	if math.IsNaN(got) || math.Abs(got-want) > tolerance {
		t.Errorf("%s = %v, want %v", what, got, want)
	}
}

func TestVersion(t *testing.T) {
	if got := Version(); got != SeVersion {
		t.Errorf("Version() = %q, but SeVersion = %q", got, SeVersion)
	}
}

func TestCalc(t *testing.T) {
	xx, serr := make([]float64, 6), make([]byte, AsMaxch)
	if ret := Calc(j2000, SeSun, SeflgMoseph|SeflgSpeed, xx, serr); ret < 0 {
		t.Fatalf("Calc: %s", cString(serr))
	}
	near(t, "longitude", xx[0], 280.3689, 1e-3)
	near(t, "latitude", xx[1], 0.0002, 1e-3)
	near(t, "distance", xx[2], 0.98333, 1e-4)
	near(t, "speed", xx[3], 1.0194, 1e-3)
}

func TestCalcError(t *testing.T) {
	serr := make([]byte, AsMaxch)
	if ret := Calc(j2000, 99999999, SeflgMoseph, make([]float64, 6), serr); ret != Err {
		t.Errorf("Calc of an unknown body = %d, want %d", ret, Err)
	}
	if len(cString(serr)) == 0 {
		t.Error("serr is empty after an error")
	}
	Calc(j2000, SeSun, SeflgMoseph, make([]float64, 6), serr)
	if !bytes.Equal(serr, make([]byte, AsMaxch)) {
		t.Errorf("serr = %q after a success, want it cleared", cString(serr))
	}
}

func TestCrossings(t *testing.T) {
	start := Julday(2025, 1, 1, 0, SeGregCal)
	equinox := Julday(2025, 3, 20, 9+1.5/60, SeGregCal)
	near(t, "SolcrossUt", SolcrossUt(0, start, SeflgMoseph, nil), equinox, 1.0/1440)
	near(t, "Solcross", Solcross(0, start, SeflgMoseph, nil), equinox+Deltat(equinox), 1.0/1440)

	xx := make([]float64, 6)
	for name, cross := range map[string]struct {
		next func(float64, float64, int, []byte) float64
		calc func(float64, int, int, []float64, []byte) int32
	}{"Mooncross": {Mooncross, Calc}, "MooncrossUt": {MooncrossUt, CalcUt}} {
		jd := cross.next(123, start, SeflgMoseph, nil)
		cross.calc(jd, SeMoon, SeflgMoseph, xx, nil)
		near(t, name, xx[0], 123, 1e-5)
	}

	lon, lat := []float64{0}, []float64{1}
	jd := MooncrossNode(start, SeflgMoseph, lon, lat, nil)
	Calc(jd, SeMoon, SeflgMoseph, xx, nil)
	near(t, "MooncrossNode latitude", xx[1], 0, 1e-5)
	near(t, "MooncrossNode longitude", xx[0], lon[0], 1e-5)
	near(t, "MooncrossNodeUt", MooncrossNodeUt(start, SeflgMoseph, lon, lat, nil), jd-Deltat(jd), 1e-3)

	at := []float64{0}
	if ret := HelioCross(SeMars, 90, start, SeflgMoseph, 1, at, nil); ret < 0 || at[0] <= start {
		t.Errorf("HelioCross = %d, %v", ret, at)
	}
	Calc(at[0], SeMars, SeflgMoseph|SeflgHelctr, xx, nil)
	near(t, "HelioCross", xx[0], 90, 1e-3)
	if ret := HelioCrossUt(SeMars, 90, start, SeflgMoseph, -1, at, nil); ret < 0 || at[0] >= start {
		t.Errorf("HelioCrossUt backward = %d, %v", ret, at)
	}
}

// The date functions write C ints, which are narrower than the elements of an []int.
func TestDateResults(t *testing.T) {
	year, month, day, hour, minute := []int{-1}, []int{-1}, []int{-1}, []int{-1}, []int{-1}
	f := []float64{0}
	check := func(what string, got []int, want ...int) {
		t.Helper()
		if !slices.Equal(got, want) {
			t.Errorf("%s = %v, want %v", what, got, want)
		}
	}

	Revjul(j2000, SeGregCal, year, month, day, f)
	check("Revjul(J2000)", []int{year[0], month[0], day[0]}, 2000, 1, 1)
	near(t, "Revjul hour", f[0], 12, 1e-9)

	Revjul(Julday(-1975, 11, 8, 6, SeJulCal), SeJulCal, year, month, day, f)
	check("Revjul(1976 BCE)", []int{year[0], month[0], day[0]}, -1975, 11, 8)

	UtcTimeZone(-10, 1, 1, 0, 30, 0, 2, year, month, day, hour, minute, f)
	check("UtcTimeZone(11 BCE)", []int{year[0], month[0], day[0], hour[0], minute[0]}, -11, 12, 31, 22, 30)

	jd := make([]float64, 2)
	UtcToJd(2016, 12, 31, 23, 59, 60.5, SeGregCal, jd, nil)
	JdetToUtc(jd[0], SeGregCal, year, month, day, hour, minute, f)
	check("JdetToUtc", []int{year[0], month[0], day[0], hour[0], minute[0]}, 2016, 12, 31, 23, 59)
	near(t, "leap second", f[0], 60.5, 1e-3)

	deg, minutes, sec, sign := []int{-1}, []int{-1}, []int{-1}, []int32{0}
	SplitDeg(-10.5, 0, deg, minutes, sec, f, sign)
	check("SplitDeg", []int{deg[0], minutes[0], sec[0], int(sign[0])}, 10, 30, 0, -1)
}

// Slices that are too short must never let C write or read behind them.
func TestShortSlices(t *testing.T) {
	const guard = 12345.678
	backing := slices.Repeat([]float64{guard}, 64)
	untouched := func(what string, n int) {
		t.Helper()
		for i, v := range backing[n:] {
			if v != guard {
				t.Fatalf("%s wrote to element %d behind a slice of %d", what, i, n)
			}
		}
		if n > 0 && backing[0] == guard {
			t.Errorf("%s left the slice empty", what)
		}
		backing[0], backing[1], backing[2] = guard, guard, guard
	}

	Calc(j2000, SeSun, SeflgMoseph, backing[:3], nil)
	untouched("Calc", 3)
	Calc(j2000, SeSun, SeflgMoseph, nil, nil)
	Houses(j2000, 48, 17, 'P', nil, backing[:2])
	untouched("Houses", 2)
	SolEclipseWhenGlob(j2000, SeflgMoseph, 0, backing[:1], 0, nil)
	untouched("SolEclipseWhenGlob", 1)
	Revjul(j2000, SeGregCal, nil, nil, nil, nil)

	// A body on the ecliptic: the missing latitude counts as 0.
	want := HousePos(100, 48, 23.4, 'P', []float64{200, 0}, nil)
	if got := HousePos(100, 48, 23.4, 'P', []float64{200, 55}[:1], nil); got != want {
		t.Errorf("HousePos without latitude = %v, want %v", got, want)
	}

	serr := []byte("abcdefgh")
	Calc(j2000, 99999999, SeflgMoseph, nil, serr[:4])
	if serr[3] != 0 || string(serr[4:]) != "efgh" {
		t.Errorf("serr = %q", serr)
	}
}

func TestLunEclipseHowWithoutPlace(t *testing.T) {
	tret := make([]float64, 10)
	LunEclipseWhen(j2000, SeflgMoseph, SeEclTotal, tret, 0, nil)
	xx := make([]float64, 6)
	CalcUt(tret[0], SeSun, SeflgMoseph|SeflgEquatorial, xx, nil)
	// The Moon is below the horizon where the Sun is in the zenith.
	noon := []float64{Difdeg2n(xx[0], Sidtime(tret[0])*15), xx[1], 0}
	if ret := LunEclipseHow(tret[0], SeflgMoseph, noon, nil, nil); ret != 0 {
		t.Errorf("LunEclipseHow on the day side = %d, want 0", ret)
	}
	if ret := LunEclipseHow(tret[0], SeflgMoseph, nil, nil, nil); ret&SeEclTotal == 0 {
		t.Errorf("LunEclipseHow without a place = %d, want a total eclipse", ret)
	}
}

func TestStars(t *testing.T) {
	t.Cleanup(Close)
	// Neither the path nor the names end in a zero byte.
	SetEphePath([]byte("testdata/nonsense")[:len("testdata")])

	xx, serr := make([]float64, 6), make([]byte, AsMaxch)
	for name, fixstar := range map[string]func([]byte, float64, int, []float64, []byte) int32{
		"Fixstar": Fixstar, "Fixstar2": Fixstar2,
	} {
		star := append([]byte("Aldebaran"), "garbage"...)[:len("Aldebaran")]
		if ret := fixstar(star, j2000, SeflgMoseph, xx, serr); ret < 0 {
			t.Fatalf("%s: %s", name, cString(serr))
		}
		near(t, name, xx[0], 69.789, 1e-2)
		if string(star) != "Aldebaran" {
			t.Errorf("%s changed the name to %q", name, star)
		}

		star = make([]byte, 40)
		copy(star, ",alTau")
		fixstar(star, j2000, SeflgMoseph, xx, serr)
		if got := string(cString(star)); got != "Aldebaran,alTau" {
			t.Errorf("%s wrote back %q", name, got)
		}

		if ret := fixstar(bytes.Repeat([]byte("x"), 5000), j2000, SeflgMoseph, xx, serr); ret != Err {
			t.Errorf("%s of a 5000 byte name = %d, want %d", name, ret, Err)
		}
	}
}

func TestSetAstroModel(t *testing.T) {
	t.Cleanup(Close)
	models := func() string {
		sdet := make([]byte, 2000)
		if err := GetAstroModels(nil, sdet, 0); err != nil {
			t.Error(err)
		}
		_, amod, _ := strings.Cut(string(cString(sdet)), "-amod")
		amod, _, _ = strings.Cut(amod, " ")
		return amod
	}
	if got := models(); got != "0,0,0,0,0,0,0,0," {
		t.Fatalf("default models = %s", got)
	}
	before := Sidtime(2415020.5)

	if err := SetAstroModel("NUT", SemodNutIau1980); err != nil {
		t.Error(err)
	}
	if err := SetAstroModel("SIDT", SemodSidtIau1976); err != nil {
		t.Error(err)
	}
	if got := models(); got != "0,0,0,1,0,0,0,1," {
		t.Errorf("models = %s, want only nutation and sidereal time changed", got)
	}
	if Sidtime(2415020.5) == before {
		t.Error("the sidereal time model has no effect")
	}

	for _, bad := range []struct {
		kind  string
		model int32
	}{{"nut", 1}, {"NUT", 6}, {"SIDT", 5}, {"SIDT", -1}} {
		if err := SetAstroModel(bad.kind, bad.model); err == nil {
			t.Errorf("SetAstroModel(%q, %d) succeeded", bad.kind, bad.model)
		}
	}
	for samod, want := range map[string]string{
		"0,0,0,5,0,0,0,2": "0,0,0,5,0,0,0,2,",
		"SE1.00":          "1,3,1,1,1,0,0,1,",
		"":                "0,0,0,0,0,0,0,0,",
	} {
		if err := SetAstroModels([]byte(samod), 0); err != nil {
			t.Error(err)
		}
		if got := models(); got != want {
			t.Errorf("models after %q = %s, want %s", samod, got, want)
		}
	}
	for _, samod := range []string{"NUT:IAU_2000B", "0,0,0,99", "0,-1", "0,0,0,0,0,0,0,0,0", "1,,2"} {
		if SetAstroModels([]byte(samod), 0) == nil || GetAstroModels([]byte(samod), nil, 0) == nil {
			t.Errorf("models %q were accepted", samod)
		}
	}
}

// The library itself crashes on these.
func TestHeliacalUtBadInput(t *testing.T) {
	t.Cleanup(Close)
	place := []float64{17, 48, 134}
	dret, serr := make([]float64, 50), make([]byte, AsMaxch)
	for _, tt := range []struct {
		object string
		event  int
		want   string
	}{
		{"433", 1, "asteroids"}, {" +7", 1, "asteroids"}, {"-4294967295", 1, "asteroids"},
		{"venus", 0, "event type"}, {"venus", 7, "event type"}, {"venus", -9999999, "event type"},
	} {
		clear(serr)
		if ret := HeliacalUt(j2000, place, nil, nil, []byte(tt.object), tt.event, SeflgMoseph, dret, serr); ret != Err || !strings.Contains(string(serr), tt.want) {
			t.Errorf("HeliacalUt(%q, %d) = %d, %q", tt.object, tt.event, ret, cString(serr))
		}
	}
	// The arcus visionis method wrote past a buffer on the C stack.
	if ret := HeliacalUt(j2000, place, nil, nil, []byte("venus"), SeHeliacalRising, SeflgMoseph|SeHelflagAvkindPto, dret, serr); ret < 0 {
		t.Errorf("HeliacalUt with arcus visionis: %s", cString(serr))
	}
	near(t, "arcus visionis date", dret[0], 2452002.65, 1)
}

// The library crashes or never returns on these.
func TestAbsurdDates(t *testing.T) {
	for _, jd := range []float64{math.NaN(), math.Inf(1), math.Inf(-1), 1e300, -1e300, 1e9} {
		for name, ret := range map[string]int32{
			"Calc":              Calc(jd, SeMoon, SeflgMoseph, nil, nil),
			"HelioCross":        HelioCross(SeMars, 0, jd, SeflgMoseph, 1, nil, nil),
			"LunOccultWhenGlob": LunOccultWhenGlob(jd, SeVenus, nil, SeflgMoseph, 0, nil, 0, nil),
		} {
			if ret != Err {
				t.Errorf("%s(%v) = %d, want %d", name, jd, ret, Err)
			}
		}
		for name, got := range map[string]float64{
			"Solcross":      Solcross(0, jd, SeflgMoseph, nil),
			"Mooncross":     Mooncross(0, jd, SeflgMoseph, nil),
			"MooncrossNode": MooncrossNode(jd, SeflgMoseph, nil, nil, nil),
		} {
			if !math.IsInf(got, -1) {
				t.Errorf("%s(%v) = %v, want an error", name, jd, got)
			}
		}
	}
	t.Cleanup(func() { SetDeltaTUserdef(SeDeltatAutomatic) })
	SetDeltaTUserdef(1e300)
	if ret := CalcUt(j2000, SeMoon, SeflgMoseph, nil, nil); ret != Err {
		t.Errorf("CalcUt with an absurd Delta T = %d, want %d", ret, Err)
	}
	SetDeltaTUserdef(SeDeltatAutomatic)

	serr := make([]byte, AsMaxch)
	for name, cross := range map[string]func(float64, float64, int, []byte) float64{"Solcross": Solcross, "SolcrossUt": SolcrossUt} {
		clear(serr)
		if got := cross(90, j2000, SeflgMoseph|SeflgHelctr, serr); !math.IsInf(got, -1) || serr[0] == 0 {
			t.Errorf("heliocentric %s = %v, %q", name, got, cString(serr))
		}
	}
	near(t, "Solcross by more than a turn", Solcross(360e6+90, j2000, SeflgMoseph, nil), Solcross(90, j2000, SeflgMoseph, nil), 1e-5)
	if got := Solcross(math.NaN(), j2000, SeflgMoseph, serr); !math.IsInf(got, -1) || serr[0] == 0 {
		t.Errorf("Solcross to NaN = %v, %q", got, cString(serr))
	}
}

func TestSettings(t *testing.T) {
	t.Cleanup(Close)
	SetTidAcc(-20)
	near(t, "GetTidAcc", GetTidAcc(), -20, 0)

	automatic := Deltat(j2000)
	SetDeltaTUserdef(0.5)
	near(t, "user defined Deltat", Deltat(j2000), 0.5, 0)
	SetDeltaTUserdef(SeDeltatAutomatic)
	near(t, "Deltat", Deltat(j2000), automatic, 0)

	// From a mountain the horizon lies lower, by an angle that depends on the lapse rate.
	sunrise := func() float64 {
		tret := []float64{0}
		RiseTransTrueHor(j2000, SeSun, nil, SeflgMoseph, SeCalcRise, []float64{17, 48, 3000}, 1013, 15, -100, tret, nil)
		return tret[0]
	}
	before := sunrise()
	SetLapseRate(0.02)
	if sunrise() == before {
		t.Error("SetLapseRate has no effect")
	}
	SetLapseRate(0.0065)

	xx, want := make([]float64, 6), make([]float64, 6)
	Calc(j2000+0.3, SeEclNut, SeflgMoseph, want, nil)
	SetInterpolateNut(1)
	Calc(j2000+0.1, SeEclNut, SeflgMoseph, xx, nil)
	Calc(j2000+0.3, SeEclNut, SeflgMoseph, xx, nil)
	SetInterpolateNut(0)
	near(t, "interpolated nutation", xx[2], want[2], 1e-6)
}

// Without TLSOFF this fails on Linux: each thread has settings of its own there.
func TestSettingsReachAllThreads(t *testing.T) {
	t.Cleanup(Close)
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	SetSidMode(SeSidmLahiri, 0, 0)
	want := GetAyanamsaUt(j2000)
	near(t, "Lahiri ayanamsa", want, 23.853, 1e-2)

	// The test goroutine keeps its thread, so this one must run on another.
	got := make(chan float64)
	go func() { got <- GetAyanamsaUt(j2000) }()
	if got := <-got; got != want {
		t.Errorf("ayanamsa on another thread = %v, want %v", got, want)
	}
}

func TestConcurrentUse(t *testing.T) {
	want := make([]float64, 6)
	Calc(j2000, SeMars, SeflgMoseph|SeflgSpeed, want, nil)
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			got := make([]float64, 6)
			for i := range 200 {
				Calc(j2000+float64(i), SeVenus, SeflgMoseph, got, nil)
				Calc(j2000, SeMars, SeflgMoseph|SeflgSpeed, got, nil)
				if !slices.Equal(got, want) {
					t.Errorf("Calc = %v, want %v", got, want)
					return
				}
			}
		})
	}
	wg.Wait()
}

func TestStrings(t *testing.T) {
	for _, tt := range []struct{ what, got, want string }{
		{"GetPlanetName", GetPlanetName(SeMars), "Mars"},
		{"HouseName", HouseName('P'), "Placidus"},
		{"GetAyanamsaName", GetAyanamsaName(SeSidmLahiri), "Lahiri"},
		{"GetAyanamsaName(-1)", GetAyanamsaName(-1), ""},
		{"GetAyanamsaName(9999)", GetAyanamsaName(200), ""},
		{"GetCurrentFileData", GetCurrentFileData(-1, nil, nil, nil), ""},
		{"Cs2timestr", Cs2timestr(12*Deg+34*6000+5600, ':', false), "12:34:56"},
		{"Cs2lonlatstr", Cs2lonlatstr(-17*Deg, 'E', 'W'), "17W00"},
		{"Cs2degstr", Cs2degstr(12*Deg + 34*6000 + 5600), "12°34'56"},
	} {
		if strings.TrimSpace(tt.got) != tt.want {
			t.Errorf("%s = %q, want %q", tt.what, tt.got, tt.want)
		}
	}
	if GetLibraryPath() == "" {
		t.Error("GetLibraryPath is empty")
	}
}

func TestCalcDoesNotAllocate(t *testing.T) {
	var xx [6]float64
	var serr [AsMaxch]byte
	if n := testing.AllocsPerRun(100, func() { Calc(j2000, SeSun, SeflgMoseph, xx[:], serr[:]) }); n != 0 {
		t.Errorf("Calc allocates %v times", n)
	}
}
