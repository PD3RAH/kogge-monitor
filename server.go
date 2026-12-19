package main

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

//go:embed ui
var uiFS embed.FS

// De licentietekst gaat mee in het programma: de MIT-licentie vraagt dat
// de vermelding in elke kopie meegaat.
//
//go:embed LICENSE
var licentieTekst string

// maxWavBytes is de bovengrens voor een opname die in één keer wordt
// aangeboden. Het hele bestand gaat als getallen het geheugen in (8 bytes per
// sample), dus 2 GB kon een pc zonder genoeg vrij geheugen laten vastlopen
// (19-12-2026). 200 MB is ruim een half uur 48 kHz mono in 16 bits.
const maxWavBytes = 200 << 20

// wavBezig: er wordt maar één opname tegelijk nagelopen (geheugen, en een
// tweede venster mag de eerste niet in de weg zitten).
var wavBezig sync.Mutex

type Hub struct {
	mu      sync.Mutex
	clients map[chan []byte]bool
	last    time.Time
}

func NewHub() *Hub { return &Hub{clients: map[chan []byte]bool{}, last: time.Now()} }

func (h *Hub) Broadcast(ev string, data any) {
	b, err := json.Marshal(data)
	if err != nil {
		return
	}
	msg := []byte(fmt.Sprintf("event: %s\ndata: %s\n\n", ev, b))
	h.mu.Lock()
	defer h.mu.Unlock()
	for c := range h.clients {
		select {
		case c <- msg:
		default:
		}
	}
}

func (h *Hub) Clients() (int, time.Time) {
	h.mu.Lock()
	defer h.mu.Unlock()
	return len(h.clients), h.last
}

func (h *Hub) serve(w http.ResponseWriter, r *http.Request) {
	fl, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "no flush", 500)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	c := make(chan []byte, 256)
	h.mu.Lock()
	h.clients[c] = true
	h.mu.Unlock()
	defer func() {
		h.mu.Lock()
		delete(h.clients, c)
		h.last = time.Now()
		h.mu.Unlock()
	}()
	fmt.Fprint(w, ": hallo\n\n")
	fl.Flush()
	for {
		select {
		case <-r.Context().Done():
			return
		case m := <-c:
			if _, err := w.Write(m); err != nil {
				return
			}
			fl.Flush()
		}
	}
}

func writeJSON(w http.ResponseWriter, v any) {
	// meldingen en foutmeldingen in de taal van het scherm
	if m, ok := v.(map[string]any); ok {
		taal := huidigeTaal()
		for _, k := range []string{"msg", "error", "err", "fout", "hint"} {
			if t, ok := m[k].(string); ok && t != "" {
				m[k] = vertaalMelding(taal, t)
			}
		}
		if t, ok := m["info"].(string); ok {
			m["info"] = vertaalWavInfo(taal, t)
		}
		if t, ok := m["band"].(string); ok && strings.Contains(t, " ") {
			m["band"] = vertaalMelding(taal, t)
		}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func startServer(e *Engine, hub *Hub, port int) (string, error) {
	mux := http.NewServeMux()
	sub, _ := fs.Sub(uiFS, "ui")
	mux.Handle("/", http.FileServer(http.FS(sub)))
	mux.HandleFunc("/events", hub.serve)
	mux.HandleFunc("/licentie", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		io.WriteString(w, licentieTekst)
	})
	mux.HandleFunc("/api/ping", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("KOGGEMONITOR")) })
	mux.HandleFunc("/api/state", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, e.State()) })
	mux.HandleFunc("/api/recent", func(w http.ResponseWriter, r *http.Request) {
		e.mu.Lock()
		defer e.mu.Unlock()
		writeJSON(w, map[string]any{"log": e.qsoLog})
	})
	mux.HandleFunc("/api/config", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			var c Config
			if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
				http.Error(w, err.Error(), 400)
				return
			}
			c.normalise()
			if c.Station != "" && !geldigStation(c.Station) {
				writeJSON(w, map[string]any{"ok": false, "msg": "dat is geen roepnaam en geen luisternummer (bijv. NL-12345)"})
				return
			}
			if len(c.Bands) == 0 {
				c.Bands = defaultBands()
			}
			e.Halt()
			e.mu.Lock()
			*e.cfg = c
			e.mu.Unlock()
			err := saveConfig(&c)
			e.applyConfig()
			if err != nil {
				writeJSON(w, map[string]any{"ok": false, "msg": vertaalMelding(huidigeTaal(), "Instellingen konden niet worden opgeslagen: "+err.Error())})
				return
			}
			writeJSON(w, map[string]bool{"ok": true})
			return
		}
		e.mu.Lock()
		c := *e.cfg
		e.mu.Unlock()
		writeJSON(w, c)
	})
	mux.HandleFunc("/api/devices", func(w http.ResponseWriter, r *http.Request) {
		ins, outs := ListAudio()
		writeJSON(w, map[string]any{"ins": ins, "outs": outs, "ports": ListPorts(), "rigs": rigPresets,
			"logPath": filepath.Join(docDir(), "kogge_log.adi")})
	})
	mux.HandleFunc("/api/testcat", func(w http.ResponseWriter, r *http.Request) {
		var c Config
		json.NewDecoder(r.Body).Decode(&c)
		rc := &RigCtl{}
		e.rig.Close()
		defer e.applyConfig()
		if err := rc.Open(c); err != nil {
			writeJSON(w, map[string]any{"ok": false, "msg": err.Error()})
			return
		}
		defer rc.Close()
		if !rc.HasCAT() {
			writeJSON(w, map[string]any{"ok": true, "msg": "Geen CAT gekozen; poort voor PTT is wel geopend."})
			return
		}
		rc.Poll()
		if !rc.OK {
			writeJSON(w, map[string]any{"ok": false, "msg": rc.Status})
			return
		}
		writeJSON(w, map[string]any{"ok": true, "msg": fmt.Sprintf("Verbonden! Dialfrequentie %.3f kHz", float64(rc.FreqHz)/1e3)})
	})
	// Audio rechtstreeks uit de browser: het tabblad van de online SDR wordt
	// gedeeld, de pagina stuurt de monsters hierheen als 16-bits PCM. Zo is er
	// geen virtuele geluidskabel of Stereo Mix nodig.
	mux.HandleFunc("/api/audio", func(w http.ResponseWriter, r *http.Request) {
		rate, _ := strconv.Atoi(r.URL.Query().Get("rate"))
		if rate < 8000 || rate > 192000 {
			http.Error(w, "ongeldige bemonsteringsfrequentie", 400)
			return
		}
		b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 4<<20))
		if err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		n := len(b) / 2
		x := make([]float64, n)
		for i := 0; i < n; i++ {
			x[i] = float64(int16(uint16(b[2*i])|uint16(b[2*i+1])<<8)) / 32768
		}
		e.feedBrowserAudio(x, rate)
		w.Write([]byte(`{"ok":true}`))
	})
	// de al meegelezen berichten, voor een venster dat later wordt geopend
	mux.HandleFunc("/api/monmsgs", func(w http.ResponseWriter, r *http.Request) {
		if e.mon == nil {
			writeJSON(w, map[string]any{"msgs": []any{}})
			return
		}
		writeJSON(w, map[string]any{"msgs": e.mon.Msgs()})
	})
	mux.HandleFunc("/api/monstatus", func(w http.ResponseWriter, r *http.Request) {
		if e.mon == nil {
			writeJSON(w, map[string]any{})
			return
		}
		st := e.mon.Status()
		st["versie"] = Versie
		if e.upd != nil {
			st["update"] = e.upd.Stand()
		}
		if e.melder != nil {
			aan, n, wacht, fout := e.melder.Stand()
			e.mu.Lock()
			id := e.cfg.PostID()
			e.mu.Unlock()
			st["post"] = map[string]any{"aan": aan, "call": id, "aantal": n, "wacht": wacht, "fout": fout}
		}
		writeJSON(w, st)
	})
	// het luisterlogboek: json voor het scherm, csv of adif om te bewaren
	// ---- nu in de lucht: wie de stationskaart het afgelopen halfuur zag -----
	mux.HandleFunc("/api/actief", func(w http.ResponseWriter, r *http.Request) {
		e.mu.Lock()
		meld, eigen := e.cfg.MeldURL, e.cfg.Station
		e.mu.Unlock()
		lijst, fout := haalActief(meld, eigen)
		writeJSON(w, map[string]any{"stations": lijst, "fout": fout, "minuten": actiefMinuten})
	})
	mux.HandleFunc("/api/swllog", func(w http.ResponseWriter, r *http.Request) {
		if e.swl == nil {
			writeJSON(w, map[string]any{"regels": []any{}})
			return
		}
		datum := time.Now().UTC().Format("2006-01-02")
		switch r.URL.Query().Get("fmt") {
		case "csv":
			w.Header().Set("Content-Type", "text/csv; charset=utf-8")
			w.Header().Set("Content-Disposition", `attachment; filename="KOGGE-SWL-logboek-`+datum+`.csv"`)
			w.Write(e.swl.CSV())
		case "adi":
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			w.Header().Set("Content-Disposition", `attachment; filename="KOGGE-SWL-logboek-`+datum+`.adi"`)
			w.Write(e.swl.ADIF())
		default:
			n, _ := strconv.Atoi(r.URL.Query().Get("n"))
			if n <= 0 {
				n = 300
			}
			writeJSON(w, map[string]any{"regels": e.swl.Regels(n), "pad": filepath.Join(docDir(), "swl-logboek.jsonl")})
		}
	})
	mux.HandleFunc("/api/stats", func(w http.ResponseWriter, r *http.Request) {
		if e.swl == nil {
			writeJSON(w, map[string]any{"stations": []any{}})
			return
		}
		writeJSON(w, map[string]any{"stations": e.swl.Stats()})
	})
	// Een opname van de online SDR laten decoderen. Het bestand komt als
	// ruwe bytes binnen en gaat rechtstreeks naar schijf: een opname van een
	// half uur is al gauw honderden megabytes, en die eerst als base64 door
	// JSON persen kost drie keer zoveel geheugen.
	mux.HandleFunc("/api/decodewav", func(w http.ResponseWriter, r *http.Request) {
		name := r.URL.Query().Get("name")
		if !wavBezig.TryLock() {
			writeJSON(w, map[string]any{"ok": false, "error": vertaalMelding(huidigeTaal(), "er wordt al een opname nagelopen; wacht tot die klaar is")})
			return
		}
		defer wavBezig.Unlock()
		// een eigen tijdelijk bestand per opname, nooit een gedeelde naam
		f, err := os.CreateTemp("", "koggemon-*.wav")
		if err != nil {
			writeJSON(w, map[string]any{"ok": false, "error": vertaalMelding(huidigeTaal(), err.Error())})
			return
		}
		tmp := f.Name()
		n, cerr := io.Copy(f, io.LimitReader(r.Body, maxWavBytes))
		f.Close()
		defer os.Remove(tmp)
		if cerr != nil {
			writeJSON(w, map[string]any{"ok": false, "error": vertaalMelding(huidigeTaal(), "het bestand kwam niet volledig binnen")})
			return
		}
		if n == 0 {
			writeJSON(w, map[string]any{"ok": false, "error": vertaalMelding(huidigeTaal(), "het bestand is leeg")})
			return
		}
		if n >= maxWavBytes {
			writeJSON(w, map[string]any{"ok": false,
				"error": vertaalMelding(huidigeTaal(), "het bestand is groter dan 200 MB; knip de opname in stukken")})
			return
		}
		res, err := e.mon.DecodeFile(tmp, func(pct int) {
			hub.Broadcast("wavprog", map[string]any{"pct": pct, "name": name})
		})
		if err != nil {
			writeJSON(w, map[string]any{"ok": false, "error": vertaalMelding(huidigeTaal(), err.Error())})
			return
		}
		writeJSON(w, map[string]any{"ok": true, "found": res.Found, "decoded": res.Decoded,
			"info": res.Info, "seconds": res.Seconds, "band": res.Band, "hint": res.Hint,
			"name": name})
	})
	mux.HandleFunc("/api/cmd", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Cmd  string          `json:"cmd"`
			F    float64         `json:"f"`
			On   bool            `json:"on"`
			N    int             `json:"n"`
			Hz   int64           `json:"hz"`
			Text string          `json:"text"`
			Ev   json.RawMessage `json:"ev"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		res := handleCmd(e, req.Cmd, req.F, req.On, req.N, req.Hz, req.Text, req.Ev)
		writeJSON(w, map[string]any{"ok": res == "", "msg": res})
		hub.Broadcast("state", e.State())
	})
	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		return "", err
	}
	echtePoort := ln.Addr().(*net.TCPAddr).Port
	go http.Serve(ln, lokaalAlleen(echtePoort, mux))
	return fmt.Sprintf("http://127.0.0.1:%d/", ln.Addr().(*net.TCPAddr).Port), nil
}

func handleCmd(e *Engine, cmd string, f float64, on bool, n int, hz int64, text string, evRaw json.RawMessage) string {
	save := func() {
		e.mu.Lock()
		c := *e.cfg
		e.mu.Unlock()
		e.bewaar(&c)
	}
	switch cmd {
	case "halt":
		e.Halt()
	case "txLevel":
		e.mu.Lock()
		e.cfg.TxLevel = clampF(f, 0, 1)
		e.mu.Unlock()
		save()
	case "dial":
		// afstemmen met de knop of het kHz-vak: de dialfrequentie van de
		// huidige band verschuift mee en wordt bewaard.
		if hz < 1_000_000 || hz > 60_000_000 {
			return "frequentie buiten bereik"
		}
		e.mu.Lock()
		for i := range e.cfg.Bands {
			if e.cfg.Bands[i].Name == e.cfg.Band {
				e.cfg.Bands[i].DialHz = hz
			}
		}
		demoD := e.cfg.DemoMode
		e.mu.Unlock()
		save()
		if !demoD {
			go func() {
				if err := e.rig.SetFreq(hz); err != nil {
					e.setNotice("CAT: " + err.Error())
				}
			}()
		} else {
			e.rig.mu.Lock()
			e.rig.FreqHz = hz
			e.rig.mu.Unlock()
		}
	case "band":
		// een band kiezen zet de dialfrequentie van de luisterpost op de
		// KOGGE-frequentie van die band; de online SDR stem je daar zelf op af
		e.mu.Lock()
		e.cfg.Band = text
		e.cfg.PostDial = e.cfg.dialHz()
		e.mu.Unlock()
		save()
		c := e.cfgKopie()
		e.zetMelder(&c)
	case "post":
		// locator en dialfrequentie uit het vakje in de bovenbalk
		e.mu.Lock()
		if g := strings.TrimSpace(text); g != "" {
			if netteLocator(g) == "" {
				e.mu.Unlock()
				return "ongeldige locator"
			}
			e.cfg.PostGrid = netteLocator(g)
		}
		if hz > 0 {
			if e.cfg.bandVan(hz) == "" {
				e.mu.Unlock()
				return "die dialfrequentie ligt in geen amateurband"
			}
			e.cfg.PostDial = hz
			if b := e.cfg.bandVan(hz); b != "" {
				e.cfg.Band = b
			}
		}
		e.mu.Unlock()
		save()
		c := e.cfgKopie()
		e.zetMelder(&c)
	case "favorieten":
		// de lijst met online SDR's, als JSON in text
		var lijst []Favoriet
		if err := json.Unmarshal([]byte(text), &lijst); err != nil {
			return "lijst niet te lezen"
		}
		if len(lijst) > 40 {
			lijst = lijst[:40]
		}
		for i := range lijst {
			f := &lijst[i]
			f.Naam = strings.TrimSpace(f.Naam)
			if len(f.Naam) > 40 {
				f.Naam = f.Naam[:40]
			}
			f.Grid = netteLocator(f.Grid)
			f.URL = strings.TrimSpace(f.URL)
			if f.URL != "" && !strings.HasPrefix(f.URL, "http://") && !strings.HasPrefix(f.URL, "https://") {
				f.URL = "http://" + f.URL
			}
		}
		e.mu.Lock()
		e.cfg.Favorieten = lijst
		e.mu.Unlock()
		save()
	case "postURL":
		u := strings.TrimSpace(text)
		if u != "" && !strings.HasPrefix(u, "http://") && !strings.HasPrefix(u, "https://") {
			u = "http://" + u
		}
		if len(u) > 300 {
			return "adres te lang"
		}
		e.mu.Lock()
		e.cfg.PostURL = u
		e.mu.Unlock()
		save()
	case "taal":
		switch text {
		case "nl", "en", "de", "fr", "es", "it":
		default:
			return "onbekende taal"
		}
		e.mu.Lock()
		e.cfg.Taal = text
		e.mu.Unlock()
		zetMeldTaal(text)
		save()
	case "monClearBerichten":
		if e.mon != nil {
			e.mon.ClearBerichten()
		}
	case "monClearLijst":
		if e.mon != nil {
			e.mon.ClearLijst()
		}
	case "statsWis":
		if e.swl != nil {
			e.swl.WisStats()
		}
	case "nieuwsGezien":
		if e.upd != nil {
			e.upd.NieuwsGezien()
		}
	case "monUpdateWeg":
		if e.upd != nil {
			e.upd.Wegklikken()
		}
	case "monUpdateNu":
		if e.upd != nil {
			if _, err := e.upd.Kijk(context.Background()); err != nil {
				return "kijken mislukt: " + kortFout(err.Error())
			}
		}
	case "meldTest":
		e.mu.Lock()
		c := *e.cfg
		e.mu.Unlock()
		switch {
		case c.PostID() == "":
			return "vul eerst je roepnaam of luisternummer in"
		case c.PostGrid == "":
			return "vul de locator van de luisterpost in"
		case c.PostDial <= 0:
			return "vul de dialfrequentie van de luisterpost in"
		}
		// de melder staat misschien uit (demo, vinkje uit): even aan voor de proef
		e.melder.Zet(true, c.MeldURL, c.MeldSleutel)
		e.melder.Meld(melding{Kind: "proef", Call: c.PostID(), Freq: c.PostDial, Mode: "KOGGE",
			By: c.PostID(), ByGrid: c.PostGrid})
		n, err := e.melder.Stuur()
		e.zetMelder(&c)
		if err != nil {
			return "melden mislukt: " + kortFout(err.Error())
		}
		if _, _, _, f := e.melder.Stand(); f != "" {
			return "melden mislukt: " + f
		}
		if n == 0 {
			return "er ging niets weg; staat het adres goed?"
		}
		uit := "OK:Gelukt, " + e.melder.Antwoord() + "."
		if c.DemoMode {
			uit += " Let op: in de demo meldt de monitor geen gehoorde stations, alleen deze proef."
		}
		return uit
	case "monClear":
		if e.mon != nil {
			e.mon.Clear()
		}
	case "profile":
		p := text
		if p != "CHAT-W" && p != "CHAT-M" && p != "CHAT-N" {
			p = "auto"
		}
		e.mu.Lock()
		e.cfg.Profile = p
		e.mu.Unlock()
		save()
		if e.mon != nil {
			e.mon.Configure(e.cfg)
		}
	case "learn":
		// een roepnaam handmatig koppelen aan zijn hash
		if e.mon != nil && strings.TrimSpace(text) != "" {
			f := strings.Fields(strings.ToUpper(text))
			g := ""
			if len(f) > 1 {
				g = f[1]
			}
			e.mon.Learn(f[0], g)
		}
	}
	return ""
}

func clampF(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
