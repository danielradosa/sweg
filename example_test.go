package sweg_test

import (
	"bytes"
	"fmt"

	"github.com/danielradosa/sweg"
)

func Example() {
	defer sweg.Close()

	jd := sweg.Julday(2025, 1, 1, 12, sweg.SeGregCal)
	xx := make([]float64, 6)
	serr := make([]byte, sweg.AsMaxch)
	if ret := sweg.CalcUt(jd, sweg.SeSun, sweg.SeflgMoseph|sweg.SeflgSpeed, xx, serr); ret < 0 {
		fmt.Printf("error: %s\n", bytes.TrimRight(serr, "\x00"))
		return
	}
	fmt.Printf("Sun: %.4f°, moving %.4f° per day\n", xx[0], xx[3])
	// Output: Sun: 281.3234°, moving 1.0196° per day
}

func ExampleHouses() {
	jd := sweg.Julday(2025, 1, 1, 12, sweg.SeGregCal)
	cusps, ascmc := make([]float64, 13), make([]float64, 10)
	sweg.Houses(jd, 48.1486, 17.1077, 'P', cusps, ascmc)
	fmt.Printf("Ascendant %.2f°, MC %.2f°, second house %.2f°\n",
		ascmc[sweg.SeAsc], ascmc[sweg.SeMc], cusps[2])
	// Output: Ascendant 52.80°, MC 296.48°, second house 78.30°
}
