// KOGGE Monitor - meeluisteren met KOGGE Chat
// Copyright (c) 2026 Richard A. Hendriksen, PD3RAH
// Vrije software onder de MIT-licentie; zie het bestand LICENSE.

package modem

import (
	"strings"
	"testing"
)

// KOGGE Chat 3.6 zendt tijdens een gesprek minstens elke 4,5 minuut een
// CQ-burst als identificatie, in dezelfde uitzending als de data. De monitor
// begon daarbij opnieuw en raakte het lopende bericht kwijt (26-12-2026).

// idProef speelt losse bursts af voor een monitor, zonder audio.
type idProef struct {
	t        *testing.T
	m        *Monitor
	van, aan uint32
	msgs     []string
}

func nieuweIDProef(t *testing.T) *idProef {
	p := &idProef{t: t, m: NewMonitor(), van: CallHash16("PA3TEST"), aan: CallHash16("PE1DEMO")}
	p.m.Learn("PA3TEST", "JO22")
	p.m.Learn("PE1DEMO", "JO22")
	return p
}

func (p *idProef) cq() {
	p.m.OnBurst(&ChatBurst{Hdr: ChatHdr{Type: TypeCQ, From: p.van, NData: 1, Level: ChatIDLevel}.Bits()}, ChatWide)
}

// data zendt de blokken van tot tot (niet inbegrepen) van een ronde.
func (p *idProef) data(aan uint32, ronde [][]byte, id, van, tot int, eind bool) {
	h := ChatHdr{Type: TypeData, From: p.van, To: aan, Sess: 5, Seq: van, NData: tot - van,
		RoundN: len(ronde), RoundID: id}
	if eind {
		h.Flags = FlagEnd
	}
	b := &ChatBurst{Hdr: h.Bits()}
	for _, blok := range ronde[van:tot] {
		b.Blocks = append(b.Blocks, bytesToBits(blok, ChatDataBits(0)))
		b.Got = append(b.Got, true)
	}
	if r := p.m.OnBurst(b, ChatWide); r.Msg != nil && !r.Msg.Partial {
		p.msgs = append(p.msgs, r.Msg.Text)
	}
}

// rondes verdeelt een tekstbericht over rondes van hoogstens n blokken.
func rondes(tekst string, n int) [][][]byte {
	bs := ChatDataBits(0) / 8
	rest := PakProef(tekst)
	var uit [][][]byte
	for len(rest) > 0 {
		var ronde [][]byte
		for len(rest) > 0 && len(ronde) < n {
			blok := make([]byte, bs)
			rest = rest[copy(blok, rest):]
			ronde = append(ronde, blok)
		}
		uit = append(uit, ronde)
	}
	return uit
}

func (p *idProef) verwacht(teksten ...string) {
	p.t.Helper()
	if strings.Join(p.msgs, "|") != strings.Join(teksten, "|") {
		p.t.Errorf("meegelezen %q, verwacht %q", p.msgs, teksten)
	}
}

const idTekstA = "Dit is een proefbericht met cijfers 0123456789 dat over een paar blokken gaat, 73 PA3TEST"
const idTekstB = "Een heel ander bericht met 9876543210 erin, ook over een paar blokken, groet van PA3TEST!"

func TestIdentificatieMiddenInRonde(t *testing.T) {
	p := nieuweIDProef(t)
	r := rondes(idTekstA, 16)[0]
	p.data(p.aan, r, 2, 0, 2, true)
	p.cq()
	p.data(p.aan, r, 2, 2, len(r), true)
	p.verwacht(idTekstA)
}

func TestIdentificatieTussenRondes(t *testing.T) {
	p := nieuweIDProef(t)
	rs := rondes(idTekstA, 2)
	if len(rs) < 3 {
		t.Fatalf("maar %d rondes", len(rs))
	}
	for i, r := range rs {
		p.cq()
		p.data(p.aan, r, (3+i)&3, 0, len(r), i == len(rs)-1)
	}
	p.verwacht(idTekstA)
}

// Ging de bevestiging verloren, dan komt de laatste ronde nog eens, ook na een
// identificatie. Dat is geen nieuw bericht.
func TestHerhalingNaIdentificatieNietDubbel(t *testing.T) {
	p := nieuweIDProef(t)
	r := rondes(idTekstA, 16)[0]
	p.data(p.aan, r, 0, 0, len(r), true)
	p.cq()
	p.data(p.aan, r, 0, 0, len(r), true)
	p.verwacht(idTekstA)
}

// Een echte CQ met een nieuwe proefuitzending erna: wel een nieuw bericht, ook
// met hetzelfde rondenummer en ook als het vorige maar half binnenkwam.
func TestNieuwBerichtNaCQ(t *testing.T) {
	a, b := rondes(idTekstA, 16)[0], rondes(idTekstB, 16)[0]
	p := nieuweIDProef(t)
	p.data(0, a, 1, 0, len(a), true)
	p.cq()
	p.data(0, b, 1, 0, len(b), true)
	p.verwacht(idTekstA, idTekstB)

	for _, id := range []int{1, 2, 3} {
		p = nieuweIDProef(t)
		p.data(0, a, 1, 0, 2, true)
		p.cq()
		p.data(0, b, id, 0, len(b), true)
		p.verwacht(idTekstB)
	}
	// half gesprek, daarna een oproep aan allen
	p = nieuweIDProef(t)
	rs := rondes(idTekstA, 2)
	p.data(p.aan, rs[0], 1, 0, 2, false)
	p.cq()
	p.data(0, b, 2, 0, len(b), true)
	p.verwacht(idTekstB)
}
