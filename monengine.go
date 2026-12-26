package main

import (
	"errors"
	"fmt"
	"log"
	"math"
	"os"
	"sort"
	"sync"
	"time"

	"kogge/modem"
)

// MonEngine luistert passief mee. Hij zendt nooit en doet niet mee aan het
// protocol: hij zoekt doorlopend naar preambles in de audiostroom, decodeert
// wat hij vindt en stelt de berichten weer samen. Zo zie je wat een
// tegenstation van jouw uitzending zou ontvangen.
//
// Beide profielen worden tegelijk afgezocht, want de monitor weet vooraf niet
// of er breed of smal gezonden wordt. Een zoekslag over de volle band kost
// ongeveer 17 ms per seconde audio voor CHAT-W en 9 ms voor CHAT-N, dus dat
// kan rustig doorlopend.

const (
	monScanLo = 250.0
	monScanHi = 2500.0
)

var monDebug = os.Getenv("KOGGE_MONDEBUG") != ""

type monPending struct {
	prof     modem.ChatProfile
	start    int   // sample-index in de absolute telling
	headAt   int64 // wanneer de kop binnen moet zijn
	endAt    int64 // wanneer de hele burst binnen is (-1 = nog onbekend)
	freq     float64
	attempts int
	done     bool
}

// MonEntry is één regel in het meeluisterlogboek.
type MonEntry struct {
	N        int     `json:"n"`
	UTC      string  `json:"utc"`
	Profile  string  `json:"profile"`
	Freq     float64 `json:"freq"`
	SNR      float64 `json:"snr"`
	Secs     float64 `json:"secs"`
	Type     string  `json:"type"`
	From     string  `json:"from"`
	To       string  `json:"to"`
	Level    int     `json:"level"`
	Blocks   string  `json:"blocks"`
	BadBlk   int     `json:"badBlk"`
	Note     string  `json:"note"`
	Mine     bool    `json:"mine"`
	HdrOK    bool    `json:"hdrOK"`
	Progress int     `json:"progress"`
}

type MonEngine struct {
	mu  sync.Mutex
	eng *Engine
	mon *modem.Monitor

	profs      []modem.ChatProfile
	searched   map[string]int64
	pend       []*monPending
	lastSearch time.Time

	seq     int
	entries []MonEntry
	// de meegelezen berichten blijven bewaard, zodat het venster na een
	// herstart of een late verbinding niet leeg is terwijl de bursts er wel
	// staan — vooral van belang na het doorzoeken van een WAV-bestand
	msgs []map[string]any

	// tellers voor het overzicht
	nBursts, nHdrOK, nBlkOK, nBlkBad, nMsgs int
	nCand                                   int
	lastAt                                  time.Time
	noiseLvl                                float64
	uitBestand                              bool // bursts komen uit een WAV, niet uit de lucht
}

func NewMonEngine(e *Engine) *MonEngine {
	m := &MonEngine{eng: e, mon: modem.NewMonitor(), searched: map[string]int64{}}
	m.setProfiles(e.cfg.Profile)
	m.mon.Learn(e.cfg.MyCall, e.cfg.MyGrid)
	return m
}

// setProfiles bepaalt waarop gezocht wordt: breed, smal of allebei.
func (m *MonEngine) setProfiles(which string) {
	switch which {
	case "CHAT-W":
		m.profs = []modem.ChatProfile{modem.ChatWide}
	case "CHAT-M":
		m.profs = []modem.ChatProfile{modem.ChatMedium}
	case "CHAT-N":
		m.profs = []modem.ChatProfile{modem.ChatNarrow}
	default:
		m.profs = []modem.ChatProfile{modem.ChatWide, modem.ChatMedium, modem.ChatNarrow}
	}
	// kandidaten in de wachtrij die niet meer bij een gezocht profiel horen
	// weggooien; anders komt er na het omschakelen nog een regel binnen in
	// het oude profiel en lijkt de instelling niet te werken
	var keep []*monPending
	for _, p := range m.pend {
		for _, pr := range m.profs {
			if pr.Name == p.prof.Name {
				keep = append(keep, p)
				break
			}
		}
	}
	m.pend = keep
	// de demo mee laten lopen, anders zendt die breed terwijl er op smal
	// gezocht wordt en blijft het scherm leeg
	if m.eng != nil && m.eng.sim != nil && len(m.profs) > 0 {
		m.eng.sim.SetProfile(m.profs[0])
	}
}

// SearchProfile geeft het profiel waarop als eerste gezocht wordt.
func (m *MonEngine) SearchProfile() modem.ChatProfile {
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.profs) == 0 {
		return modem.ChatWide
	}
	return m.profs[0]
}

// Learn koppelt een roepnaam aan zijn hash.
func (m *MonEngine) Learn(call, grid string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.mon.Learn(call, grid)
}

// Configure neemt gewijzigde instellingen over.
func (m *MonEngine) Configure(c *Config) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.setProfiles(c.Profile)
	m.mon.Learn(c.MyCall, c.MyGrid)
	m.mon.MyCall = c.MyCall
}

// Poll wordt elke 100 ms aangeroepen door de planner.
func (m *MonEngine) Poll() {
	m.search()
	m.processPending()
}

// search zoekt in de nieuwe audio naar preambles, voor elk ingeschakeld profiel.
func (m *MonEngine) search() {
	if time.Since(m.lastSearch) < 600*time.Millisecond {
		return
	}
	m.lastSearch = time.Now()
	e := m.eng
	e.mu.Lock()
	total := e.total
	e.mu.Unlock()

	m.mu.Lock()
	profs := append([]modem.ChatProfile(nil), m.profs...)
	m.mu.Unlock()

	for _, prof := range profs {
		preLen := int64(float64(len(modem.ChatPreamble)+2) / prof.Baud() * modem.FS)
		if total < preLen {
			continue
		}
		from := m.searched[prof.Name]
		if win := int64(30 * modem.FS); total-from > win {
			from = total - win
		}
		if total-from < preLen {
			continue
		}
		x := e.windowAbs(from, int(total-from))
		if x == nil {
			continue
		}
		e.blank(x)
		cands := modem.FindBursts(x, prof, monScanLo, monScanHi, 1.4, 8)
		for _, cd := range cands {
			abs := from + int64(cd.Start)
			dup := false
			for _, p := range m.pend {
				if p.prof.Name == prof.Name && absDiff(p.start, int(abs)) < prof.NSPS*2 &&
					math.Abs(p.freq-cd.Freq) < prof.Baud() {
					dup = true
					break
				}
			}
			if dup {
				continue
			}
			head := abs + int64(float64(modem.ChatKopKlaarSymbolen())/prof.Baud()*modem.FS) + modem.FS/4
			m.pend = append(m.pend, &monPending{prof: prof, start: int(abs), headAt: head, endAt: -1, freq: cd.Freq})
			if monDebug {
				log.Printf("mon: kandidaat %s op %.0f Hz, score %.2f", prof.Name, cd.Freq, cd.Score)
			}
		}
		m.searched[prof.Name] = total - preLen
	}
}

// processPending decodeert bursts waarvan genoeg audio binnen is.
func (m *MonEngine) processPending() {
	e := m.eng
	e.mu.Lock()
	total := e.total
	e.mu.Unlock()
	var keep []*monPending
	for _, p := range m.pend {
		if p.done {
			continue
		}
		prof := p.prof
		need := p.endAt
		if need < 0 {
			need = p.headAt
		}
		if total < need {
			keep = append(keep, p)
			continue
		}
		span := int(need-int64(p.start)) + prof.NSPS
		x := e.windowAbs(int64(p.start)-int64(prof.NSPS), span+2*prof.NSPS)
		if x == nil {
			continue
		}
		e.blank(x)
		b := modem.DecodeBurst(x, prof, modem.ChatCand{Start: prof.NSPS, Freq: p.freq})
		if b == nil || b.Hdr == nil {
			p.attempts++
			if p.attempts < 2 {
				p.headAt = total + modem.FS/2
				keep = append(keep, p)
			} else {
				m.noteFailed(prof, p.freq)
			}
			continue
		}
		h := modem.ParseAnyHdr(b.Hdr)
		full := int64(float64(modem.BurstSymbols(h.NData))/prof.Baud()*modem.FS) + modem.FS/5
		if p.endAt < 0 && h.NData > 0 && total < int64(p.start)+full {
			p.endAt = int64(p.start) + full
			keep = append(keep, p)
			continue
		}
		p.done = true
		m.handle(b, prof)
	}
	m.pend = keep
}

// noteFailed telt een kandidaat die geen geldige kop opleverde. Dat is normaal:
// de preamblezoeker reageert ook op ruis, en de CRC van het kopblok gooit die
// er weer uit. Alleen het aantal is interessant, niet elke regel apart.
func (m *MonEngine) noteFailed(prof modem.ChatProfile, freq float64) {
	m.mu.Lock()
	m.nCand++
	m.mu.Unlock()
}

// handle verwerkt een gedecodeerde burst en stuurt het resultaat naar de UI.
func (m *MonEngine) handle(b *modem.ChatBurst, prof modem.ChatProfile) {
	m.mu.Lock()
	r := m.mon.OnBurst(b, prof)
	if r.Spook {
		// ruis die door de CRC kwam: tellen bij de verworpen kandidaten
		m.nCand++
		m.mu.Unlock()
		return
	}
	m.nBursts++
	m.lastAt = time.Now()
	if r.OK {
		m.nHdrOK++
	}
	m.nBlkOK += r.BlocksOK
	m.nBlkBad += r.BlocksNo
	m.seq++
	mine := r.OK && m.mon.MyCall != "" && r.FromCall == m.mon.MyCall
	blocks := "—"
	if r.BlocksOK+r.BlocksNo > 0 {
		blocks = itoa(r.BlocksOK) + "/" + itoa(r.BlocksOK+r.BlocksNo)
	}
	en := MonEntry{N: m.seq, UTC: time.Now().UTC().Format("15:04:05"), Profile: prof.Name,
		Freq: r.Freq, SNR: r.SNR, Secs: r.Secs, Type: r.TypeName, From: r.FromCall, To: r.ToCall,
		Level: r.Hdr.Level, Blocks: blocks, BadBlk: r.BlocksNo, Note: r.Note,
		Mine: mine, HdrOK: r.OK, Progress: r.Progress}
	if !r.OK {
		en.Type, en.From, en.To = "—", "—", "—"
	}
	m.push(en)
	msg := r.Msg
	if msg != nil && !msg.Partial {
		m.nMsgs++
	}
	bekend := r.OK && m.mon.Known(r.Hdr.From) && !m.uitBestand
	grid := ""
	if bekend {
		grid = m.mon.Grid(r.Hdr.From)
	}
	m.mu.Unlock()
	if bekend {
		m.eng.gehoord(r.FromCall, grid, r.Freq, prof.Name, r.SNR)
	}

	m.eng.hub.Broadcast("monburst", en)
	if msg == nil {
		return
	}
	out := map[string]any{"from": en.From, "mine": mine, "utc": en.UTC, "snr": int(r.SNR + 0.5)}
	if msg.Kind == modem.MsgText {
		out["kind"], out["text"] = "text", msg.Text
	} else {
		out["kind"] = "image"
		out["w"], out["h"] = msg.ImgSize.W, msg.ImgSize.H
		out["partial"] = msg.Partial
		out["png"] = pngDataURL(msg.Image, msg.ImgSize.W, msg.ImgSize.H)
	}
	m.mu.Lock()
	m.msgs = append(m.msgs, out)
	if len(m.msgs) > 120 { // foto's zitten er als PNG in; niet eindeloos bewaren
		m.msgs = m.msgs[len(m.msgs)-120:]
	}
	m.mu.Unlock()
	m.eng.hub.Broadcast("monmsg", out)
}

// Msgs geeft de meegelezen berichten die nog bewaard zijn.
func (m *MonEngine) Msgs() []map[string]any {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]map[string]any(nil), m.msgs...)
}

func (m *MonEngine) push(en MonEntry) {
	m.entries = append(m.entries, en)
	if len(m.entries) > 400 {
		m.entries = m.entries[len(m.entries)-400:]
	}
}

// Status is wat het scherm toont.
func (m *MonEngine) Status() map[string]any {
	m.mu.Lock()
	defer m.mu.Unlock()
	profs := make([]string, 0, 2)
	for _, p := range m.profs {
		profs = append(profs, p.Name)
	}
	calls := make([]string, 0, 8)
	for _, c := range m.mon.Calls() {
		calls = append(calls, c)
	}
	since := -1.0
	if !m.lastAt.IsZero() {
		since = time.Since(m.lastAt).Seconds()
	}
	return map[string]any{
		"profiles": profs, "bursts": m.nBursts, "hdrOK": m.nHdrOK, "cand": m.nCand,
		"blkOK": m.nBlkOK, "blkBad": m.nBlkBad, "msgs": m.nMsgs,
		"calls": calls, "sinceLast": since, "pending": len(m.pend),
		"entries": m.entries,
	}
}

// Clear wist het logboek en de halve berichten.
func (m *MonEngine) Clear() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.entries = nil
	m.msgs = nil
	m.pend = nil
	m.seq = 0
	m.nBursts, m.nHdrOK, m.nBlkOK, m.nBlkBad, m.nMsgs, m.nCand = 0, 0, 0, 0, 0, 0
	m.mon.Reset()
}

// ClearBerichten wist alleen de meegelezen berichten.
func (m *MonEngine) ClearBerichten() {
	m.mu.Lock()
	m.msgs = nil
	m.mu.Unlock()
}

// ClearLijst wist alleen de lijst met bursts; de tellers blijven staan.
func (m *MonEngine) ClearLijst() {
	m.mu.Lock()
	m.entries = nil
	m.mu.Unlock()
}

// FileResult vertelt wat er uit een bestand kwam.
type FileResult struct {
	Found   int     // aantal gevonden kandidaten
	Decoded int     // waarvan goed gedecodeerd
	Info    string  // beschrijving van het bestandsformaat
	Seconds float64 // speelduur van de opname
	Band    string  // wat er aan signaal in de opname zat
	Hint    string  // raad als er niets uitkwam
}

// bandRapport kijkt wat er überhaupt in de opname zit. Levert de opname niets
// op, dan is het verschil tussen "er stond niets in" en "er stond wel een
// signaal, maar niet het onze" het enige dat verder helpt.
func bandRapport(x []float64) (string, float64) {
	const nfft = 4096
	if len(x) < nfft {
		return "te kort om naar het spectrum te kijken", 0
	}
	f := modem.NewFFT(nfft)
	in := make([]complex128, nfft)
	out := make([]complex128, nfft)
	acc := make([]float64, nfft/2)
	blocks := 0
	for off := 0; off+nfft <= len(x); off += nfft {
		for i := 0; i < nfft; i++ {
			w := 0.5 - 0.5*math.Cos(2*math.Pi*float64(i)/float64(nfft-1))
			in[i] = complex(x[off+i]*w, 0)
		}
		f.Transform(out, in)
		for k := range acc {
			acc[k] += real(out[k])*real(out[k]) + imag(out[k])*imag(out[k])
		}
		blocks++
	}
	if blocks == 0 {
		return "te kort om naar het spectrum te kijken", 0
	}
	hz := func(k int) float64 { return float64(k) * float64(modem.FS) / nfft }
	bin := func(f float64) int { return int(f * nfft / float64(modem.FS)) }
	lo, hi := bin(monScanLo), bin(monScanHi)
	if hi > len(acc) {
		hi = len(acc)
	}
	// ruisvloer als mediaan over de band
	vals := append([]float64(nil), acc[lo:hi]...)
	sort.Float64s(vals)
	floor := vals[len(vals)/2]
	peak, peakK := 0.0, lo
	for k := lo; k < hi; k++ {
		if acc[k] > peak {
			peak, peakK = acc[k], k
		}
	}
	if floor <= 0 {
		return "geen signaal in de opname", 0
	}
	dB := 10 * math.Log10(peak/floor)
	if dB < 6 {
		return "alleen ruis tussen 250 en 2500 Hz", dB
	}
	return fmt.Sprintf("sterkste signaal rond %.0f Hz, %.0f dB boven de ruis", hz(peakK), dB), dB
}

// DecodeFile leest een WAV-bestand (bijvoorbeeld een opname van de online SDR)
// en haalt er alles uit wat erin zit. Het bestand wordt in overlappende
// vensters afgezocht: één zoekslag over een lang bestand zou alleen de
// sterkste kandidaten teruggeven en de rest laten liggen.
//
// prog wordt onderweg aangeroepen met de stand in procenten; mag nil zijn.
func (m *MonEngine) DecodeFile(path string, prog func(pct int)) (FileResult, error) {
	var res FileResult
	x, inf, err := modem.ReadWavInfo(path)
	if err != nil {
		return res, err
	}
	if inf.Rate != modem.FS {
		x = modem.To12k(x, inf.Rate)
	}
	if m.eng != nil {
		m.eng.blank(x) // een opname krijgt dezelfde behandeling als live audio
	}
	res.Info = inf.Beschrijving()
	res.Seconds = float64(len(x)) / float64(modem.FS)
	if len(x) < modem.FS {
		return res, errors.New("de opname is korter dan een seconde")
	}
	m.mu.Lock()
	profs := append([]modem.ChatProfile(nil), m.profs...)
	m.uitBestand = true
	m.mu.Unlock()
	defer func() { m.mu.Lock(); m.uitBestand = false; m.mu.Unlock() }()

	found, ok := 0, 0
	const winSec, lapSec = 20, 4
	win, lap := winSec*modem.FS, lapSec*modem.FS
	// voortgang: elk profiel is een volle zoekslag over het bestand
	steps, step := len(profs)*len(x), 0
	report := func(done int) {
		if prog == nil || steps == 0 {
			return
		}
		p := 100 * (step + done) / steps
		if p > 99 {
			p = 99
		}
		prog(p)
	}
	for pi, prof := range profs {
		step = pi * len(x)
		seen := map[int]bool{}
		for from := 0; from < len(x); from += win - lap {
			report(from)
			to := from + win
			if to > len(x) {
				to = len(x)
			}
			if to-from < modem.FS {
				break
			}
			// genoeg staart meegeven om een burst die over de vensterrand
			// loopt alsnog helemaal te kunnen decoderen
			tail := to + 60*modem.FS
			if tail > len(x) {
				tail = len(x)
			}
			seg := x[from:tail]
			// FindBursts geeft de sterkste eerst; verwerken in volgorde van
			// tijd, anders komt een identificatie na de data die erop volgt
			cands := modem.FindBursts(seg[:to-from], prof, monScanLo, monScanHi, 1.4, 12)
			sort.SliceStable(cands, func(i, j int) bool { return cands[i].Start < cands[j].Start })
			for _, cd := range cands {
				abs := from + cd.Start
				dup := false
				for s := range seen {
					if absDiff(s, abs) < prof.NSPS*4 {
						dup = true
						break
					}
				}
				if dup {
					continue
				}
				seen[abs] = true
				found++
				b := modem.DecodeBurst(seg, prof, cd)
				if b == nil || b.Hdr == nil {
					m.noteFailed(prof, cd.Freq)
					continue
				}
				ok++
				m.handle(b, prof)
			}
		}
	}
	if prog != nil {
		prog(100)
	}
	res.Found, res.Decoded = found, ok
	if ok == 0 {
		// niets eruit: zeggen wat er dan wél in zat, anders staat de
		// gebruiker met lege handen
		var dB float64
		res.Band, dB = bandRapport(x)
		kort := res.Seconds
		switch {
		case dB < 6:
			res.Hint = "er staat geen signaal in deze opname. Staat de online SDR op dezelfde " +
				"dialfrequentie als KOGGE Chat, en in USB?"
		case kort < 13:
			res.Hint = fmt.Sprintf("de opname duurt %.0f s. Een CQ duurt 4,9 s in CHAT-W en "+
				"12,6 s in CHAT-N, en een lang bericht ruim een minuut — neem de hele "+
				"uitzending op, niet een stukje.", kort)
		default:
			res.Hint = "er staat wel signaal in, maar geen KOGGE. Controleer of de SDR op " +
				"dezelfde dialfrequentie staat als KOGGE Chat en of je op het goede " +
				"profiel zoekt (breed of smal)."
		}
	}
	return res, nil
}

func absDiff(a, b int) int {
	if a > b {
		return a - b
	}
	return b - a
}

// blankDrempel: een sample telt als stoorpuls boven 4,5 maal de robuuste
// ruisschatting; dezelfde waarde als in KOGGE Chat en het grote KOGGE-programma.
const blankDrempel = 4.5

// blank drukt stoorpulsen weg in een zoek- of decodeervenster als de blanker
// aan staat. Het venster is een kopie uit de ringbuffer; de waterval ziet het
// origineel.
func (e *Engine) blank(x []float64) {
	e.mu.Lock()
	aan := e.cfg.Blanker
	e.mu.Unlock()
	if aan {
		modem.Blank(x, blankDrempel)
	}
}
