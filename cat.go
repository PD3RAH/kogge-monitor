package main

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"
)

// Port is een seriële poort (of test-dubbel).
type Port interface {
	Read(p []byte) (int, error) // retourneert (0,nil) na korte timeout
	Write(p []byte) (int, error)
	SetRTS(bool) error
	SetDTR(bool) error
	Flush()
	Close() error
}

// Rig is een CAT-protocol.
type Rig interface {
	SetFreq(hz int64) error
	GetFreq() (int64, error)
	SetMode(data bool) error
	PTT(on bool) error
	Meters() (Meters, error)
	Close() error
}

// Meters zijn de meterstanden die de transceiver zelf meldt.
type Meters struct {
	S    float64 // S-eenheden, 9 = S9; daarboven telt Over door
	Over float64 // dB boven S9
	PO   float64 // uitgangsvermogen in procenten
	SWR  float64 // staandegolfverhouding, 1.0 = perfect
	ALC  float64 // ALC in procenten
	Id   float64 // stroom in ampère
	Vd   float64 // voedingsspanning in volt
	OK   bool
}

// interp zet een rauwe Icom-meterwaarde (0..255) om via een ijktabel.
func interp(v float64, pts [][2]float64) float64 {
	if v <= pts[0][0] {
		return pts[0][1]
	}
	for i := 1; i < len(pts); i++ {
		if v <= pts[i][0] {
			a, b := pts[i-1], pts[i]
			if b[0] == a[0] {
				return b[1]
			}
			return a[1] + (b[1]-a[1])*(v-a[0])/(b[0]-a[0])
		}
	}
	last, prev := pts[len(pts)-1], pts[len(pts)-2]
	return last[1] + (last[1]-prev[1])*(v-last[0])/(last[0]-prev[0])
}

// readUntil leest tot terminator of timeout.
func readUntil(p Port, term byte, timeout time.Duration) ([]byte, error) {
	var out []byte
	buf := make([]byte, 1) // byte voor byte: niets na de terminator weggooien
	dl := time.Now().Add(timeout)
	for time.Now().Before(dl) {
		n, err := p.Read(buf)
		if err != nil {
			return out, err
		}
		for i := 0; i < n; i++ {
			out = append(out, buf[i])
			if buf[i] == term {
				return out, nil
			}
		}
		if n == 0 {
			time.Sleep(5 * time.Millisecond)
		}
	}
	return out, errors.New("time-out: geen antwoord van transceiver")
}

// ------------------------------------------------------------ Kenwood/Elecraft & Yaesu ASCII

// ------------------------------------------------------------ Icom CI-V

type icomRig struct {
	p    Port
	addr byte
}

const civCtl = 0xE0

func (r *icomRig) send(payload ...byte) error {
	f := append([]byte{0xFE, 0xFE, r.addr, civCtl}, payload...)
	f = append(f, 0xFD)
	_, err := r.p.Write(f)
	return err
}

// readFrame leest CI-V-frames en slaat echo's (van de pc) over.
func (r *icomRig) readFrame(timeout time.Duration) ([]byte, error) {
	dl := time.Now().Add(timeout)
	for time.Now().Before(dl) {
		b, err := readUntil(r.p, 0xFD, time.Until(dl))
		if err != nil {
			return nil, err
		}
		i := strings.LastIndex(string(b), "\xFE\xFE")
		if i < 0 || len(b) < i+5 {
			continue
		}
		f := b[i+2:]
		if f[0] == civCtl && f[1] == r.addr {
			return f[2 : len(f)-1], nil // cmd + data
		}
	}
	return nil, errors.New("time-out CI-V")
}

// wachtOp stuurt een commando en leest antwoorden tot er één komt dat past.
// Een laat antwoord op een eerdere vraag (bijvoorbeeld een meterstand die net
// na de time-out binnenkwam) wordt overgeslagen in plaats van als antwoord op
// dit commando te gelden (zoals KOGGE Chat, review 24-12-2026).
func (r *icomRig) wachtOp(past func(f []byte) bool, payload ...byte) ([]byte, error) {
	r.p.Flush()
	if err := r.send(payload...); err != nil {
		return nil, err
	}
	dl := time.Now().Add(500 * time.Millisecond)
	for {
		over := time.Until(dl)
		if over <= 0 {
			return nil, errors.New("time-out CI-V")
		}
		f, err := r.readFrame(over)
		if err != nil {
			return nil, err
		}
		if len(f) == 1 && f[0] == 0xFA {
			return f, errors.New("transceiver weigert commando (NG)")
		}
		if past(f) {
			return f, nil
		}
	}
}

// do: een vraag. Het antwoord begint met hetzelfde commando (en subcommando).
func (r *icomRig) do(payload ...byte) ([]byte, error) {
	return r.wachtOp(func(f []byte) bool {
		if len(f) == 0 || f[0] != payload[0] {
			return false
		}
		return len(payload) < 2 || (len(f) >= 2 && f[1] == payload[1])
	}, payload...)
}

// zet: een opdracht. Alleen OK (FB) telt als uitgevoerd.
func (r *icomRig) zet(payload ...byte) error {
	_, err := r.wachtOp(func(f []byte) bool { return len(f) == 1 && f[0] == 0xFB }, payload...)
	return err
}

func toBCDle(v int64, n int) []byte {
	out := make([]byte, n)
	for i := 0; i < n; i++ {
		lo := v % 10
		v /= 10
		hi := v % 10
		v /= 10
		out[i] = byte(hi<<4 | lo)
	}
	return out
}

func fromBCDle(b []byte) int64 {
	var v, mul int64 = 0, 1
	for _, x := range b {
		v += int64(x&0x0F) * mul
		mul *= 10
		v += int64(x>>4) * mul
		mul *= 10
	}
	return v
}

func (r *icomRig) SetFreq(hz int64) error {
	return r.zet(append([]byte{0x05}, toBCDle(hz, 5)...)...)
}

func (r *icomRig) GetFreq() (int64, error) {
	f, err := r.do(0x03)
	if err != nil {
		return 0, err
	}
	if len(f) >= 6 && f[0] == 0x03 {
		return fromBCDle(f[1:6]), nil
	}
	return 0, errors.New("onverwacht CI-V-antwoord")
}

func (r *icomRig) SetMode(data bool) error {
	if err := r.zet(0x06, 0x01, 0x01); err != nil {
		return err
	}
	d := byte(0)
	if data {
		d = 1
	}
	// 1A 06 01 01 = aan met filter 1, 1A 06 00 00 = uit
	_ = r.zet(0x1A, 0x06, d, d) // data-mode; oudere toestellen negeren/weigeren dit
	return nil
}

func (r *icomRig) PTT(on bool) error {
	v := byte(0)
	if on {
		v = 1
	}
	return r.zet(0x1C, 0x00, v)
}

// meter leest één meter (0x15 met subcommando) als getal 0..255.
func (r *icomRig) meter(sub byte) (float64, error) {
	f, err := r.do(0x15, sub)
	if err != nil {
		return 0, err
	}
	if len(f) >= 4 && f[0] == 0x15 && f[1] == sub {
		// twee BCD-bytes, hoogste eerst
		return float64(int(f[2]>>4)*1000 + int(f[2]&0x0F)*100 + int(f[3]>>4)*10 + int(f[3]&0x0F)), nil
	}
	return 0, errors.New("onverwacht meterantwoord")
}

// Meters leest de meters van de IC-7300 / IC-9700. De ijkpunten komen uit de
// CI-V-tabel in de handleiding van beide toestellen.
func (r *icomRig) Meters() (Meters, error) {
	var m Meters
	v, err := r.meter(0x02) // S-meter: 0=S0, 120=S9, 241=S9+60dB
	if err != nil {
		return m, err
	}
	if v <= 120 {
		m.S = v / 120 * 9
	} else {
		m.S, m.Over = 9, (v-120)/121*60
	}
	if v, err := r.meter(0x11); err == nil { // Po: 0=0%, 143=50%, 213=100%
		m.PO = interp(v, [][2]float64{{0, 0}, {143, 50}, {213, 100}})
	}
	if v, err := r.meter(0x12); err == nil { // SWR: 0=1.0, 48=1.5, 80=2.0, 120=3.0
		m.SWR = interp(v, [][2]float64{{0, 1.0}, {48, 1.5}, {80, 2.0}, {120, 3.0}})
	}
	if v, err := r.meter(0x13); err == nil { // ALC: 0=min, 120=max
		m.ALC = v / 120 * 100
	}
	if v, err := r.meter(0x14); err == nil { // Id: 0=0A, 97=10A, 146=15A, 241=25A
		m.Id = interp(v, [][2]float64{{0, 0}, {97, 10}, {146, 15}, {241, 25}})
	}
	if v, err := r.meter(0x15); err == nil { // Vd: 0=0V, 13=10V, 241=16V
		m.Vd = interp(v, [][2]float64{{0, 0}, {13, 10}, {241, 16}})
	}
	m.OK = true
	return m, nil
}

func (r *icomRig) Close() error { return r.p.Close() }

// ------------------------------------------------------------ Yaesu 5-byte (FT-817/857/897)

// ------------------------------------------------------------ Hamlib rigctld (TCP)

// ------------------------------------------------------------ controller

type RigCtl struct {
	mu      sync.Mutex
	cfg     Config
	rig     Rig
	port    Port // CAT-poort (voor RTS/DTR op dezelfde poort)
	pttPort Port // aparte PTT-poort
	Status  string
	FreqHz  int64
	OK      bool
	Meters  Meters
}

func openRig(c Config) (Rig, Port, error) {
	switch c.RigProtocol {
	case "", "none":
		return nil, nil, nil
	}
	if c.Port == "" {
		return nil, nil, errors.New("geen COM-poort gekozen")
	}
	p, err := OpenSerial(c.Port, c.Baud, c.StopBits)
	if err != nil {
		return nil, nil, err
	}
	switch c.RigProtocol {
	case "icom":
		return &icomRig{p: p, addr: byte(c.CIVAddr)}, p, nil
	}
	p.Close()
	return nil, nil, fmt.Errorf("onbekend protocol %q", c.RigProtocol)
}

func (rc *RigCtl) Open(c Config) error {
	rc.mu.Lock()
	defer rc.mu.Unlock()
	rc.closeLocked()
	rc.cfg = c
	rig, port, err := openRig(c)
	if err != nil {
		rc.Status, rc.OK = err.Error(), false
		return err
	}
	rc.rig, rc.port = rig, port
	if c.PTTMethod == "rts" || c.PTTMethod == "dtr" {
		if c.PTTPort != "" && c.PTTPort != c.Port {
			pp, err := OpenSerial(c.PTTPort, 9600, 1)
			if err != nil {
				// de CAT-poort is al open: weer dicht, anders blijft hij bezet
				rc.closeLocked()
				rc.Status = "PTT-poort: " + err.Error()
				return err
			}
			rc.pttPort = pp
		} else if port == nil {
			pp, err := OpenSerial(c.Port, 9600, 1)
			if err != nil {
				// de CAT-poort is al open: weer dicht, anders blijft hij bezet
				rc.closeLocked()
				rc.Status = "PTT-poort: " + err.Error()
				return err
			}
			rc.pttPort = pp
		}
		rc.setLineLocked(false)
	}
	if rig == nil {
		rc.Status, rc.OK = "geen CAT", true
		return nil
	}
	rc.Status, rc.OK = "verbonden", true
	return nil
}

func (rc *RigCtl) closeLocked() {
	if rc.rig != nil {
		rc.rig.Close()
	}
	if rc.pttPort != nil {
		rc.pttPort.Close()
	}
	rc.rig, rc.port, rc.pttPort = nil, nil, nil
}

func (rc *RigCtl) Close() {
	rc.mu.Lock()
	defer rc.mu.Unlock()
	rc.closeLocked()
}

func (rc *RigCtl) setLineLocked(on bool) error {
	p := rc.pttPort
	if p == nil {
		p = rc.port
	}
	if p == nil {
		return errors.New("geen poort voor RTS/DTR")
	}
	if rc.cfg.PTTMethod == "rts" {
		return p.SetRTS(on)
	}
	return p.SetDTR(on)
}

// errMonitorZendtNooit: KOGGE Monitor is een ontvanger. Wat er ook gevraagd
// wordt, de zender gaat nooit aan (19-12-2026: er zat nog een Tune uit KOGGE
// Chat in, die via de lokale bediening PTT kon geven).
var errMonitorZendtNooit = errors.New("de monitor zendt nooit")

func (rc *RigCtl) PTT(on bool) error {
	if on {
		return errMonitorZendtNooit
	}
	rc.mu.Lock()
	defer rc.mu.Unlock()
	switch rc.cfg.PTTMethod {
	case "cat":
		if rc.rig == nil {
			return errors.New("CAT-PTT zonder CAT-verbinding")
		}
		return rc.rig.PTT(on)
	case "rts", "dtr":
		return rc.setLineLocked(on)
	}
	return nil
}

func (rc *RigCtl) SetFreq(hz int64) error {
	rc.mu.Lock()
	defer rc.mu.Unlock()
	if rc.rig == nil {
		return nil
	}
	err := rc.rig.SetFreq(hz)
	if err == nil && rc.cfg.SetMode {
		err = rc.rig.SetMode(rc.cfg.DataMode)
	}
	if err != nil {
		rc.Status, rc.OK = err.Error(), false
	} else {
		rc.FreqHz = hz
	}
	return err
}

func (rc *RigCtl) Poll() {
	rc.mu.Lock()
	defer rc.mu.Unlock()
	if rc.rig == nil {
		return
	}
	f, err := rc.rig.GetFreq()
	if err != nil {
		rc.Status, rc.OK = err.Error(), false
		return
	}
	rc.FreqHz, rc.Status, rc.OK = f, "verbonden", true
	if m, err := rc.rig.Meters(); err == nil {
		rc.Meters = m
	}
}

// LastMeters geeft de laatst gelezen meterstanden.
func (rc *RigCtl) LastMeters() Meters {
	rc.mu.Lock()
	defer rc.mu.Unlock()
	return rc.Meters
}

func (rc *RigCtl) HasCAT() bool {
	rc.mu.Lock()
	defer rc.mu.Unlock()
	return rc.rig != nil
}
