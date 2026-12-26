// KOGGE Monitor - meeluisteren met KOGGE Chat
// Copyright (c) 2026 Richard A. Hendriksen, PD3RAH
// Vrije software onder de MIT-licentie; zie het bestand LICENSE.

package main

import (
	"math/rand"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"kogge/modem"
)

const gesprekHz = 1000

// gesprekMetIdentificatie maakt de audio van een heel gesprek: PA3TEST roept
// PE1DEMO op en zendt één lang bericht. In elke uitzending met data na de
// eerste gaat, zoals bij KOGGE Chat 3.6, eerst een identificatie mee: een
// CQ-burst, 0,3 s stilte, en dan de data.
func gesprekMetIdentificatie(t *testing.T, tekst string) []float64 {
	t.Helper()
	prof := modem.ChatWide
	gekregen := ""
	mk := func(call string) *modem.ChatLink {
		c := modem.DefaultChatConfig()
		c.MyCall, c.MyGrid, c.Profile = call, "JO22", prof
		c.Tune()
		l := modem.NewChatLink(c)
		l.Events = func(ev modem.ChatEvent) {
			if ev.Message != nil && !ev.Message.Partial {
				gekregen = ev.Message.Text
			}
		}
		return l
	}
	a, b := mk("PA3TEST"), mk("PE1DEMO")
	uit := make([]float64, modem.FS)
	nu := func() float64 { return float64(len(uit)) / modem.FS }
	a.Connect("PE1DEMO", "JO22", nu())
	verstuurd, metData, ids := false, 0, 0
	for nu() < 400 && gekregen == "" {
		if !verstuurd && a.State() == modem.StConnected && b.State() == modem.StConnected {
			if err := a.SendText(tekst); err != nil {
				t.Fatal(err)
			}
			a.Kick(nu())
			verstuurd = true
		}
		stil := true
		for i, l := range []*modem.ChatLink{a, b} {
			syms := l.Tick(nu(), false)
			if syms == nil {
				continue
			}
			stil = false
			sig := modem.ModulateChat(prof, syms, gesprekHz, modem.FS, 0.5)
			x := append(append(make([]float64, modem.FS/4), sig...), make([]float64, modem.FS/4)...)
			for _, c := range modem.FindBursts(x, prof, 800, 1500, 1.4, 1) {
				d := modem.DecodeBurst(x, prof, c)
				if d == nil || d.Hdr == nil {
					t.Fatal("de eigen burst is niet te decoderen")
				}
				if i == 0 && modem.ParseAnyHdr(d.Hdr).Type == modem.TypeData {
					if metData++; metData > 1 {
						id, _ := a.BeaconBurst()
						uit = append(uit, modem.ModulateChat(prof, id, gesprekHz, modem.FS, 0.5)...)
						uit = append(uit, make([]float64, 3*modem.FS/10)...)
						ids++
					}
				}
				uit = append(uit, sig...)
				if i == 0 {
					b.OnBurst(d, nu())
				} else {
					a.OnBurst(d, nu())
				}
			}
		}
		if stil {
			uit = append(uit, make([]float64, modem.FS/10)...)
		}
	}
	if gekregen != tekst || ids == 0 {
		t.Fatalf("proefgesprek mislukt: tegenstation kreeg %d van %d tekens, %d identificaties", len(gekregen), len(tekst), ids)
	}
	uit = append(uit, make([]float64, 3*modem.FS)...)
	r := rand.New(rand.NewSource(1))
	for i := range uit {
		uit[i] += r.NormFloat64() * 0.01
	}
	return uit
}

func langeTekst() string {
	r := rand.New(rand.NewSource(2))
	var sb strings.Builder
	for sb.Len() < 600 {
		sb.WriteByte("ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789 "[r.Intn(37)])
	}
	return strings.TrimSpace(sb.String())
}

func meegelezen(m *MonEngine) []string {
	var uit []string
	for _, b := range m.Msgs() {
		if s, _ := b["text"].(string); s != "" {
			uit = append(uit, s)
		}
	}
	return uit
}

func monitorProef(t *testing.T) *Engine {
	t.Helper()
	d := t.TempDir()
	t.Setenv("APPDATA", d)
	t.Setenv("XDG_CONFIG_HOME", d)
	t.Setenv("HOME", d)
	cfg := *defaultConfig()
	cfg.Profile = "CHAT-W"
	e := NewEngine(&cfg, NewHub())
	e.mon = NewMonEngine(e)
	e.melder = NewMelder()
	e.swl = NewSWLLog()
	return e
}

// Een lang bericht met een identificatie ertussen moet heel aankomen, live en
// uit een opname, en maar één keer (26-12-2026).
func TestLangBerichtMetIdentificatie(t *testing.T) {
	tekst := langeTekst()
	audio := gesprekMetIdentificatie(t, tekst)
	controleer := func(t *testing.T, e *Engine) {
		t.Helper()
		if l := meegelezen(e.mon); len(l) != 1 || l[0] != tekst {
			t.Errorf("%d bericht(en) meegelezen: %q", len(l), l)
		}
	}
	t.Run("live", func(t *testing.T) {
		e := monitorProef(t)
		for i := 0; i < len(audio); i += modem.FS {
			e.onAudio(audio[i:min(i+modem.FS, len(audio))], modem.FS)
			e.mon.lastSearch = time.Time{} // niet op de echte klok wachten
			e.mon.Poll()
		}
		controleer(t, e)
	})
	t.Run("opname", func(t *testing.T) {
		e := monitorProef(t)
		pad := filepath.Join(t.TempDir(), "gesprek.wav")
		if err := modem.WriteWav(pad, audio, modem.FS); err != nil {
			t.Fatal(err)
		}
		if _, err := e.mon.DecodeFile(pad, nil); err != nil {
			t.Fatal(err)
		}
		controleer(t, e)
	})
}
