// KOGGE Monitor - meeluisteren met KOGGE Chat
// Copyright (c) 2026 Richard A. Hendriksen, PD3RAH
// Vrije software onder de MIT-licentie; zie het bestand LICENSE.

package main

import (
	"strings"
	"testing"

	"kogge/modem"
)

// Teksten met een getal eraan vast, en woorden die uit de kern komen, bleven op
// het scherm Nederlands: "piek -24" en "allen" (26-12-2026).
func TestSamengesteldeTekstenVertaald(t *testing.T) {
	lees := func(naam string) string {
		b, err := uiFS.ReadFile("ui/" + naam)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	js, talen := lees("app.js"), lees("talen.js")
	for _, s := range []string{"piek {0}", modem.NewMonitor().Call(0), "merk {0}", "laatst {0}", "foto {0}", "nog bezig…"} {
		if n := strings.Count(talen, `"`+s+`": "`); n != len(meldTalen) {
			t.Errorf("%q staat in %d van de %d talen", s, n, len(meldTalen))
		}
		if !strings.Contains(js, `T("`+s+`"`) && !strings.Contains(js, `Tf("`+s+`"`) {
			t.Errorf("%q wordt op het scherm niet vertaald", s)
		}
	}
}
