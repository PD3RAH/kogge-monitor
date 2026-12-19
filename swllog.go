// KOGGE Monitor - meeluisteren met KOGGE Chat
// Copyright (c) 2026 Richard A. Hendriksen, PD3RAH
// Vrije software onder de MIT-licentie; zie het bestand LICENSE.

package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Het luisterlogboek (SWL-logboek) en de statistiek per station.
//
// Elk station dat met een leesbare roepnaam doorkomt, komt in het logboek:
// niet elke burst, maar één regel per station, band en luisterpost per vijf
// minuten - zo blijft het een logboek en geen opname. De statistiek telt wel
// elke burst. Beide blijven bewaard tussen twee starts; de demostations en
// wat uit een WAV-bestand komt niet.

const (
	swlRegelPer  = 5 * time.Minute
	swlMaxGeheug = 20000
)

// SWLRegel is één regel in het luisterlogboek.
type SWLRegel struct {
	T        int64   `json:"t"`
	Call     string  `json:"call"`
	Grid     string  `json:"grid,omitempty"`
	Band     string  `json:"band"`
	Freq     int64   `json:"freq"` // Hz: dial plus toon
	Mode     string  `json:"mode"`
	SNR      float64 `json:"snr"`
	Post     string  `json:"post"`
	PostGrid string  `json:"postGrid,omitempty"`
	Km       int     `json:"km,omitempty"`
}

// StationStat is wat er van één station bijgehouden wordt.
type StationStat struct {
	Call    string         `json:"call"`
	Grid    string         `json:"grid,omitempty"`
	Bursts  int            `json:"bursts"`
	Eerst   int64          `json:"eerst"`
	Laatst  int64          `json:"laatst"`
	BesteSN float64        `json:"beste"`
	SomSN   float64        `json:"som"`
	Banden  map[string]int `json:"banden"`
	Modi    map[string]int `json:"modi"`
	MaxKm   int            `json:"maxKm,omitempty"`
	demo    bool
}

type SWLLog struct {
	mu      sync.Mutex
	regels  []SWLRegel
	laatst  map[string]int64 // call|band|post -> tijdstip laatste regel
	stats   map[string]*StationStat
	vuil    bool
	pad     string // csv in Documenten
	statPad string
}

func NewSWLLog() *SWLLog {
	l := &SWLLog{laatst: map[string]int64{}, stats: map[string]*StationStat{},
		pad: filepath.Join(docDir(), "swl-logboek.jsonl"), statPad: filepath.Join(appDir(), "statistiek.json")}
	l.laad()
	go l.bewaarLus()
	return l
}

func isDemoCall(c string) bool {
	c = strings.ToUpper(c)
	return c == "PA3TEST" || strings.HasSuffix(c, "DEMO")
}

func (l *SWLLog) laad() {
	if f, err := os.Open(l.pad); err == nil {
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			var r SWLRegel
			if json.Unmarshal(sc.Bytes(), &r) == nil && r.Call != "" {
				l.regels = append(l.regels, r)
			}
		}
		f.Close()
		if len(l.regels) > swlMaxGeheug {
			l.regels = l.regels[len(l.regels)-swlMaxGeheug:]
		}
	}
	if b, err := os.ReadFile(l.statPad); err == nil {
		var lijst []*StationStat
		if json.Unmarshal(b, &lijst) == nil {
			for _, s := range lijst {
				if s.Call != "" {
					l.stats[s.Call] = s
				}
			}
		}
	}
}

func (l *SWLLog) bewaarLus() {
	for range time.Tick(30 * time.Second) {
		l.bewaarStats()
	}
}

func (l *SWLLog) bewaarStats() {
	l.mu.Lock()
	if !l.vuil {
		l.mu.Unlock()
		return
	}
	lijst := make([]*StationStat, 0, len(l.stats))
	for _, s := range l.stats {
		if !s.demo {
			lijst = append(lijst, s)
		}
	}
	// Omzetten naar JSON nog onder het slot: Gehoord past de mappen Banden en
	// Modi aan, en een gelijktijdige lezing daarvan laat het programma vallen
	// (19-12-2026). Alleen het wegschrijven gebeurt buiten het slot.
	b, err := json.Marshal(lijst)
	l.vuil = false
	l.mu.Unlock()
	if err != nil {
		return
	}
	if err := schrijfVeilig(l.statPad, b); err != nil {
		log.Printf("statistiek opslaan: %v", err)
	}
}

// Gehoord verwerkt één burst met een bekende roepnaam. Geeft terug of er
// een nieuwe regel in het logboek kwam.
func (l *SWLLog) Gehoord(r *SWLRegel) bool {
	demo := isDemoCall(r.Call)
	if r.PostGrid != "" && r.Grid != "" {
		if km, _, ok := distBearing(r.PostGrid, r.Grid); ok {
			r.Km = int(math.Round(km))
		}
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	s := l.stats[r.Call]
	if s == nil {
		s = &StationStat{Call: r.Call, Eerst: r.T, BesteSN: r.SNR, Banden: map[string]int{}, Modi: map[string]int{}, demo: demo}
		l.stats[r.Call] = s
	}
	s.Bursts++
	s.Laatst = r.T
	s.SomSN += r.SNR
	if r.SNR > s.BesteSN {
		s.BesteSN = r.SNR
	}
	if r.Grid != "" {
		s.Grid = r.Grid
	}
	if r.Band != "" {
		s.Banden[r.Band]++
	}
	s.Modi[r.Mode]++
	if r.Km > s.MaxKm {
		s.MaxKm = r.Km
	}
	if !demo {
		l.vuil = true
	}

	sleutel := r.Call + "|" + r.Band + "|" + r.Post
	if t, ok := l.laatst[sleutel]; ok && r.T-t < int64(swlRegelPer/time.Second) {
		return false
	}
	l.laatst[sleutel] = r.T
	l.regels = append(l.regels, *r)
	if len(l.regels) > swlMaxGeheug {
		l.regels = l.regels[len(l.regels)-swlMaxGeheug:]
	}
	if !demo {
		if f, err := os.OpenFile(l.pad, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644); err == nil {
			b, _ := json.Marshal(r)
			f.Write(append(b, '\n'))
			f.Close()
		}
	}
	return true
}

// Regels geeft de laatste n regels, nieuwste eerst.
func (l *SWLLog) Regels(n int) []SWLRegel {
	l.mu.Lock()
	defer l.mu.Unlock()
	if n <= 0 || n > len(l.regels) {
		n = len(l.regels)
	}
	uit := make([]SWLRegel, 0, n)
	for i := len(l.regels) - 1; i >= 0 && len(uit) < n; i-- {
		uit = append(uit, l.regels[i])
	}
	return uit
}

// Stats geeft de statistiek, het laatst gehoorde station eerst.
func (l *SWLLog) Stats() []map[string]any {
	l.mu.Lock()
	defer l.mu.Unlock()
	uit := make([]map[string]any, 0, len(l.stats))
	for _, s := range l.stats {
		gem := 0.0
		if s.Bursts > 0 {
			gem = s.SomSN / float64(s.Bursts)
		}
		uit = append(uit, map[string]any{"call": s.Call, "grid": s.Grid, "bursts": s.Bursts,
			"eerst": s.Eerst, "laatst": s.Laatst, "beste": s.BesteSN, "gem": math.Round(gem*10) / 10,
			"banden": s.Banden, "modi": s.Modi, "maxKm": s.MaxKm, "demo": s.demo})
	}
	sort.Slice(uit, func(i, j int) bool { return uit[i]["laatst"].(int64) > uit[j]["laatst"].(int64) })
	return uit
}

// WisStats zet de statistiek op nul; het logboek blijft staan.
func (l *SWLLog) WisStats() {
	l.mu.Lock()
	l.stats = map[string]*StationStat{}
	l.vuil = true
	l.mu.Unlock()
	l.bewaarStats()
}

// echteRegels: alles behalve de demostations, oudste eerst.
func (l *SWLLog) echteRegels() []SWLRegel {
	l.mu.Lock()
	defer l.mu.Unlock()
	uit := make([]SWLRegel, 0, len(l.regels))
	for _, r := range l.regels {
		if !isDemoCall(r.Call) {
			uit = append(uit, r)
		}
	}
	return uit
}

// CSV met puntkomma's, zodat Excel in Nederland hem netjes in kolommen zet.
func (l *SWLLog) CSV() []byte {
	var b strings.Builder
	b.WriteString("\ufeffdatum;utc;roepnaam;locator;band;frequentie_hz;modus;snr_db;luisterpost;post_locator;afstand_km\r\n")
	for _, r := range l.echteRegels() {
		t := time.Unix(r.T, 0).UTC()
		km := ""
		if r.Km > 0 {
			km = strconv.Itoa(r.Km)
		}
		fmt.Fprintf(&b, "%s;%s;%s;%s;%s;%d;%s;%d;%s;%s;%s\r\n", t.Format("2006-01-02"), t.Format("15:04:05"),
			r.Call, r.Grid, r.Band, r.Freq, r.Mode, int(math.Round(r.SNR)), r.Post, r.PostGrid, km)
	}
	return []byte(b.String())
}

func adifVeld(n, v string) string {
	if v == "" {
		return ""
	}
	return fmt.Sprintf("<%s:%d>%s ", n, len(v), v)
}

// ADIF volgens ADIF 3: SWL=Y, de luisterpost als STATION_CALLSIGN.
func (l *SWLLog) ADIF() []byte {
	var b strings.Builder
	b.WriteString("KOGGE Monitor - luisterlogboek (SWL)\r\n")
	b.WriteString(adifVeld("ADIF_VER", "3.1.4") + adifVeld("PROGRAMID", "KOGGE Monitor") +
		adifVeld("PROGRAMVERSION", Versie) + "<EOH>\r\n")
	for _, r := range l.echteRegels() {
		t := time.Unix(r.T, 0).UTC()
		b.WriteString(adifVeld("CALL", r.Call))
		b.WriteString(adifVeld("QSO_DATE", t.Format("20060102")))
		b.WriteString(adifVeld("TIME_ON", t.Format("150405")))
		b.WriteString(adifVeld("BAND", r.Band))
		b.WriteString(adifVeld("FREQ", strconv.FormatFloat(float64(r.Freq)/1e6, 'f', 6, 64)))
		b.WriteString(adifVeld("MODE", "MFSK"))
		b.WriteString(adifVeld("SUBMODE", "KOGGECHAT"))
		b.WriteString(adifVeld("RST_RCVD", fmt.Sprintf("%+d", int(math.Round(r.SNR)))))
		b.WriteString(adifVeld("GRIDSQUARE", r.Grid))
		b.WriteString(adifVeld("STATION_CALLSIGN", r.Post))
		b.WriteString(adifVeld("MY_GRIDSQUARE", r.PostGrid))
		if r.Km > 0 {
			b.WriteString(adifVeld("DISTANCE", strconv.Itoa(r.Km)))
		}
		b.WriteString(adifVeld("SWL", "Y"))
		b.WriteString(adifVeld("COMMENT", r.Mode))
		b.WriteString("<EOR>\r\n")
	}
	return []byte(b.String())
}
