# KOGGE Monitor — handleiding (bèta)

KOGGE Monitor 1.1 · Richard A. Hendriksen, PD3RAH · https://koggemode.org

Andere talen: [English](MANUAL-en.md) · [Deutsch](MANUAL-de.md) · [Français](MANUAL-fr.md) · [Español](MANUAL-es.md)

De taal van het programma kies je bovenin (NL, EN, DE, FR, ES, IT) of onder *Instellingen → Overig → Taal*.

## 1. Wat het is

KOGGE Monitor luistert mee met KOGGE Chat. Je zendt met KOGGE Chat en laat de Monitor de audio
van een online SDR (WebSDR, KiwiSDR, OpenWebRX) uitlezen, ergens anders in de wereld. Elke burst
die de SDR hoort, wordt gedecodeerd: de kop, de datablokken en de tekst. Zo zie je
precies wat een tegenstation van jouw uitzending zou ontvangen, zonder dat er een tweede station
in de lucht hoeft te zijn.

Je kunt de Monitor ook gebruiken als luisterpost: hij hoort dan iedereen die met KOGGE Chat in de
lucht is, houdt een luisterlogboek (SWL) bij en meldt desgewenst op de stationskaart wat hij hoort.

**De Monitor zendt nooit.** Hij heeft geen CAT en geen PTT, en draait rustig naast KOGGE Chat op
dezelfde computer. Elk programma heeft zijn eigen poort en zijn eigen instellingen.

De Monitor herkent alle drie de profielen van KOGGE Chat: breed (CHAT-W, 480 Hz),
midden (CHAT-M, 300 Hz) en smal (CHAT-N, 187,5 Hz).

## 2. Installeren

1. Download `KOGGE-Monitor-Setup-<versie>.exe` van koggemode.org of de releasepagina op GitHub.
2. Zegt Windows *"Uw pc wordt beschermd"* (SmartScreen)? Klik op **Meer informatie** en dan op
   **Toch uitvoeren**. Het installatieprogramma is nog niet digitaal ondertekend.
3. Kies de taal van het installatieprogramma (Engels, Nederlands, Duits, Frans, Spaans of Italiaans) en klik dan *Volgende → Akkoord → Installeren → Voltooien*.
4. Start KOGGE Monitor via het Startmenu. Het opent in een eigen venster (een Edge- of
   Chrome-appvenster).

Een versie voor Chromebook (Linux) volgt binnenkort.

## 3. Eerste start

1. **Wie luistert er?** Kies *Zendamateur* en vul je roepnaam in, of kies *Luisteraar (SWL)* en vul
   je luisternummer in (bijvoorbeeld NL-12345). Als zendamateur verschijn je op de kaart als
   `ROEPNAAM/SDR`; die /SDR komt er vanzelf achter, zodat iedereen ziet dat het een ontvanger is.
   Dit vul je één keer in; wijzigen kan later onder *Instellingen → Luisterpost → Wijzigen*.
2. **Instellingen → Luisterpost**: de locator en de dialfrequentie van de **online SDR**, niet van
   jezelf (zie hoofdstuk 5).
3. **Instellingen → Audio**: de ingang waarop de klank van de SDR binnenkomt (zie hoofdstuk 4).

Eerst rondkijken? Klik bovenin op **Demo**: twee gesimuleerde stations voeren een verbinding en
jij luistert mee. Er wordt dan niets gemeld en niets gelogd. Klik nog eens op **Demo** om terug te
gaan. De Monitor start altijd in de gewone stand.

## 4. De audio van de SDR naar binnen krijgen

Er zijn vijf wegen. De eerste twee zijn het eenvoudigst.

**1. Tabblad delen** (niets te installeren). Open de online SDR in een tabblad van dezelfde browser
waarin de Monitor draait. Druk op **SDR-tabblad delen**, kies dat tabblad en zet in het venster dat
verschijnt *Audio van tabblad delen* aan. Stoppen doe je met **Delen stoppen**.

**2. Meeluisteren met je luidsprekers.** Kies als ingang een apparaat met **[meeluisteren]** achter
de naam, bijvoorbeeld *Luidsprekers (Realtek(R) Audio) [meeluisteren]*. De Monitor hoort dan
precies wat er uit die uitgang komt, ongeacht welk programma het afspeelt, en jij hoort de SDR
gewoon mee. Speelt de SDR op je koptelefoon of een HDMI-uitgang, kies dan die. Blijft het stil,
kijk dan in de Windows-volumemixer op welke uitgang de browser speelt en kies dezelfde.

**3. Stereo Mix.** Heeft je geluidskaart die, zet hem aan in het geluidsmenu van Windows en kies hem
als ingang. Hij pikt wel al het geluid van de pc op.

**4. VB-Cable** (gratis virtuele geluidskabel). Zet in Windows de uitvoer van de browser op
*CABLE Input* en kies in de Monitor *CABLE Output*. De schoonste weg. Wil je de SDR zelf horen,
zet dan in Windows bij CABLE Input *Luisteren naar dit apparaat* aan.

**5. WAV-bestand.** Neem de SDR op en druk op **WAV openen…**. Het hele bestand wordt in één keer
nagelopen, ongeveer dertig keer sneller dan afspelen. Vrijwel elke WAV gaat erin: 8, 16, 24 of
32 bits, drijvende komma, A-law en mu-law, mono of meerkanaals, elke samplerate, tot 200 MB (ruim een half uur 48 kHz mono). Bij meer kanalen
neemt de Monitor het kanaal met het meeste signaal. MP3, FLAC, Opus, M4A en Ogg gaan er níet in:
sla op als WAV. Neem de hele uitzending op, van vóór de eerste toon tot ná de laatste; een halve
burst wordt door de controle weggegooid.

Het blok **Audio van de SDR** links laat het niveau zien. Rechtsboven staat een lampje: *signaal
binnen*, *stil* of *geen audio*. Houd het niveau onder −18 dB, uit het gekleurde deel van de
meter; komt hij daarin, zet dan het volume van de SDR of de browser lager.

## 5. De luisterpost: dezelfde dialfrequentie

Dit is veruit de meest voorkomende reden dat er niets binnenkomt: **zet de online SDR op precies
dezelfde dialfrequentie als KOGGE Chat, in USB.** Dan staat jouw signaal in de Monitor op dezelfde
audiofrequentie als in KOGGE Chat. Staat de SDR 2 kHz verkeerd, dan valt je signaal buiten het
venster en hoort de Monitor niets, ook al is je signaal op de band kraakhelder.

De standaarddials van KOGGE Chat (kHz, USB):

| Band | Dial | Band | Dial |
|---|---|---|---|
| 160 m | 1843,000 | 17 m | 18097,000 |
| 80 m | 3581,000 | 15 m | 21083,000 |
| 60 m | 5359,000 | 12 m | 24917,000 |
| 40 m | 7051,000 | 10 m | 28083,000 |
| 30 m | 10133,000 | 6 m | 50320,000 |
| 20 m | 14083,000 | 2 m | 144180,000 |
| 70 cm | 432070,000 | 23 cm | 1296600,000 |

De balk **Luisterpost** onder de banden:

- **Band** — kies de band; de dialfrequentie springt naar de standaard van KOGGE Chat.
- **locator** en **dial** — van de SDR. Druk op **Zet** (of Enter). De Monitor hoort alleen audio
  en weet zelf niet waar de SDR staat; deze gegevens gebruikt hij voor de afstand, het logboek en
  de kaart.
- **★ Bewaar** — bewaar deze SDR als favoriet. Daarna kies je hem met één klik in de lijst links,
  en staan locator en dial meteen goed.
- **Open SDR** — opent de website van de SDR (in te vullen onder *Instellingen → Luisterpost*).

Let op: luister je via een SDR in bijvoorbeeld Andorra, vul dan de locator van Andorra in, niet
die van jezelf.

## 6. Het scherm

| Deel | Wat je ziet |
|---|---|
| Bovenbalk | je luisterpost, de UTC-klok, de knoppen **SDR-tabblad delen**, **Demo**, **WAV openen…**, **Wissen**, **Instellingen**, **Handleiding**, feedback, volledig scherm en dag/nacht. Daaronder de audiobron, op welke profielen gezocht wordt, de taal en het signaallampje |
| Bandbalk | de banden, helderheid en contrast, het kleurenpalet, **Piek**, **2D/3D** en **Wissen** voor de waterval |
| Luisterpost | favorieten, locator en dial van de SDR, **Zet**, **★ Bewaar**, **Open SDR** |
| Waterval | het audiospectrum van 250 tot 2500 Hz, met de spectrumcurve erboven (zie hoofdstuk 7) Sleep de onderrand om hem hoger of lager te maken |
| Audio van de SDR | het ingangsniveau |
| Meeluisteren | de tellers (zie hoofdstuk 8) |
| Meegelezen | elk bericht dat compleet binnenkwam. Met **◀** voor de kop klap je de linkerkolom in, zodat er meer ruimte is; met **▶** komt hij terug |
| Opgevangen bursts | elke gedecodeerde uitzending, nieuwste bovenaan (zie hoofdstuk 8) |
| Nu in de lucht | wie de stationskaart het afgelopen halfuur zag zenden, met band, frequentie en profiel. Een klik zet band en dial van de luisterpost zo dat het station in de waterval valt; zet de online SDR daarna met de hand op de genoemde dial |
| Gehoord | de stations die de Monitor kent; klik voor de statistiek |
| Luisterlogboek | elk gehoord station, te bewaren als CSV of ADIF (zie hoofdstuk 10) |

**Zoeken op** (bovenin): normaal zoekt de Monitor op alle drie de profielen. Weet je dat er alleen
in één profiel gezonden wordt, kies dan *alleen breed*, *alleen midden* of *alleen smal*; dat
scheelt rekenwerk op een trage computer.

## 7. De waterval

**Kleur is sterkte**: blauw is zwak, oranje en geel zijn sterk. Dat geldt ook voor de wimpels en de
lijsten.

Elke opgevangen burst krijgt een **wimpel** met roepnaam en rapport (SNR in dB), in de kleur van
dat rapport. Een wimpel met een **rode rand** is je eigen uitzending. Hoe ouder, hoe vager; na tien
minuten verdwijnt hij. In 2D markeert een lichte baan de breedte van de burst.

- **Helder** en **Contrast** — stel de waterval in op de ruis van de SDR.
- **Kleurenpalet** — Elfsteden, Spectrum, Vuur, Viridis (geschikt bij kleurenblindheid) of Grijs.
- **Piek** — houdt in de spectrumcurve de hoogste waarde vast, handig om een zwak signaal terug te
  vinden.
- **Hoger of lager** — sleep het streepje onderaan de waterval. *Dubbelklik* erop zet de gewone hoogte
  terug. De Monitor onthoudt je keuze.
- **2D / 3D** — de 3D-waterval toont het spectrum als landschap: sterke signalen zijn bergen.
  *Sleep* om te draaien en te kantelen, *scroll* om in of uit te zoomen, *dubbelklik* voor de
  beginstand. Met **Hoogte** bepaal je hoe hoog de bergen worden. De Monitor onthoudt je keuze.
- **Wissen** — maakt de waterval leeg.

## 8. Wat de cijfers betekenen

**Meeluisteren**

| Teller | Betekenis |
|---|---|
| Profielen | op welke profielen gezocht wordt (W, M, N) |
| Bursts opgevangen | uitzendingen waarvan de kop is gedecodeerd |
| Koppen goed | daarvan de koppen met een kloppende controle (CRC). Hoort gelijk te zijn aan het aantal bursts |
| Datablokken | hoeveel blokken goed en hoeveel fout aankwamen. Fout is niet verloren: KOGGE Chat herhaalt ze vanzelf |
| Berichten compleet | berichten die helemaal binnen zijn |
| Laatste burst | hoe lang geleden de laatste burst binnenkwam |
| Kandidaten verworpen | de zoeker reageert ook op ruis; de controle van de kop gooit dat er weer uit. Duizenden per kwartier is normaal en zegt niets over de ontvangst |

**Opgevangen bursts** — per uitzending:

| Kolom | Betekenis |
|---|---|
| UTC | tijdstip |
| Mod | profiel: W (breed), M (midden) of N (smal) |
| Hz | audiofrequentie van de burst |
| SNR | signaal-ruisverhouding in dB; de kleur volgt de sterkte |
| Type | CQ, verbinden, bericht, bevestiging, enzovoort |
| Van / Aan | roepnamen; een ster ★ is jouw eigen station |
| Niv | het beschermingsniveau: hoeveel foutcorrectie er in de burst zat |
| Blokken | goede datablokken / totaal |
| Wat erin stond | korte samenvatting van de inhoud |

Met **alleen die van mij** blijven alleen je eigen uitzendingen over. **Wissen** maakt de lijst
leeg; het luisterlogboek en de statistiek blijven staan.

## 9. Roepnamen

Roepnamen gaan bij KOGGE Chat als korte sleutel over de lucht; de volledige roepnaam staat in het
eerste bericht van een verbinding. Hoort de Monitor dat bericht niet, dan toont hij de sleutel als
`#XXXX`. Vul de roepnaam in bij **Roepnaam toevoegen** en druk op **Koppel**: voortaan herkent de
Monitor hem.

## 10. Luisterlogboek en statistiek

Elk station dat met een leesbare roepnaam doorkomt, komt in het **luisterlogboek**: één regel per
station, band en luisterpost per vijf minuten, zodat het een logboek blijft en geen opname. Met
**CSV** of **ADIF** bewaar je het logboek. De ADIF volgt ADIF 3, met `SWL=Y` en je luisterpost als
`STATION_CALLSIGN`, zodat je het in je eigen logprogramma kunt inlezen.

Klik bij **Gehoord** op **Statistiek** (of op een station) voor een overzicht per station: aantal
bursts, beste en gemiddelde SNR, banden, profielen, de grootste afstand tot je luisterpost, en
wanneer het station voor het eerst en het laatst gehoord is. **Op nul** begint de statistiek
opnieuw.

Demostations en wat uit een WAV-bestand komt, worden niet gelogd en niet geteld.

## 11. Op de kaart: KOGGE Spot

Zet onder *Instellingen → Luisterpost* **Meld aan KOGGE Spot wat deze ontvanger hoort** aan. Elk
station dat hier met een leesbare roepnaam doorkomt, gaat dan als melding naar de stationskaart op
https://koggemode.org/spot/. Daar verschijnt een lijn van de zender naar jouw luisterpost.
Juist met een SDR ver weg is dat nuttig: dan zie je paden zonder dat er iemand anders met KOGGE in
de lucht hoeft te zijn.

Daarvoor moeten de locator en de dialfrequentie van de SDR kloppen; anders staat de melding op de
verkeerde plek of frequentie. Met **Proefmelding versturen** controleer je of de melding aankomt.
Het adres van het meldpunt en een eventuele sleutel hoef je normaal niet te veranderen.

## 12. Instellingen

| Tabblad | Wat |
|---|---|
| Luisterpost | wie er luistert, melden op de kaart, locator, dialfrequentie en website van de SDR, het meldpunt |
| Audio | de ingang, met uitleg over de vijf wegen |
| Overig | taal, de **stoorpulsblanker**, en of de Monitor meldt dat er een nieuwe versie klaarstaat |

De **stoorpulsblanker** drukt korte, harde pulsen weg (onweer, schakelende voedingen) voordat er
gedecodeerd wordt. Bij een schoon signaal maakt hij weinig verschil, bij een drukke band soms
veel. Hij staat standaard aan.

**Nieuwe versie.** Eens per dag haalt de Monitor één klein bestandje van koggemode.org om te zien
of er een nieuwere versie is. Er gaat niets heen. Staat er een klaar, dan verschijnt er rechtsboven
een balk met **Ophalen** en **Later**. Is er nieuws op de website, dan kleurt de knop **Nieuws**
oranje.

## 13. Als er niets binnenkomt

1. **Staat de SDR op dezelfde dialfrequentie als KOGGE Chat, in USB?** Dat is de oorzaak in negen
   van de tien gevallen (zie hoofdstuk 5).
2. **Beweegt de niveaumeter?** Zo niet, dan komt er geen audio binnen: kies een andere ingang of
   deel het tabblad opnieuw (hoofdstuk 4).
3. **Zie je je signaal in de waterval, maar komt er geen burst?** Dan is het signaal te zwak bij de
   SDR, of valt het buiten de doorlaatband van de SDR (meestal 0 tot 3 kHz audio). Probeer een SDR
   dichterbij, of het smalle profiel.
4. **Staat *Zoeken op* op één profiel?** Zet het op *alle profielen*.
5. **Een WAV-bestand geeft niets?** Neem de hele uitzending op, en sla op als WAV (geen MP3).

## 14. Bestanden

| Wat | Waar |
|---|---|
| Instellingen | `%APPDATA%\KOGGEMonitor\config.json` |
| Statistiek | `%APPDATA%\KOGGEMonitor\statistiek.json` |
| Logbestand van het programma | `%APPDATA%\KOGGEMonitor\kogge.log` |
| Luisterlogboek | `Documenten\KOGGE Monitor\swl-logboek.jsonl` |

Plak een pad met `%APPDATA%` gewoon in de adresbalk van de Verkenner.

**Als het programma vastloopt.** Er zit een bewaker in. Reageert de kern meer dan zes seconden
niet, dan verschijnt bovenin een rode balk (*Geen verbinding met het programma*) en schrijft de
Monitor in `kogge.log` precies op waar hij op dat moment stond. Stuur dat bestand mee als je het
meldt. Blijft de rode balk staan maar lopen de getallen door na **Ctrl+R**, dan lag het aan het
venster en niet aan het programma.

## 15. Feedback en hulp

Gaat er iets mis, of heb je een idee? Klik bovenin op het **feedbackpictogram** (het
spraakwolkje): dat opent het feedbackformulier op koggemode.org. Vermeld de versie (onderin het
scherm), welke SDR je gebruikt en wat er gebeurde.

- Website: https://koggemode.org
- Broncode: https://github.com/PD3RAH/kogge-monitor
- Facebookgroep: https://www.facebook.com/groups/koggechat/

KOGGE Monitor is vrije software onder de MIT-licentie, zonder enige garantie. De technische
beschrijving van de modus staat in `SPEC.md` in de installatiemap.
