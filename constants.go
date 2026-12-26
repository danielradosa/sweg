package sweg

// Unit conversions.
const (
	SeAunitToKm        = 1.495978707e+08
	SeAunitToLightyear = 1.5812507409819728e-05
	SeAunitToParsec    = 4.848136811095274e-06
)

// Calendars, for the gregflag arguments.
const (
	SeJulCal  = 0
	SeGregCal = 1
)

// Bodies, for the ipl arguments.
const (
	SeEclNut           = -1
	SeSun              = 0
	SeMoon             = 1
	SeMercury          = 2
	SeVenus            = 3
	SeMars             = 4
	SeJupiter          = 5
	SeSaturn           = 6
	SeUranus           = 7
	SeNeptune          = 8
	SePluto            = 9
	SeMeanNode         = 10
	SeTrueNode         = 11
	SeMeanApog         = 12
	SeOscuApog         = 13
	SeEarth            = 14
	SeChiron           = 15
	SePholus           = 16
	SeCeres            = 17
	SePallas           = 18
	SeJuno             = 19
	SeVesta            = 20
	SeIntpApog         = 21
	SeIntpPerg         = 22
	SeNplanets         = 23
	SePlmoonOffset     = 9000
	SeAstOffset        = 10000
	SeVaruna           = 30000
	SeFictOffset       = 40
	SeFictOffset1      = 39
	SeFictMax          = 999
	SeNfictElem        = 15
	SeCometOffset      = 1000
	SeNallNatPoints    = 38
	SeCupido           = 40
	SeHades            = 41
	SeZeus             = 42
	SeKronos           = 43
	SeApollon          = 44
	SeAdmetos          = 45
	SeVulkanus         = 46
	SePoseidon         = 47
	SeIsis             = 48
	SeNibiru           = 49
	SeHarrington       = 50
	SeNeptuneLeverrier = 51
	SeNeptuneAdams     = 52
	SePlutoLowell      = 53
	SePlutoPickering   = 54
	SeVulcan           = 55
	SeWhiteMoon        = 56
	SeProserpina       = 57
	SeWaldemath        = 58
	SeFixstar          = -10
)

// Indexes into the ascmc array of the house functions.
const (
	SeAsc    = 0
	SeMc     = 1
	SeArmc   = 2
	SeVertex = 3
	SeEquasc = 4
	SeCoasc1 = 5
	SeCoasc2 = 6
	SePolasc = 7
	SeNascmc = 8
)

// Calculation flags, for the iflag arguments. Combine them with |.
const (
	SeflgJpleph       = 1
	SeflgSwieph       = 2
	SeflgMoseph       = 4
	SeflgHelctr       = 8
	SeflgTruepos      = 16
	SeflgJ2000        = 32
	SeflgNonut        = 64
	SeflgSpeed3       = 128
	SeflgSpeed        = 256
	SeflgNogdefl      = 512
	SeflgNoaberr      = 1024
	SeflgAstrometric  = 1536
	SeflgEquatorial   = 2048
	SeflgXyz          = 4096
	SeflgRadians      = 8192
	SeflgBaryctr      = 16384
	SeflgTopoctr      = 32768
	SeflgOrbelAa      = 32768
	SeflgTropical     = 0
	SeflgSidereal     = 65536
	SeflgIcrs         = 131072
	SeflgDpsideps1980 = 262144
	SeflgJplhor       = 262144
	SeflgJplhorApprox = 524288
	SeflgCenterBody   = 1048576
	SeflgTestPlmoon   = 2228280
)

// Sidereal modes, for SetSidMode. The bits combine with a mode.
const (
	SeSidbits                = 256
	SeSidbitEclT0            = 256
	SeSidbitSsyPlane         = 512
	SeSidbitUserUt           = 1024
	SeSidbitEclDate          = 2048
	SeSidbitNoPrecOffset     = 4096
	SeSidbitPrecOrig         = 8192
	SeSidmFaganBradley       = 0
	SeSidmLahiri             = 1
	SeSidmDeluce             = 2
	SeSidmRaman              = 3
	SeSidmUshashashi         = 4
	SeSidmKrishnamurti       = 5
	SeSidmDjwhalKhul         = 6
	SeSidmYukteshwar         = 7
	SeSidmJnBhasin           = 8
	SeSidmBabylKugler1       = 9
	SeSidmBabylKugler2       = 10
	SeSidmBabylKugler3       = 11
	SeSidmBabylHuber         = 12
	SeSidmBabylEtpsc         = 13
	SeSidmAldebaran15tau     = 14
	SeSidmHipparchos         = 15
	SeSidmSassanian          = 16
	SeSidmGalcent0sag        = 17
	SeSidmJ2000              = 18
	SeSidmJ1900              = 19
	SeSidmB1950              = 20
	SeSidmSuryasiddhanta     = 21
	SeSidmSuryasiddhantaMsun = 22
	SeSidmAryabhata          = 23
	SeSidmAryabhataMsun      = 24
	SeSidmSsRevati           = 25
	SeSidmSsCitra            = 26
	SeSidmTrueCitra          = 27
	SeSidmTrueRevati         = 28
	SeSidmTruePushya         = 29
	SeSidmGalcentRgilbrand   = 30
	SeSidmGalequIau1958      = 31
	SeSidmGalequTrue         = 32
	SeSidmGalequMula         = 33
	SeSidmGalalignMardyks    = 34
	SeSidmTrueMula           = 35
	SeSidmGalcentMulaWilhelm = 36
	SeSidmAryabhata522       = 37
	SeSidmBabylBritton       = 38
	SeSidmTrueSheoran        = 39
	SeSidmGalcentCochrane    = 40
	SeSidmGalequFiorenza     = 41
	SeSidmValensMoon         = 42
	SeSidmLahiri1940         = 43
	SeSidmLahiriVp285        = 44
	SeSidmKrishnamurtiVp291  = 45
	SeSidmLahiriIcrc         = 46
	SeSidmUser               = 255
	SeNsidmPredef            = 47
)

// Methods for NodAps and NodApsUt.
const (
	SeNodbitMean    = 1
	SeNodbitOscu    = 2
	SeNodbitOscuBar = 4
	SeNodbitFopoint = 256
)

// Default ephemeris and longest star name.
const (
	SeflgDefaulteph = 2
	SeMaxStname     = 256
)

// Eclipse and occultation types.
const (
	SeEclCentral          = 1
	SeEclNoncentral       = 2
	SeEclTotal            = 4
	SeEclAnnular          = 8
	SeEclPartial          = 16
	SeEclAnnularTotal     = 32
	SeEclHybrid           = 32
	SeEclPenumbral        = 64
	SeEclAlltypesSolar    = 63
	SeEclAlltypesLunar    = 84
	SeEclVisible          = 128
	SeEclMaxVisible       = 256
	SeEcl1stVisible       = 512
	SeEclPartbegVisible   = 512
	SeEcl2ndVisible       = 1024
	SeEclTotbegVisible    = 1024
	SeEcl3rdVisible       = 2048
	SeEclTotendVisible    = 2048
	SeEcl4thVisible       = 4096
	SeEclPartendVisible   = 4096
	SeEclPenumbbegVisible = 8192
	SeEclPenumbendVisible = 16384
	SeEclOccBegDaylight   = 8192
	SeEclOccEndDaylight   = 16384
	SeEclOneTry           = 32768
)

// Events for RiseTrans. The bits combine with an event.
const (
	SeCalcRise           = 1
	SeCalcSet            = 2
	SeCalcMtransit       = 4
	SeCalcItransit       = 8
	SeBitDiscCenter      = 256
	SeBitDiscBottom      = 8192
	SeBitGeoctrNoEclLat  = 128
	SeBitNoRefraction    = 512
	SeBitCivilTwilight   = 1024
	SeBitNauticTwilight  = 2048
	SeBitAstroTwilight   = 4096
	SeBitFixedDiscSize   = 16384
	SeBitForceSlowMethod = 32768
	SeBitHinduRising     = 896
)

// Directions for Azalt, AzaltRev and Refrac.
const (
	SeEcl2hor   = 0
	SeEqu2hor   = 1
	SeHor2ecl   = 0
	SeHor2equ   = 1
	SeTrueToApp = 0
	SeAppToTrue = 1
)

// Ephemeris files and paths.
const (
	SeDeNumber    = 431
	SeFnameDe200  = "de200.eph"
	SeFnameDe403  = "de403.eph"
	SeFnameDe404  = "de404.eph"
	SeFnameDe405  = "de405.eph"
	SeFnameDe406  = "de406.eph"
	SeFnameDe431  = "de431.eph"
	SeFnameDft    = "de431.eph"
	SeFnameDft2   = "de406.eph"
	SeStarfileOld = "fixstars.cat"
	SeStarfile    = "sefstars.txt"
	SeAstnamfile  = "seasnam.txt"
	SeFictfile    = "seorbel.txt"
	SeEphePath    = ".:/users/ephe2/:/users/ephe/"
)

// Rounding flags for SplitDeg.
const (
	SeSplitDegRoundSec  = 1
	SeSplitDegRoundMin  = 2
	SeSplitDegRoundDeg  = 4
	SeSplitDegZodiacal  = 8
	SeSplitDegNakshatra = 1024
	SeSplitDegKeepSign  = 16
	SeSplitDegKeepDeg   = 32
)

// Events and flags for the heliacal functions.
const (
	SeHeliacalRising        = 1
	SeHeliacalSetting       = 2
	SeMorningFirst          = 1
	SeEveningLast           = 2
	SeEveningFirst          = 3
	SeMorningLast           = 4
	SeAcronychalRising      = 5
	SeAcronychalSetting     = 6
	SeCosmicalSetting       = 6
	SeHelflagLongSearch     = 128
	SeHelflagHighPrecision  = 256
	SeHelflagOpticalParams  = 512
	SeHelflagNoDetails      = 1024
	SeHelflagSearch1Period  = 2048
	SeHelflagVislimDark     = 4096
	SeHelflagVislimNomoon   = 8192
	SeHelflagVislimPhotopic = 16384
	SeHelflagVislimScotopic = 32768
	SeHelflagAv             = 65536
	SeHelflagAvkindVr       = 65536
	SeHelflagAvkindPto      = 131072
	SeHelflagAvkindMin7     = 262144
	SeHelflagAvkindMin9     = 524288
	SeHelflagAvkind         = 983040
	TjdInvalid              = 9.9999999e+07
	SePhotopicFlag          = 0
	SeScotopicFlag          = 1
	SeMixedopicFlag         = 2
)

// Tidal accelerations, for SetTidAcc.
const (
	SeTidalDe200          = -23.8946
	SeTidalDe403          = -25.58
	SeTidalDe404          = -25.58
	SeTidalDe405          = -25.826
	SeTidalDe406          = -25.826
	SeTidalDe421          = -25.85
	SeTidalDe422          = -25.85
	SeTidalDe430          = -25.82
	SeTidalDe431          = -25.8
	SeTidalDe441          = -25.936
	SeTidal26             = -26
	SeTidalStephenson2016 = -25.85
	SeTidalDefault        = -25.8
	SeTidalAutomatic      = 999999
	SeTidalMoseph         = -25.58
	SeTidalSwieph         = -25.8
	SeTidalJpleph         = -25.8
	SeDeltatAutomatic     = -1e-10
)

// Astronomical models, for SetAstroModels.
const (
	SeModelDeltat                     = 0
	SeModelPrecLongterm               = 1
	SeModelPrecShortterm              = 2
	SeModelNut                        = 3
	SeModelBias                       = 4
	SeModelJplhorMode                 = 5
	SeModelJplhoraMode                = 6
	SeModelSidt                       = 7
	NseModels                         = 8
	SemodNprec                        = 11
	SemodPrecIau1976                  = 1
	SemodPrecLaskar1986               = 2
	SemodPrecWillEpsLask              = 3
	SemodPrecWilliams1994             = 4
	SemodPrecSimon1994                = 5
	SemodPrecIau2000                  = 6
	SemodPrecBretagnon2003            = 7
	SemodPrecIau2006                  = 8
	SemodPrecVondrak2011              = 9
	SemodPrecOwen1990                 = 10
	SemodPrecNewcomb                  = 11
	SemodPrecDefault                  = 9
	SemodPrecDefaultShort             = 9
	SemodNnut                         = 5
	SemodNutIau1980                   = 1
	SemodNutIauCorr1987               = 2
	SemodNutIau2000a                  = 3
	SemodNutIau2000b                  = 4
	SemodNutWoolard                   = 5
	SemodNutDefault                   = 4
	SemodNsidt                        = 4
	SemodSidtIau1976                  = 1
	SemodSidtIau2006                  = 2
	SemodSidtIersConv2010             = 3
	SemodSidtLongterm                 = 4
	SemodSidtDefault                  = 4
	SemodNbias                        = 3
	SemodBiasNone                     = 1
	SemodBiasIau2000                  = 2
	SemodBiasIau2006                  = 3
	SemodBiasDefault                  = 3
	SemodNjplhor                      = 2
	SemodJplhorLongAgreement          = 1
	SemodJplhorDefault                = 1
	SemodNjplhora                     = 3
	SemodJplhora1                     = 1
	SemodJplhora2                     = 2
	SemodJplhora3                     = 3
	SemodJplhoraDefault               = 3
	SemodNdeltat                      = 5
	SemodDeltatStephensonMorrison1984 = 1
	SemodDeltatStephenson1997         = 2
	SemodDeltatStephensonMorrison2004 = 3
	SemodDeltatEspenakMeeus2006       = 4
	SemodDeltatStephensonEtc2016      = 5
	SemodDeltatDefault                = 5
)

// Return codes.
const (
	Ok  = 0
	Err = -1
)

// Size of the serr buffers.
const (
	AsMaxch = 256
)

// Angle conversions. Deg to Deg360 are in centiseconds of arc.
const (
	Radtodeg = 57.29577951308232
	Degtorad = 0.017453292519943295
	Deg      = 360000
	Deg730   = 2700000
	Deg15    = 5400000
	Deg24    = 8640000
	Deg30    = 10800000
	Deg60    = 21600000
	Deg90    = 32400000
	Deg120   = 43200000
	Deg150   = 54000000
	Deg180   = 64800000
	Deg270   = 97200000
	Deg360   = 129600000
	Cstorad  = 4.84813681109536e-08
	Radtocs  = 2.0626480624709636e+07
	Cs2deg   = 2.777777777777778e-06
)

// Version of the bundled Swiss Ephemeris.
const (
	SeVersion = "2.10.03"
)

// Epochs as Julian days.
const (
	J2000 = 2.451545e+06
	B1950 = 2.43328242345905e+06
	J1900 = 2.41502e+06
	B1850 = 2.396758203581e+06
)

// Body names.
const (
	SeNameSun              = "Sun"
	SeNameMoon             = "Moon"
	SeNameMercury          = "Mercury"
	SeNameVenus            = "Venus"
	SeNameMars             = "Mars"
	SeNameJupiter          = "Jupiter"
	SeNameSaturn           = "Saturn"
	SeNameUranus           = "Uranus"
	SeNameNeptune          = "Neptune"
	SeNamePluto            = "Pluto"
	SeNameMeanNode         = "mean Node"
	SeNameTrueNode         = "true Node"
	SeNameMeanApog         = "mean Apogee"
	SeNameOscuApog         = "osc. Apogee"
	SeNameIntpApog         = "intp. Apogee"
	SeNameIntpPerg         = "intp. Perigee"
	SeNameEarth            = "Earth"
	SeNameCeres            = "Ceres"
	SeNamePallas           = "Pallas"
	SeNameJuno             = "Juno"
	SeNameVesta            = "Vesta"
	SeNameChiron           = "Chiron"
	SeNamePholus           = "Pholus"
	SeNameCupido           = "Cupido"
	SeNameHades            = "Hades"
	SeNameZeus             = "Zeus"
	SeNameKronos           = "Kronos"
	SeNameApollon          = "Apollon"
	SeNameAdmetos          = "Admetos"
	SeNameVulkanus         = "Vulkanus"
	SeNamePoseidon         = "Poseidon"
	SeNameIsis             = "Isis"
	SeNameNibiru           = "Nibiru"
	SeNameHarrington       = "Harrington"
	SeNameNeptuneLeverrier = "Leverrier"
	SeNameNeptuneAdams     = "Adams"
	SeNamePlutoLowell      = "Lowell"
	SeNamePlutoPickering   = "Pickering"
	SeNameVulcan           = "Vulcan"
	SeNameWhiteMoon        = "White Moon"
)

// Julian day limits of the ephemerides.
const (
	ChironStart    = 1.9676015e+06
	ChironEnd      = 3.4194375e+06
	PholusStart    = 640648.5
	PholusEnd      = 4.3906175e+06
	MoshplephStart = 625000.5
	MoshplephEnd   = 2.8180005e+06
	MoshluephStart = 625000.5
	MoshluephEnd   = 2.8180005e+06
	MoshndephStart = -3.1000155e+06
	MoshndephEnd   = 8.0000165e+06
	JplDe431Start  = -3.0272155e+06
	JplDe431End    = 7.9301925e+06
)
