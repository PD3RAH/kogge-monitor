# KOGGE Monitor — bèta

> **⚠ BÈTA.** KOGGE Monitor 1.0 werkt, maar is nieuw. Meld wat je tegenkomt (zie
> [Terugmelden](#terugmelden)). Voorlopig alleen voor Windows; een versie voor Chromebook (Linux) volgt.

**KOGGE Monitor** luistert mee met [KOGGE Chat](https://github.com/PD3RAH/kogge-chat). Je zendt
met KOGGE Chat en laat de Monitor de audio van een online SDR (WebSDR, KiwiSDR, OpenWebRX) ergens
anders in de wereld uitlezen. Elke burst die de SDR hoort, wordt gedecodeerd — kop, datablokken en
tekst — zodat je precies ziet wat een ander station van jouw uitzending ontvangt, zonder dat er
iemand anders in de lucht hoeft te zijn.

**De Monitor zendt nooit.** Hij heeft geen CAT en geen PTT en draait rustig naast KOGGE Chat op
dezelfde computer.

![KOGGE Monitor in de demo: twee gesimuleerde stations maken een verbinding](docs/images/main.png)

- **Hoor jezelf.** Zet een online SDR op dezelfde dialfrequentie, in USB, en zie je eigen bursts binnenkomen.
- **Luisterpost.** Hoort iedereen die met KOGGE Chat in de lucht is, houdt een luisterlogboek bij (SWL, CSV/ADIF) en meldt, als je dat aanzet, wat hij hoort op de stationskaart.
- **Alle drie de profielen tegelijk:** CHAT-W (480 Hz), CHAT-M (300 Hz) en CHAT-N (187,5 Hz), over de hele doorlaatband.
- **Vijf manieren om de SDR-audio binnen te halen:** een browsertabblad delen, meeluisteren met je luidsprekers, Stereo Mix, VB-Cable, of een WAV-opname openen (tot 200 MB).
- **Waterval in 2D en 3D**, met wimpels per station in de kleur van het rapport.
- **Nu in de lucht:** wie de stationskaart zag zenden; één klik zet band en dial goed.
- **Zes talen:** Nederlands, English, Deutsch, Français, Español, Italiano.
- **Demo-modus:** twee gesimuleerde stations voeren een verbinding, zodat je ziet hoe het werkt.

Website: **[koggemode.org](https://koggemode.org)** · English: [README.md](README.md)

## Downloaden en installeren

**Nodig:** Windows 10 of 11 (64-bit) en Microsoft Edge of Google Chrome.

1. Download `KOGGE-Monitor-Setup-1.0.1.exe` bij **[Releases](../../releases)**.
2. *(Optioneel)* controleer de download in PowerShell:
   `Get-FileHash .\KOGGE-Monitor-Setup-1.0.1.exe -Algorithm SHA256` en vergelijk met de SHA-256 bij de release.
3. Dubbelklik het installatieprogramma. Zegt Windows *"Uw pc is beschermd"* (SmartScreen)? Klik op
   **Meer info** en dan **Toch uitvoeren**; het programma is nog niet digitaal ondertekend.
4. Kies je taal en klik *Volgende → Akkoord → Installeren → Voltooien*.

   ![Taalkeuze](docs/images/install-0-language.png)
   ![Welkomstscherm](docs/images/install-3-welcome.png)
   ![Licentie](docs/images/install-4-licence.png)
   ![Installatiemap](docs/images/install-5-folder.png)
   ![Installatie voltooid](docs/images/install-6-finish.png)
5. Start **KOGGE Monitor** via het Startmenu of de snelkoppeling op het bureaublad.

## Eerste start

1. **Wie luistert er?** Je roepnaam (je staat op de kaart als `ROEPNAAM/SDR`) of je luisternummer (SWL).
2. **Instellingen → Luisterpost:** de locator en dialfrequentie van de **online SDR**, niet die van jezelf.
3. **Instellingen → Audio:** de ingang waarop het geluid van de SDR binnenkomt.

De meest voorkomende reden dat er niets binnenkomt: **zet de SDR op precies dezelfde dialfrequentie
als KOGGE Chat, in USB** — bijvoorbeeld 7051,000 kHz op 40 m of 14083,000 kHz op 20 m.

## Handleiding

**[Nederlands](ui/handleiding/MANUAL-nl.md)** · [English](ui/handleiding/MANUAL-en.md) ·
[Deutsch](ui/handleiding/MANUAL-de.md) · [Français](ui/handleiding/MANUAL-fr.md) ·
[Español](ui/handleiding/MANUAL-es.md). De handleiding zit ook in het programma (knop **Uitleg**).

## Plaatjes

| 2D-waterval | 3D-waterval |
|---|---|
| ![2D](docs/images/main.png) | ![3D](docs/images/main-3d.png) |

![Instellingen: luisterpost](docs/images/settings.png)

De plaatjes zijn gemaakt in de demo-modus met testroepnamen.

## Terugmelden

- **Fouten en ideeën:** open een [issue](../../issues), met de versie, de gebruikte SDR en zo
  mogelijk `kogge.log` uit `%APPDATA%\KOGGEMonitor`.
- **E-mail:** feedback@koggemode.org
- **In het programma:** de knop met het tekstballonnetje bovenaan.

## Privacy

Geen telemetrie, geen account. Eens per dag kijkt de Monitor op koggemode.org of er een nieuwe
versie is, en het paneel *Nu in de lucht* haalt de kaartgegevens op; daarbij gaat niets van jou mee.
Melden op de stationskaart staat **uit** tot je het zelf aanzet. Zie
<https://koggemode.org/privacy.html>.

## Licentie

MIT — © 2026 Richard A. Hendriksen, PD3RAH. Zie [LICENSE](LICENSE) (Nederlandse vertaling:
[LICENSE.nl.txt](LICENSE.nl.txt)).
