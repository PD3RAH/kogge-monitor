package main

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// Elke melding en foutmelding die het programma op het scherm zet, moet in
// alle vijf andere talen te vertalen zijn.
func TestMeldingenVertaald(t *testing.T) {
	gevallen := map[string]string{
		"Transceiver: COM5 openen mislukt: time-out: geen antwoord van transceiver (in gebruik door ander programma?)": "Transceiver: opening COM5 failed: time-out: no reply from the transceiver (in use by another program?)",
		"melden mislukt: de server antwoordde met 403 Forbidden":                                                       "reporting failed: the server replied with 403 Forbidden",
		"OK:Gelukt, de server koggemode.org keurde de proefmelding goed.":                                              "OK:Done, the server koggemode.org accepted the test report.",
	}
	for nl, wil := range gevallen {
		if uit := vertaalMelding("en", nl); uit != wil {
			t.Errorf("\n nl:  %s\n uit: %s\n wil: %s", nl, uit, wil)
		}
	}
	for _, f := range meldSjablonen {
		for i, v := range f {
			if v == "" {
				t.Errorf("leeg vak %d in %q", i, f[0])
			}
			if strings.Count(v, "%s") != strings.Count(f[0], "%s") {
				t.Errorf("aantal invulplekken klopt niet in %q (%d)", f[0], i)
			}
		}
	}
	// de broncode doorzoeken: foutmeldingen, meldingen en antwoorden
	re := regexp.MustCompile(`(?s)(?:fmt\.Errorf|errors\.New|e\.setNotice|fmt\.Sprintf)\(((?:"(?:[^"\\]|\\.)*"\s*\+?\s*)+)`)
	ret := regexp.MustCompile(`return "((?:[^"\\]|\\.)*)"|"(?:msg|error|hint)": "((?:[^"\\]|\\.)*)"|res\.Hint = ((?:"(?:[^"\\]|\\.)*"\s*\+?\s*)+)`)
	stuk := regexp.MustCompile(`"((?:[^"\\]|\\.)*)"`)
	verb := regexp.MustCompile(`%[-+# 0-9.]*[vwqdsfx]`)
	negeer := regexp.MustCompile(`^(.*: |, %s afgevallen|event: .*|meeluisteren met deze uitgang lukt niet \(0x%s\)\.%s|deze Windows laat meeluisteren.*|deze uitgang is door een ander programma.*|het formaat van deze uitgang wordt niet.*|Windows weigert toegang tot dit geluidsapparaat\. Kijk bij Instellingen > |%s|0x%s|[a-z]+|.*\.go|KOGGE.*|OK:.*|.*%s kHz, %s.*|%s kanalen|.*\(kanaal %s gebruikt\)|.*afgekapt|stereo|mono|  .*|.*%s.*%s.*%s.*%s.*)$`)
	bestanden, _ := os.ReadDir(".")
	for _, b := range bestanden {
		n := b.Name()
		if !strings.HasSuffix(n, ".go") || strings.HasSuffix(n, "_test.go") || n == "taal_meldingen.go" {
			continue
		}
		src, _ := os.ReadFile(n)
		var teksten []string
		for _, m := range re.FindAllStringSubmatch(string(src), -1) {
			s := ""
			for _, x := range stuk.FindAllStringSubmatch(m[1], -1) {
				s += x[1]
			}
			teksten = append(teksten, s)
		}
		for _, m := range ret.FindAllStringSubmatch(string(src), -1) {
			s := m[1] + m[2]
			for _, x := range stuk.FindAllStringSubmatch(m[3], -1) {
				s += x[1]
			}
			teksten = append(teksten, s)
		}
		for _, s := range teksten {
			s = strings.ReplaceAll(verb.ReplaceAllString(s, "%s"), `\"`, `"`)
			if !strings.ContainsAny(s, " ") || negeer.MatchString(s) || !regexp.MustCompile(`[a-z]{3}`).MatchString(s) {
				continue
			}
			if vertaalMelding("en", strings.ReplaceAll(s, "%s", "X1")) == strings.ReplaceAll(s, "%s", "X1") {
				t.Errorf("%s: geen vertaling voor %q", n, s)
			}
		}
	}
}
