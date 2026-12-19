// KOGGE Monitor - meeluisteren met KOGGE Chat
// Copyright (c) 2026 Richard A. Hendriksen, PD3RAH
// Vrije software onder de MIT-licentie; zie het bestand LICENSE.

package modem

import "testing"

// Twee korte proefuitzendingen van hetzelfde station na elkaar: de monitor
// moet ze allebei tonen, niet de tweede als herhaling weggooien (19-12-2026).
func TestTweeProefuitzendingen(t *testing.T) {
	prof := ChatProfileByName("CHAT-W")
	cfg := DefaultChatConfig()
	cfg.MyCall, cfg.MyGrid, cfg.Profile = "PA3TEST", "JO22", prof
	cfg.Tune()
	zender := NewChatLink(cfg)
	m := NewMonitor()
	var teksten []string
	stuur := func(tekst string, metID bool) {
		if err := zender.StuurUitzending(PakProef(tekst), "tekst", 0, 1, -1, metID, 0); err != nil {
			t.Fatal(err)
		}
		for now := 0.0; now < 120 && zender.State() == StUitzending; now += 0.5 {
			syms := zender.Tick(now, false)
			if syms == nil {
				continue
			}
			sig := ModulateChat(prof, syms, 1000, FS, 1)
			x := make([]float64, FS/2+len(sig)+FS/2)
			copy(x[FS/2:], sig)
			for _, c := range FindBursts(x, prof, 250, 2500, 1.4, 3) {
				if b := DecodeBurst(x, prof, c); b != nil {
					if r := m.OnBurst(b, prof); r.Msg != nil && !r.Msg.Partial {
						teksten = append(teksten, r.Msg.Text)
					}
					break
				}
			}
		}
	}
	stuur("EERSTE PROEF PA3TEST", true)
	stuur("TWEEDE PROEF PA3TEST", true)
	stuur("DERDE ZONDER ID", false)
	if len(teksten) != 3 {
		t.Fatalf("ontvangen: %q, wil drie berichten", teksten)
	}
}
