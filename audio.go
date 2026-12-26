package main

import (
	"fmt"
	"log"
	"math"
	"math/rand"
	"sync"
	"time"

	"kogge/modem"
)

type AudioIn interface {
	Start(dev string, cb func(samples []float64, rate int)) error
	Stop()
}

type AudioOut interface {
	Play(dev string, x []float64, stop <-chan struct{}) error
	Rate() int
}

// ------------------------------------------------------------ demo-modus
// SimRadio simuleert de band in demo-modus: ruis met daarin een tegenstation
// dat KOGGE-CHAT spreekt, zodat je het programma zonder transceiver kunt
// uitproberen.
type SimRadio struct {
	qso  *qsoSim
	mu   sync.Mutex
	rng  *rand.Rand
	prof modem.ChatProfile // waarin de gesimuleerde stations zenden
}

func NewSimRadio() *SimRadio {
	return &SimRadio{rng: rand.New(rand.NewSource(time.Now().UnixNano())),
		prof: modem.ChatWide}
}

// SetProfile laat de gesimuleerde stations zenden in het profiel waarop de
// monitor zoekt. Anders zendt de demo breed terwijl de monitor op smal staat
// te wachten, en lijkt het programma kapot terwijl er niets aan de hand is.
func (s *SimRadio) SetProfile(p modem.ChatProfile) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.prof.Name == p.Name {
		return
	}
	s.prof = p
	s.qso = nil // het lopende QSO opnieuw beginnen in het nieuwe profiel
}

type simIn struct {
	sim  *SimRadio
	stop chan struct{}
}

func (a *simIn) Start(dev string, cb func([]float64, int)) error {
	a.Stop()
	a.stop = make(chan struct{})
	go func(stop chan struct{}) {
		chunk := modem.FS / 10
		var chatQ []simAudio
		var samplePos int64
		rng := rand.New(rand.NewSource(7))
		tick := time.NewTicker(100 * time.Millisecond)
		defer tick.Stop()
		for {
			select {
			case <-stop:
				return
			case <-tick.C:
				{
					// doorlopende ruis met daarin de bursts van het gesimuleerde station;
					// alles op samplebasis zodat het signaal niet verspringt
					out := make([]float64, chunk)
					for i := range out {
						out[i] = rng.NormFloat64() * 0.012
					}
					if q := a.sim.qsoTick(); q != nil {
						for _, x := range q {
							x.at = samplePos + modem.FS/4
							chatQ = append(chatQ, x)
						}
					}
					var keep []simAudio
					for _, q := range chatQ {
						st := q.at - samplePos // begin t.o.v. deze chunk
						if st >= int64(chunk) {
							keep = append(keep, q)
							continue
						}
						from := 0
						if st > 0 {
							from = int(st)
						}
						n := 0
						for i := from; i < chunk && q.pos+n < len(q.data); i++ {
							out[i] += q.data[q.pos+n] * 0.05
							n++
						}
						q.pos += n
						q.at = samplePos + int64(chunk)
						if q.pos < len(q.data) {
							keep = append(keep, q)
						}
					}
					chatQ = keep
					samplePos += int64(chunk)
					cb(out, modem.FS)
					continue
				}
			}
		}
	}(a.stop)
	return nil
}

func (a *simIn) Stop() {
	if a.stop != nil {
		close(a.stop)
		a.stop = nil
	}
}

type simOut struct{}

func (simOut) Play(dev string, x []float64, stop <-chan struct{}) error {
	select {
	case <-stop:
	case <-time.After(time.Duration(float64(len(x)) / 48000 * float64(time.Second))):
	}
	return nil
}
func (simOut) Rate() int { return 48000 }

// ------------------------------------------------------------ chat in demo-modus
//
// In demo-modus draait er een volledig gesimuleerd tegenstation met een eigen
// KOGGE-CHAT-verbindingslaag. Het roept af en toe CQ, neemt verbindingen aan,
// beantwoordt tekstberichten en stuurt desgevraagd een foto. Zo is de chatmodus
// zonder transceiver en zonder tegenstation uit te proberen.

type simAudio struct {
	at   int64 // sample-index (in de stroom van simIn) waarop de audio begint
	data []float64
	pos  int
}

func nowSec() float64 { return float64(time.Now().UnixNano()) / 1e9 }

// --------------------------------------------------------------- demo-modus
//
// In demo-modus voeren twee gesimuleerde stations een compleet QSO: ze roepen
// CQ, verbinden, wisselen tekst uit en sturen een foto. De monitor luistert
// daar passief naar mee, precies zoals hij straks naar een online SDR luistert.
// Zo kun je het programma uitproberen zonder ontvanger.

type simStation struct {
	link *modem.ChatLink
	call string
	freq float64
}

type simDelivery struct {
	syms []int
	to   *simStation
	at   float64
}

type qsoSim struct {
	prof       modem.ChatProfile
	A, B       *simStation
	queue      []simDelivery
	txUntil    map[string]float64
	phase      int
	nextAt     float64
	reply      string
	antwoorden int // hoeveel berichten PD0DEMO al beantwoordde in dit gesprek
}

func newQsoSim(prof modem.ChatProfile) *qsoSim {
	mk := func(call, grid string, f float64) *simStation {
		cfg := modem.DefaultChatConfig()
		cfg.MyCall, cfg.MyGrid, cfg.Profile = call, grid, prof
		cfg.Tune()
		return &simStation{link: modem.NewChatLink(cfg), call: call, freq: f}
	}
	q := &qsoSim{prof: prof, txUntil: map[string]float64{}}
	q.A = mk("PE1DEMO", "JO22", 1180) // "jij"
	q.B = mk("PD0DEMO", "JO21", 1680)
	q.B.link.Events = func(e modem.ChatEvent) {
		if e.Kind == "message" && e.Message != nil && e.Message.Kind == modem.MsgText {
			q.reply = e.Message.Text
		}
	}
	q.nextAt = nowSec() + 4
	return q
}

// busy: een station wacht tot de ander klaar is met zenden.
func (q *qsoSim) busy(me *simStation) bool {
	now := nowSec()
	for call, t := range q.txUntil {
		if call != me.call && now < t {
			return true
		}
	}
	return false
}

// demoZinnen: het demogesprek in de taal van het scherm. PE1DEMO ("jij")
// groet en vraagt hoe hij binnenkomt, PD0DEMO antwoordt en vraagt naar de
// antenne, PE1DEMO rondt af, PD0DEMO groet terug. Alleen tekst: foto's zitten
// niet meer in KOGGE Chat (19-12-2026).
var demoZinnen = map[string][4]string{
	"nl": {"Goedemiddag! Hoe kom ik bij je binnen?",
		"Je komt hier prima binnen met de nieuwe modus. Wat voor antenne gebruik je?",
		"Een dipool voor 40 meter in de tuin. Bedankt voor het QSO, 73!",
		"Mooi! Ook bedankt, 73 en tot de volgende keer."},
	"en": {"Good afternoon! How are you receiving me?",
		"You come through fine here with the new mode. What antenna are you using?",
		"A 40 metre dipole in the garden. Thanks for the QSO, 73!",
		"Nice! Thanks too, 73 and until next time."},
	"de": {"Guten Tag! Wie komme ich bei dir an?",
		"Du kommst hier gut an mit der neuen Betriebsart. Welche Antenne benutzt du?",
		"Ein Dipol für 40 Meter im Garten. Danke für das QSO, 73!",
		"Schön! Danke ebenfalls, 73 und bis zum nächsten Mal."},
	"fr": {"Bonjour ! Comment me recevez-vous ?",
		"Je vous reçois très bien avec le nouveau mode. Quelle antenne utilisez-vous ?",
		"Un dipôle 40 mètres dans le jardin. Merci pour le QSO, 73 !",
		"Très bien ! Merci aussi, 73 et à la prochaine."},
	"es": {"¡Buenas tardes! ¿Cómo me recibes?",
		"Te recibo muy bien con el nuevo modo. ¿Qué antena usas?",
		"Un dipolo de 40 metros en el jardín. ¡Gracias por el QSO, 73!",
		"¡Estupendo! Gracias a ti, 73 y hasta la próxima."},
	"it": {"Buon pomeriggio! Come mi ricevi?",
		"Ti ricevo benissimo con il nuovo modo. Che antenna usi?",
		"Un dipolo per i 40 metri in giardino. Grazie per il QSO, 73!",
		"Ottimo! Grazie anche a te, 73 e alla prossima."},
}

func demoZin(i int) string {
	if z, ok := demoZinnen[huidigeTaal()]; ok {
		return z[i]
	}
	return demoZinnen["en"][i]
}

// script stuurt het gesprek: CQ, verbinden, twee keer heen en weer, afsluiten.
func (q *qsoSim) script(now float64) {
	// het tegenstation antwoordt op binnengekomen tekst: eerst met een
	// rapport en een vraag, daarna met een groet
	if q.reply != "" {
		q.reply = ""
		q.antwoorden++
		r := demoZin(1)
		if q.antwoorden > 1 {
			r = demoZin(3)
		}
		q.B.link.SendText(r)
		q.B.link.Kick(now)
	}
	if now < q.nextAt {
		return
	}
	switch q.phase {
	case 0: // PD0DEMO roept CQ
		q.antwoorden = 0
		q.B.link.ArmBeacon(now - 1)
		q.phase, q.nextAt = 1, now+12
	case 1: // PE1DEMO antwoordt
		if q.A.link.State() == modem.StIdle {
			q.A.link.Connect("PD0DEMO", "JO21", now)
			q.A.link.Kick(now)
		}
		q.phase, q.nextAt = 2, now+10
	case 2: // eerste bericht
		if q.A.link.State() == modem.StConnected && !q.A.link.Sending() {
			q.A.link.SendText(demoZin(0))
			q.A.link.Kick(now)
			q.phase, q.nextAt = 3, now+20
		} else {
			q.nextAt = now + 3
		}
	case 3: // afronden
		if q.A.link.State() == modem.StConnected && !q.A.link.Sending() && !q.B.link.Sending() {
			q.A.link.SendText(demoZin(2))
			q.A.link.Kick(now)
			q.phase, q.nextAt = 4, now+30
		} else {
			q.nextAt = now + 5
		}
	case 4: // verbreken en opnieuw beginnen
		if q.B.link.Sending() {
			q.nextAt = now + 5 // eerst de groet van het tegenstation laten aankomen
			return
		}
		q.A.link.Disconnect(now)
		q.A.link.Kick(now)
		q.phase, q.nextAt = 0, now+25
	}
}

// qsoTick levert de audio van het gesimuleerde QSO.
func (s *SimRadio) qsoTick() []simAudio {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.qso == nil {
		s.qso = newQsoSim(s.prof)
	}
	q := s.qso
	now := nowSec()

	// uitgestelde ontvangst: een burst komt pas aan als hij is afgelopen
	var keep []simDelivery
	for _, d := range q.queue {
		if now < d.at {
			keep = append(keep, d)
			continue
		}
		sig := modem.ModulateChat(q.prof, d.syms, 1500, modem.FS, 1)
		x := make([]float64, modem.FS/2+len(sig)+modem.FS/2)
		copy(x[modem.FS/2:], sig)
		sigma := math.Sqrt(0.5 / (math.Pow(10, -4.0/10) * 2500 / 6000))
		for i := range x {
			x[i] += s.rng.NormFloat64() * sigma
		}
		for _, c := range modem.FindBursts(x, q.prof, monScanLo, monScanHi, 1.4, 3) {
			if b := modem.DecodeBurst(x, q.prof, c); b != nil {
				d.to.link.OnBurst(b, now)
				break
			}
		}
	}
	q.queue = keep

	q.script(now)

	var out []simAudio
	for _, st := range []*simStation{q.A, q.B} {
		syms := st.link.Tick(now, q.busy(st))
		if syms == nil {
			continue
		}
		dur := float64(len(syms)) / q.prof.Baud()
		q.txUntil[st.call] = now + dur
		other := q.B
		if st == q.B {
			other = q.A
		}
		q.queue = append(q.queue, simDelivery{syms: syms, to: other, at: now + dur})
		out = append(out, simAudio{data: modem.ModulateChat(q.prof, syms, st.freq, modem.FS, 0.7)})
		if monDebug {
			log.Printf("sim: %s zendt %d symbolen (%.1f s) op %.0f Hz", st.call, len(syms), dur, st.freq)
		}
	}
	return out
}

// uniekeNamen maakt dubbele apparaatnamen onderscheidbaar: de tweede
// "USB Audio CODEC" heet "USB Audio CODEC (2)". Windows kapt namen af op 31
// tekens, zodat twee geluidskaarten dezelfde naam kunnen krijgen; dan koos het
// programma altijd de eerste. De volgorde blijft gelijk, dus de plaats in de
// lijst blijft het apparaatnummer.
func uniekeNamen(l []string) []string {
	tel := map[string]int{}
	for _, n := range l {
		tel[n]++
	}
	gezien := map[string]int{}
	uit := make([]string, len(l))
	for i, n := range l {
		gezien[n]++
		if tel[n] > 1 && gezien[n] > 1 {
			uit[i] = fmt.Sprintf("%s (%d)", n, gezien[n])
		} else {
			uit[i] = n
		}
	}
	return uit
}
