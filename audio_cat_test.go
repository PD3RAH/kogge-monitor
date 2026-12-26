// KOGGE Monitor - meeluisteren met KOGGE Chat
// Copyright (c) 2026 Richard A. Hendriksen, PD3RAH
// Vrije software onder de MIT-licentie; zie het bestand LICENSE.

package main

import (
	"fmt"
	"math"
	"testing"
	"time"

	"kogge/modem"
)

// Een gedeeld tabblad op 44,1 kHz: een toon van 1000 Hz moet 1000 Hz blijven.
// Er werd door 3 gedeeld, zodat hij op 816 Hz uitkwam (26-12-2026).
func TestToonhoogteBijElkeSamplefrequentie(t *testing.T) {
	for _, rate := range []int{12000, 44100, 48000, 96000} {
		e := NewEngine(defaultConfig(), NewHub())
		x := make([]float64, 2*rate)
		for i := range x {
			x[i] = 0.5 * math.Sin(2*math.Pi*1000*float64(i)/float64(rate))
		}
		for i := 0; i < len(x); i += 4096 {
			e.onAudio(x[i:min(i+4096, len(x))], rate)
		}
		if e.total < 23000 || e.total > 24010 {
			t.Errorf("%d Hz: %d monsters voor 2 s, verwacht ongeveer 24000", rate, e.total)
		}
		y := e.windowAbs(e.total-modem.FS, modem.FS)
		n := 0
		for i := 1; i < len(y); i++ {
			if y[i-1] < 0 && y[i] >= 0 {
				n++
			}
		}
		if n < 998 || n > 1002 {
			t.Errorf("%d Hz: toon van 1000 Hz komt binnen op %d Hz", rate, n)
		}
	}
}

func TestOverstuurd(t *testing.T) {
	x := make([]float64, 4800)
	for i := range x {
		x[i] = 0.9 * math.Sin(2*math.Pi*1000*float64(i)/48000)
	}
	x[100] = 1 // één stoorpuls
	if overstuurd(x) {
		t.Error("een goed niveau met één puls heet overstuurd")
	}
	for i := range x {
		x[i] = math.Max(-1, math.Min(1, 1.5*x[i]))
	}
	if !overstuurd(x) {
		t.Error("afgekapte toppen niet herkend")
	}
	for _, taal := range meldTalen {
		if vertaalMelding(taal, meldOverstuurd) == meldOverstuurd {
			t.Errorf("melding niet vertaald in %s", taal)
		}
	}
}

func TestUniekeNamen(t *testing.T) {
	uit := fmt.Sprint(uniekeNamen([]string{"USB Audio CODEC", "Luidsprekers", "USB Audio CODEC"}))
	if uit != "[USB Audio CODEC Luidsprekers USB Audio CODEC (2)]" {
		t.Error(uit)
	}
}

// civPoort is een Icom die op elk commando een vaste reeks frames antwoordt.
type civPoort struct {
	in       []byte
	antwoord func(cmd []byte) [][]byte
}

func (p *civPoort) Write(b []byte) (int, error) {
	for _, f := range p.antwoord(b[4 : len(b)-1]) {
		p.in = append(p.in, 0xFE, 0xFE, civCtl, 0x94)
		p.in = append(append(p.in, f...), 0xFD)
	}
	return len(b), nil
}
func (p *civPoort) Read(b []byte) (int, error) {
	n := copy(b, p.in)
	p.in = p.in[n:]
	return n, nil
}
func (p *civPoort) SetRTS(bool) error { return nil }
func (p *civPoort) SetDTR(bool) error { return nil }
func (p *civPoort) Flush()            {}
func (p *civPoort) Close() error      { return nil }

// Een laat antwoord op een eerdere vraag mag niet als antwoord op de volgende
// gelden: niet bij het lezen en niet bij het instellen van de frequentie.
func TestCIVLaatAntwoordOvergeslagen(t *testing.T) {
	laat := []byte{0x15, 0x02, 0x01, 0x20}
	r := &icomRig{addr: 0x94, p: &civPoort{antwoord: func(cmd []byte) [][]byte {
		if cmd[0] == 0x03 {
			return [][]byte{laat, append([]byte{0x03}, toBCDle(14083000, 5)...)}
		}
		return [][]byte{laat, {0xFB}}
	}}}
	if f, err := r.GetFreq(); err != nil || f != 14083000 {
		t.Errorf("frequentie %d, fout %v", f, err)
	}
	if err := r.SetFreq(14083000); err != nil {
		t.Errorf("instellen: %v", err)
	}
	// alleen een laat antwoord en geen OK: niet uitgevoerd
	r.p = &civPoort{antwoord: func([]byte) [][]byte { return [][]byte{laat} }}
	begin := time.Now()
	if err := r.SetFreq(14083000); err == nil {
		t.Error("instellen zonder OK van de set telde als gelukt")
	}
	if time.Since(begin) > 5*time.Second {
		t.Error("wachten op de set duurt te lang")
	}
}
