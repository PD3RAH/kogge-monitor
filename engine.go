package main

import (
	"context"
	"encoding/base64"
	"log"
	"math"
	"regexp"
	"sort"
	"sync"
	"time"

	"kogge/modem"
)

const (
	// 160 s: het protocol staat bursts tot ruim 146 s toe (CHAT-N, 24 blokken)
	// en de ontvanger leest een hele burst na de kop opnieuw vanaf het begin.
	// Met 40 s viel zo'n lange burst stilletjes weg (zoals in KOGGE Chat 3.5.1).
	// Kost ongeveer 15 MB.
	ringLen = modem.FS * 160
	wfN     = 4096
	wfHop   = 1024
	wfBins  = 1024 // 0..3000 Hz
)

type LoggedQSO struct {
	UTC     string `json:"utc"`
	Call    string `json:"call"`
	Grid    string `json:"grid"`
	Sent    string `json:"sent"`
	Rcvd    string `json:"rcvd"`
	Band    string `json:"band"`
	FreqMHz string `json:"freq"`
}

type Engine struct {
	mu      sync.Mutex
	applyMu sync.Mutex // serialiseert applyConfig
	cfg     *Config
	hub     *Hub
	rig     *RigCtl

	ain  AudioIn
	aout AudioOut
	sim  *SimRadio

	ring       []float64
	total      int64
	anchorIdx  int64
	anchorTime time.Time
	decim      *modem.Decimator
	decimRate  int
	resamp     *modem.Resampler // voor bronnen die geen veelvoud van 12 kHz leveren
	// overstuurdGemeld: wanneer voor het laatst "ingang overstuurd" gemeld is
	overstuurdGemeld time.Time
	level            float64
	audioErr         string

	wfFFT  *modem.FFT
	wfWin  []float64
	wfFill int

	transmitting bool
	tuning       bool
	txStop       chan struct{}

	mon       *MonEngine
	melder    *Melder
	upd       *Updater
	swl       *SWLLog
	browserAt time.Time
	audioQ    chan audioBlok // geluid onderweg van de bron naar de verwerking
	qsoLog    []LoggedQSO
	notice    string
}

func NewEngine(cfg *Config, hub *Hub) *Engine {
	e := &Engine{
		cfg: cfg, hub: hub, rig: &RigCtl{},
		ring: make([]float64, ringLen), wfFFT: modem.NewFFT(wfN), wfWin: make([]float64, wfN),
		// ruim twee seconden geluid; genoeg om een hapering op te vangen
		audioQ: make(chan audioBlok, 256),
	}
	for i := range e.wfWin {
		e.wfWin[i] = 0.5 - 0.5*math.Cos(2*math.Pi*float64(i)/wfN)
	}
	return e
}

func (e *Engine) Start() {
	e.melder = NewMelder()
	e.swl = NewSWLLog()
	e.upd = NewUpdater(func() *Config {
		e.mu.Lock()
		defer e.mu.Unlock()
		c := *e.cfg
		return &c
	}, func(f func(*Config)) {
		e.mu.Lock()
		f(e.cfg)
		c := *e.cfg
		e.mu.Unlock()
		e.bewaar(&c)
	})
	go e.upd.Lus(context.Background())
	e.applyConfig()
	go e.audioLus()
	go e.scheduler()
	go e.wachthond()
}

// applyConfig (her)opent audio en CAT na wijzigen instellingen.
func (e *Engine) applyConfig() {
	e.mu.Lock()
	zetMeldTaal(e.cfg.Taal)
	e.mu.Unlock()
	// twee keer tegelijk opnieuw instellen (twee verzoeken vlak na elkaar)
	// zou twee geluidsbronnen naast elkaar kunnen openen
	e.applyMu.Lock()
	defer e.applyMu.Unlock()

	e.mu.Lock()
	c := *e.cfg
	if e.mon == nil {
		e.mon = NewMonEngine(e)
	}
	oud := e.ain
	e.ain = nil
	e.mu.Unlock()

	// De oude bron BUITEN het slot stoppen. Stoppen wacht tot de opnamedraad
	// klaar is, en die draad zit op dat moment vrijwel altijd in de callback
	// op ditzelfde slot te wachten. Hier vasthouden betekent dat ze op elkaar
	// wachten en het programma staat stil.
	if oud != nil {
		oud.Stop()
	}

	e.mu.Lock()
	if c.DemoMode {
		if e.sim == nil {
			e.sim = NewSimRadio()
		}
		// de demo zendt in het profiel waarop gezocht wordt
		e.sim.SetProfile(e.mon.SearchProfile())
		e.ain, e.aout = &simIn{sim: e.sim}, simOut{}
	} else {
		e.ain, e.aout = newAudioIn(), newAudioOut()
	}
	e.decim, e.resamp, e.decimRate = nil, nil, 0
	e.mu.Unlock()
	if err := e.ain.Start(c.AudioIn, e.onDeviceAudio); err != nil {
		e.setNotice("Audio: " + err.Error())
		e.mu.Lock()
		e.audioErr = err.Error()
		e.mu.Unlock()
	} else {
		e.mu.Lock()
		e.audioErr = ""
		e.mu.Unlock()
	}
	if e.mon != nil {
		e.mon.Configure(&c)
	}
	e.zetMelder(&c)
	if c.DemoMode {
		e.rig.Close()
		e.rig.mu.Lock()
		e.rig.Status, e.rig.OK, e.rig.FreqHz = "demo-modus", true, c.dialHz()
		e.rig.mu.Unlock()
		return
	}
	go func() {
		if err := e.rig.Open(c); err != nil {
			e.setNotice("Transceiver: " + err.Error())
			return
		}
		if e.rig.HasCAT() {
			if err := e.rig.SetFreq(c.dialHz()); err != nil {
				e.setNotice("CAT: " + err.Error())
			}
		}
	}()
}

func (e *Engine) setNotice(s string) {
	log.Println(s)
	e.hub.Broadcast("notice", map[string]string{"text": vertaalMelding(huidigeTaal(), s)})
}

// ------------------------------------------------------------ audio in

// feedBrowserAudio neemt audio aan die de pagina doorstuurt (gedeeld
// SDR-tabblad). Zolang die stroom loopt, heeft hij voorrang op de
// geluidskaart: anders zouden twee bronnen door elkaar lopen.
// onDeviceAudio is de weg vanaf de geluidskaart. Komt er audio uit de browser,
// dan wint die: twee bronnen tegelijk zouden elkaar overstemmen.
func (e *Engine) onDeviceAudio(x []float64, rate int) {
	if e.browserLive() {
		return
	}
	e.pushAudio(x, rate)
}

func (e *Engine) feedBrowserAudio(x []float64, rate int) {
	e.mu.Lock()
	e.browserAt = time.Now()
	e.mu.Unlock()
	e.pushAudio(x, rate)
}

// audioBlok is één blokje binnengekomen geluid onderweg naar de verwerking.
type audioBlok struct {
	x    []float64
	rate int
}

// pushAudio zet het blokje in de wachtrij en keert meteen terug.
//
// Dit is met opzet de ENIGE weg van een geluidsbron naar de engine. De
// opnamedraad mag nooit op het engine-slot gaan staan wachten: stoppen van
// de opname wacht op die draad, en wie dan het slot vasthoudt, wacht op de
// opname. Dat is precies hoe het programma eerder bevroor. Met een wachtrij
// ertussen kan die kluwen niet meer ontstaan, ongeacht wie wanneer stopt.
//
// Loopt de verwerking even achter, dan valt het oudste blokje eruit in plaats
// van dat de opname blijft hangen; een haperende decoder is beter dan een
// bevroren programma.
func (e *Engine) pushAudio(x []float64, rate int) {
	if len(x) == 0 {
		return
	}
	blok := audioBlok{x: append([]float64(nil), x...), rate: rate}
	select {
	case e.audioQ <- blok:
	default:
		select {
		case <-e.audioQ: // oudste weggooien
		default:
		}
		select {
		case e.audioQ <- blok:
		default:
		}
	}
}

// audioLus verwerkt de wachtrij. Eén draad, dus de volgorde blijft intact.
func (e *Engine) audioLus() {
	for b := range e.audioQ {
		e.onAudio(b.x, b.rate)
	}
}

// browserLive meldt of er nu audio uit de browser binnenkomt.
func (e *Engine) browserLive() bool {
	return time.Since(e.browserAt) < 3*time.Second
}

const meldOverstuurd = "De audio-ingang is overstuurd. Zet het geluid van de SDR of het opnameniveau in Windows lager."

// overstuurd: staan er in dit blokje toppen tegen de grens aan? Eén losse
// piek is een stoorpuls; pas een handvol wijst op een te hoog niveau.
func overstuurd(x []float64) bool {
	n := 0
	for _, v := range x {
		if math.Abs(v) >= 0.99 {
			n++
		}
	}
	return n >= 10
}

func (e *Engine) onAudio(x []float64, rate int) {
	e.mu.Lock()
	defer e.mu.Unlock()
	// Oversturing op de ruwe monsters beoordelen, vóór het filter
	if e.sim == nil && overstuurd(x) && time.Since(e.overstuurdGemeld) > time.Minute {
		e.overstuurdGemeld = time.Now()
		go e.setNotice(meldOverstuurd)
	}
	if rate != modem.FS {
		if e.decimRate != rate {
			e.decim, e.resamp, e.decimRate = nil, nil, rate
			if rate%modem.FS == 0 {
				e.decim = modem.NewDecimator(rate / modem.FS)
			} else {
				// Een gedeeld tabblad levert de frequentie van de geluidskaart,
				// vaak 44,1 kHz. Delen door een geheel getal verschoof dan alle
				// tonen ruim 20 %, en er kwam niets uit de decoder (26-12-2026).
				e.resamp = modem.NewResampler(rate)
			}
		}
		if e.decim != nil {
			x = e.decim.Process(x)
		} else {
			x = e.resamp.Process(x)
		}
	}
	ss := 0.0
	for _, v := range x {
		e.ring[e.total%ringLen] = v
		e.total++
		ss += v * v
	}
	if len(x) > 0 {
		rms := math.Sqrt(ss / float64(len(x)))
		e.level = 20 * math.Log10(rms+1e-9)
	}
	e.anchorIdx, e.anchorTime = e.total, time.Now()
	e.wfFill += len(x)
	for e.wfFill >= wfHop {
		e.wfFill -= wfHop
		e.waterfallLine(e.total - int64(e.wfFill))
	}
}

func (e *Engine) waterfallLine(end int64) {
	if end < wfN {
		return
	}
	in := make([]complex128, wfN)
	out := make([]complex128, wfN)
	for i := 0; i < wfN; i++ {
		in[i] = complex(e.ring[(end-wfN+int64(i))%ringLen]*e.wfWin[i], 0)
	}
	e.wfFFT.Transform(out, in)
	db := make([]float64, wfBins)
	for i := 0; i < wfBins; i++ {
		c := out[i]
		db[i] = 10 * math.Log10(real(c)*real(c)+imag(c)*imag(c)+1e-12)
	}
	s := append([]float64{}, db[70:950]...)
	sort.Float64s(s)
	med := s[len(s)/2]
	b := make([]byte, wfBins)
	for i, v := range db {
		u := (v - med + 8) * 7
		if u < 0 {
			u = 0
		} else if u > 255 {
			u = 255
		}
		b[i] = byte(u)
	}
	e.hub.Broadcast("wf", map[string]string{"b": base64.StdEncoding.EncodeToString(b)})
}

// windowAbs geeft n samples vanaf absolute sample-index from.
func (e *Engine) windowAbs(from int64, n int) []float64 {
	e.mu.Lock()
	defer e.mu.Unlock()
	if n <= 0 || n > ringLen {
		return nil
	}
	// Een begin dat al overschreven is: niet stilletjes nullen teruggeven,
	// dan zou de decoder op een half verdwenen burst rekenen.
	if from < e.total-ringLen {
		return nil
	}
	out := make([]float64, n)
	for i := 0; i < n; i++ {
		j := from + int64(i)
		if j < 0 || j >= e.total || j < e.total-ringLen {
			continue
		}
		out[i] = e.ring[j%ringLen]
	}
	return out
}

// window geeft n samples vanaf wandkloktijd t0 (nil als niet beschikbaar).
func (e *Engine) window(t0 time.Time, n int) []float64 {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.anchorTime.IsZero() {
		return nil
	}
	i0 := e.anchorIdx - int64(math.Round(e.anchorTime.Sub(t0).Seconds()*modem.FS))
	out := make([]float64, n)
	for i := 0; i < n; i++ {
		j := i0 + int64(i)
		if j < 0 || j >= e.total || j < e.total-ringLen {
			continue
		}
		out[i] = e.ring[j%ringLen]
	}
	return out
}

// ------------------------------------------------------------ planner

func (e *Engine) scheduler() {
	t := time.NewTicker(20 * time.Millisecond)
	lastState, lastPoll, lastChat := time.Time{}, time.Time{}, time.Time{}
	for now := range t.C {
		if now.Sub(lastChat) > 100*time.Millisecond {
			lastChat = now
			if e.mon != nil {
				e.mon.Poll()
			}
		}
		if now.Sub(lastPoll) > 1500*time.Millisecond {
			lastPoll = now
			if !e.cfg.DemoMode {
				go e.rig.Poll()
			}
		}
		if now.Sub(lastState) > 250*time.Millisecond {
			lastState = now
			e.hub.Broadcast("state", e.State())
		}
	}
}

var callRe = regexp.MustCompile(`^[A-Z0-9/]{3,11}$`)

// ------------------------------------------------------------ zenden

func (e *Engine) Halt() {
	e.mu.Lock()
	e.tuning = false
	if e.txStop != nil {
		close(e.txStop)
		e.txStop = nil
	}
	e.mu.Unlock()
	e.rig.PTT(false)
}

func (e *Engine) State() map[string]any {
	e.mu.Lock()
	defer e.mu.Unlock()
	now := time.Now()
	mt := e.rig.LastMeters()
	e.rig.mu.Lock()
	rigStatus, rigOK, freq := e.rig.Status, e.rig.OK, e.rig.FreqHz
	e.rig.mu.Unlock()
	if e.cfg.DemoMode {
		freq = e.cfg.dialHz()
	}
	return map[string]any{
		"utc":  now.UTC().Format("15:04:05"),
		"mode": e.cfg.Mode, "bw": 0,
		"transmitting": e.transmitting, "tuning": e.tuning,
		"txLevel": e.cfg.TxLevel, "band": e.cfg.Band, "dialHz": freq, "rigStatus": rigStatus, "rigOK": rigOK,
		"meters": mt, "browser": e.browserLive(),
		"level": e.level, "audioErr": e.audioErr, "demo": e.cfg.DemoMode, "myCall": e.cfg.MyCall, "myGrid": e.cfg.MyGrid,
		"rigModel": e.cfg.RigModel,
		"station":  e.cfg.Station, "swl": e.cfg.SWL, "postID": e.cfg.PostID(),
		"postGrid": e.cfg.PostGrid, "postDial": e.cfg.PostDial, "postBand": e.cfg.bandVan(e.cfg.PostDial),
	}
}

// gehoord: een burst met een leesbare roepnaam kwam door. Hij gaat naar het
// luisterlogboek, de statistiek en (als dat aanstaat) naar de kaart.
func (e *Engine) gehoord(call, grid string, audioHz float64, mode string, snr float64) {
	e.mu.Lock()
	c := *e.cfg
	e.mu.Unlock()
	nu := time.Now().Unix()
	dial := c.PostDial
	var freq int64
	if dial > 0 {
		freq = dial + int64(math.Round(audioHz))
	}
	r := SWLRegel{T: nu, Call: call, Grid: grid, Band: c.bandVan(dial), Freq: freq, Mode: mode,
		SNR: math.Round(snr*10) / 10, Post: c.PostID(), PostGrid: c.PostGrid}
	if e.swl != nil && e.swl.Gehoord(&r) {
		e.hub.Broadcast("swl", r)
	}
	if e.melder != nil && !c.DemoMode && !isDemoCall(call) && freq > 0 {
		e.melder.MeldGehoord(call, grid, freq, mode, snr, nu, c.PostID(), c.PostGrid)
	}
}

// zetMelder: alleen melden als de luisterpost compleet is, en nooit in de demo.
func (e *Engine) zetMelder(c *Config) {
	if e.melder == nil {
		return
	}
	e.melder.Zet(c.Melden && !c.DemoMode && c.PostID() != "" && c.PostGrid != "" && c.PostDial > 0,
		c.MeldURL, c.MeldSleutel)
}

func (e *Engine) cfgKopie() Config {
	e.mu.Lock()
	defer e.mu.Unlock()
	return *e.cfg
}
