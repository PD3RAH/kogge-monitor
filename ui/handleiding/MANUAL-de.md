# KOGGE Monitor — Anleitung (Beta)

KOGGE Monitor 1.1 · Richard A. Hendriksen, PD3RAH · https://koggemode.org

Andere Sprachen: [Nederlands](MANUAL-nl.md) · [English](MANUAL-en.md) · [Français](MANUAL-fr.md) · [Español](MANUAL-es.md)

Die Sprache des Programms wählst du oben (NL, EN, DE, FR, ES, IT) oder unter *Einstellungen → Sonstiges → Sprache*.

## 1. Was es ist

KOGGE Monitor hört bei KOGGE Chat mit. Du sendest mit KOGGE Chat und lässt den Monitor das Audio
eines Online-SDR (WebSDR, KiwiSDR, OpenWebRX) irgendwo anders auf der Welt auswerten. Jeder Burst,
den der SDR hört, wird dekodiert: der Kopf, die Datenblöcke und der Text. So siehst du
genau, was eine Gegenstation von deiner Aussendung empfangen würde, ohne dass eine zweite Station
in der Luft sein muss.

Du kannst den Monitor auch als Hörposten verwenden: Er hört dann alle, die mit KOGGE Chat in der
Luft sind, führt ein Hörlogbuch (SWL) und meldet auf Wunsch der Stationskarte, was er hört.

**Der Monitor sendet nie.** Er hat kein CAT und keine PTT und läuft ruhig neben KOGGE Chat auf
demselben Computer. Jedes Programm hat seinen eigenen Port und seine eigenen Einstellungen.

Der Monitor erkennt alle drei Profile von KOGGE Chat: breit (CHAT-W, 480 Hz), mittel (CHAT-M,
300 Hz) und schmal (CHAT-N, 187,5 Hz).

## 2. Installieren

1. Lade `KOGGE-Monitor-Setup-<Version>.exe` von koggemode.org oder der Release-Seite auf GitHub.
2. Meldet Windows *„Der Computer wurde durch Windows geschützt“* (SmartScreen)? Klicke auf
   **Weitere Informationen** und dann auf **Trotzdem ausführen**. Das Installationsprogramm ist
   noch nicht digital signiert.
3. Wähle die Sprache des Installationsprogramms (Englisch, Niederländisch, Deutsch, Französisch, Spanisch oder Italienisch) und klicke dann *Weiter → Annehmen → Installieren → Fertig stellen*.
4. Starte KOGGE Monitor über das Startmenü. Er öffnet sich in einem eigenen Fenster (einem Edge-
   oder Chrome-App-Fenster).

Eine Version für Chromebook (Linux) folgt in Kürze.

## 3. Erster Start

1. **Wer hört zu?** Wähle *Funkamateur* und gib dein Rufzeichen ein, oder wähle *Hörer (SWL)* und
   gib deine Hörernummer ein (zum Beispiel NL-12345). Als Funkamateur erscheinst du auf der Karte
   als `RUFZEICHEN/SDR`; das /SDR wird automatisch angehängt, damit jeder sieht, dass es ein
   Empfänger ist. Das gibst du einmal ein; ändern kannst du es später unter
   *Einstellungen → Hörposten → Ändern*.
2. **Einstellungen → Hörposten**: Locator und Dialfrequenz des **Online-SDR**, nicht deine eigenen
   (siehe Kapitel 5).
3. **Einstellungen → Audio**: der Eingang, auf dem der Ton des SDR ankommt (siehe Kapitel 4).

Erst einmal umschauen? Klicke oben auf **Demo**: Zwei simulierte Stationen führen eine Verbindung,
und du hörst mit. Dabei wird nichts gemeldet und nichts geloggt. Klicke noch einmal auf **Demo**,
um zurückzukehren. Der Monitor startet immer im normalen Betrieb.

## 4. Das Audio des SDR hereinholen

Es gibt fünf Wege. Die ersten beiden sind am einfachsten.

**1. Tab teilen** (nichts zu installieren). Öffne den Online-SDR in einem Tab desselben Browsers, in
dem der Monitor läuft. Drücke **SDR-Tab teilen…**, wähle diesen Tab und schalte im erscheinenden
Fenster *Tab-Audio teilen* ein. Beenden mit **Teilen beenden**.

**2. Über die Lautsprecher mithören.** Wähle als Eingang ein Gerät mit **[meeluisteren]** hinter dem
Namen, zum Beispiel *Lautsprecher (Realtek(R) Audio) [meeluisteren]*. Der Monitor hört dann genau,
was aus diesem Ausgang kommt, egal welches Programm es abspielt, und du hörst den SDR weiterhin
selbst. Spielt der SDR über Kopfhörer oder einen HDMI-Ausgang, wähle diesen. Bleibt es still, sieh
im Windows-Lautstärkemixer nach, welchen Ausgang der Browser nutzt, und wähle denselben.

**3. Stereomix.** Hat deine Soundkarte ihn, schalte ihn in den Windows-Soundeinstellungen ein und
wähle ihn als Eingang. Er nimmt allerdings den gesamten Ton des PCs auf.

**4. VB-Cable** (kostenloses virtuelles Audiokabel). Stelle in Windows die Ausgabe des Browsers auf
*CABLE Input* und wähle im Monitor *CABLE Output*. Der sauberste Weg. Willst du den SDR selbst hören,
schalte in Windows bei CABLE Input *Dieses Gerät als Wiedergabequelle verwenden* ein.

**5. WAV-Datei.** Nimm den SDR auf und drücke **WAV öffnen…**. Die ganze Datei wird in einem Durchgang
ausgewertet, etwa dreißigmal schneller als das Abspielen. Fast jede WAV funktioniert: 8, 16, 24
oder 32 Bit, Gleitkomma, A-law und mu-law, mono oder mehrkanalig, jede Abtastrate, bis 200 MB (gut eine halbe Stunde 48 kHz mono). Bei mehreren
Kanälen nimmt der Monitor den mit dem meisten Signal. MP3, FLAC, Opus, M4A und Ogg funktionieren
*nicht*: als WAV speichern. Nimm die ganze Aussendung auf, von vor dem ersten Ton bis nach dem
letzten; ein halber Burst wird von der Prüfung verworfen.

Der Block **Audio vom SDR** links zeigt den Pegel. Oben rechts zeigt eine Lampe *Signal da*, *still*
oder *kein Audio*. Halte den Pegel unter −18 dB, außerhalb des farbigen Teils der Anzeige; kommt er
dorthin, stelle die Lautstärke des SDR oder des Browsers leiser.

## 5. Der Hörposten: dieselbe Dialfrequenz

Das ist mit Abstand der häufigste Grund, warum nichts ankommt: **Stelle den Online-SDR auf genau
dieselbe Dialfrequenz wie KOGGE Chat, in USB.** Dann erscheint dein Signal im Monitor auf derselben
Audiofrequenz wie in KOGGE Chat. Liegt der SDR 2 kHz daneben, fällt dein Signal aus seinem Fenster,
und der Monitor hört nichts, auch wenn dein Signal auf dem Band glasklar ist.

Die Standard-Dials von KOGGE Chat (kHz, USB):

| Band | Dial | Band | Dial |
|---|---|---|---|
| 160 m | 1843,000 | 17 m | 18097,000 |
| 80 m | 3581,000 | 15 m | 21083,000 |
| 60 m | 5359,000 | 12 m | 24917,000 |
| 40 m | 7051,000 | 10 m | 28083,000 |
| 30 m | 10133,000 | 6 m | 50320,000 |
| 20 m | 14083,000 | 2 m | 144180,000 |
| 70 cm | 432070,000 | 23 cm | 1296600,000 |

Die Leiste **Hörposten** unter den Bändern:

- **Band** — wähle das Band; die Dialfrequenz springt auf den Standard von KOGGE Chat.
- **Locator** und **Dial** — des SDR. Drücke **Setzen** (oder Enter). Der Monitor hört nur Audio und
  weiß nicht, wo der SDR steht; diese Angaben nutzt er für Entfernungen, das Logbuch und die Karte.
- **★ Merken** — diesen SDR als Favoriten speichern. Danach wählst du ihn mit einem Klick in der
  Liste links, und Locator und Dial stimmen sofort.
- **SDR öffnen** — öffnet die Website des SDR (einzutragen unter *Einstellungen → Hörposten*).

Achtung: Hörst du über einen SDR in zum Beispiel Andorra, gib den Locator von Andorra ein, nicht
deinen eigenen.

## 6. Der Bildschirm

| Teil | Was du siehst |
|---|---|
| Obere Leiste | dein Hörposten, die UTC-Uhr, die Knöpfe **SDR-Tab teilen…**, **Demo**, **WAV öffnen…**, **Löschen**, **Einstellungen**, **Anleitung**, Feedback, Vollbild und Tag/Nacht. Darunter die Audioquelle, auf welchen Profilen gesucht wird, die Sprache und die Signallampe |
| Bandleiste | die Bänder, Helligkeit und Kontrast, die Farbpalette, **Spitze**, **2D/3D** und **Löschen** für den Wasserfall |
| Hörposten | Favoriten, Locator und Dial des SDR, **Setzen**, **★ Merken**, **SDR öffnen** |
| Wasserfall | das Audiospektrum von 250 bis 2500 Hz, mit der Spektrumkurve darüber (siehe Kapitel 7) Ziehe den unteren Rand, um ihn höher oder niedriger zu machen |
| Audio vom SDR | der Eingangspegel |
| Mithören | die Zähler (siehe Kapitel 8) |
| Mitgelesen | jede vollständig angekommene Nachricht. Mit **◀** vor der Überschrift klappst du die linke Spalte ein und gewinnst Platz; **▶** holt sie zurück |
| Empfangene Bursts | jede dekodierte Aussendung, die neueste oben (siehe Kapitel 8) |
| Jetzt in der Luft | wen die Stationskarte in der letzten halben Stunde senden sah, mit Band, Frequenz und Profil. Ein Klick stellt Band und Dial des Hörpostens so ein, dass die Station im Wasserfall liegt; stelle den Online-SDR danach von Hand auf das genannte Dial |
| Gehört | die Stationen, die der Monitor kennt; Klick für die Statistik |
| Hörlogbuch | jede gehörte Station, als CSV oder ADIF zu speichern (siehe Kapitel 10) |

**Suchen auf** (oben): Normalerweise sucht der Monitor auf allen drei Profilen. Weißt du, dass nur ein
Profil benutzt wird, wähle *nur breit*, *nur mittel* oder *nur schmal*; das spart Rechenarbeit auf
einem langsamen Computer.

## 7. Der Wasserfall

**Farbe ist Stärke**: Blau ist schwach, Orange und Gelb sind stark. Das gilt auch für die Wimpel und
die Listen.

Jeder empfangene Burst bekommt einen **Wimpel** mit Rufzeichen und Rapport (SNR in dB), in der Farbe
dieses Rapports. Ein Wimpel mit **rotem Rand** ist deine eigene Aussendung. Je älter, desto
blasser; nach zehn Minuten verschwindet er. In 2D markiert ein heller Streifen die Breite des
Bursts.

- **Hell** und **Kontrast** — stelle den Wasserfall auf das Rauschen des SDR ein.
- **Farbpalette** — Elfsteden, Spectrum, Feuer, Viridis (geeignet bei Farbenblindheit) oder Grau.
- **Spitze** — hält in der Spektrumkurve den höchsten Wert fest, praktisch, um ein schwaches Signal
  wiederzufinden.
- **Höher oder niedriger** — ziehe den kleinen Strich unten am Wasserfall. Ein *Doppelklick* darauf
  stellt die normale Höhe wieder her. Der Monitor merkt sich deine Wahl.
- **2D / 3D** — der 3D-Wasserfall zeigt das Spektrum als Landschaft: starke Signale sind Berge.
  *Ziehen* zum Drehen und Kippen, *Scrollen* zum Zoomen, *Doppelklick* für die Anfangsansicht. Mit
  **Höhe** bestimmst du, wie hoch die Berge werden. Der Monitor merkt sich deine Wahl.
- **Löschen** — leert den Wasserfall.

## 8. Was die Zahlen bedeuten

**Mithören**

| Zähler | Bedeutung |
|---|---|
| Profile | auf welchen Profilen gesucht wird (W, M, N) |
| Bursts empfangen | Aussendungen, deren Kopf dekodiert wurde |
| Köpfe gut | davon die Köpfe mit stimmender Prüfung (CRC). Sollte gleich der Zahl der Bursts sein |
| Datenblöcke | wie viele Blöcke gut und wie viele fehlerhaft ankamen. Fehlerhaft ist nicht verloren: KOGGE Chat wiederholt sie von selbst |
| Nachrichten vollständig | Nachrichten, die ganz angekommen sind |
| Letzter Burst | wie lange der letzte Burst her ist |
| Kandidaten verworfen | die Suche reagiert auch auf Rauschen; die Prüfung des Kopfes wirft das wieder heraus. Tausende pro Viertelstunde sind normal und sagen nichts über den Empfang |

**Empfangene Bursts** — pro Aussendung:

| Spalte | Bedeutung |
|---|---|
| UTC | Zeitpunkt |
| Mod | Profil: W (breit), M (mittel) oder N (schmal) |
| Hz | Audiofrequenz des Bursts |
| SNR | Signal-Rausch-Verhältnis in dB; die Farbe folgt der Stärke |
| Typ | CQ, Verbinden, Nachricht, Bestätigung und so weiter |
| Von / An | Rufzeichen; ein Stern ★ ist deine eigene Station |
| Stufe | die Schutzstufe: wie viel Fehlerkorrektur der Burst enthielt |
| Blöcke | gute Datenblöcke / gesamt |
| Was drin stand | kurze Zusammenfassung des Inhalts |

Mit **nur meine** bleiben nur deine eigenen Aussendungen übrig. **Löschen** leert die Liste; das
Hörlogbuch und die Statistik bleiben erhalten.

## 9. Rufzeichen

KOGGE Chat überträgt Rufzeichen als kurzen Schlüssel; das vollständige Rufzeichen steht in der
ersten Nachricht einer Verbindung. Verpasst der Monitor diese Nachricht, zeigt er den Schlüssel als
`#XXXX`. Gib das Rufzeichen unter **Rufzeichen hinzufügen** ein und drücke **Verknüpfen**: Von da an
erkennt der Monitor es.

## 10. Hörlogbuch und Statistik

Jede Station, die mit lesbarem Rufzeichen durchkommt, kommt ins **Hörlogbuch**: eine Zeile pro
Station, Band und Hörposten je fünf Minuten, damit es ein Logbuch bleibt und keine Aufzeichnung.
Mit **CSV** oder **ADIF** speicherst du das Logbuch. Das ADIF folgt ADIF 3, mit `SWL=Y` und deinem
Hörposten als `STATION_CALLSIGN`, sodass du es in dein eigenes Logprogramm einlesen kannst.

Klicke unter **Gehört** auf **Statistik** (oder auf eine Station) für eine Übersicht pro Station:
Anzahl Bursts, bester und mittlerer SNR, Bänder, Profile, die größte Entfernung zu deinem
Hörposten und wann die Station zuerst und zuletzt gehört wurde. **Auf null** beginnt die Statistik
von vorn.

Demostationen und was aus einer WAV-Datei kommt, werden weder geloggt noch gezählt.

## 11. Auf der Karte: KOGGE Spot

Schalte unter *Einstellungen → Hörposten* **An KOGGE Spot melden, was dieser Empfänger hört** ein.
Jede Station, die mit lesbarem Rufzeichen durchkommt, wird dann an die Stationskarte auf
https://koggemode.org/spot/ gemeldet. Dort erscheint eine Linie vom Sender zu deinem Hörposten.
Gerade mit einem weit entfernten SDR ist das nützlich: Du siehst Pfade, ohne dass jemand anderes
mit KOGGE in der Luft sein muss.

Dafür müssen Locator und Dialfrequenz des SDR stimmen, sonst landet die Meldung am falschen Ort oder
auf der falschen Frequenz. Mit **Testmeldung senden** prüfst du, ob Meldungen ankommen. Die Adresse
des Meldeservers und einen Schlüssel musst du normalerweise nicht ändern.

## 12. Einstellungen

| Reiter | Was |
|---|---|
| Hörposten | wer zuhört, Melden an die Karte, Locator, Dialfrequenz und Website des SDR, der Meldeserver |
| Audio | der Eingang, mit Erklärung der fünf Wege |
| Sonstiges | Sprache, der **Störaustaster**, und ob der Monitor meldet, dass eine neue Version bereitsteht |

Der **Störaustaster** unterdrückt kurze, harte Impulse (Gewitter, Schaltnetzteile) vor dem
Dekodieren. Bei einem sauberen Signal macht er wenig Unterschied, auf einem vollen Band manchmal
viel. Er ist standardmäßig eingeschaltet.

**Neue Version.** Einmal am Tag holt der Monitor eine kleine Datei von koggemode.org, um zu sehen, ob
es eine neuere Version gibt. Es wird nichts gesendet. Steht eine bereit, erscheint oben rechts eine
Leiste mit **Herunterladen** und **Später**. Gibt es Neuigkeiten auf der Website, färbt sich der
Knopf **Neuigkeiten** orange.

## 13. Wenn nichts ankommt

1. **Steht der SDR auf derselben Dialfrequenz wie KOGGE Chat, in USB?** Das ist in neun von zehn
   Fällen die Ursache (siehe Kapitel 5).
2. **Bewegt sich die Pegelanzeige?** Wenn nicht, kommt kein Audio an: Wähle einen anderen Eingang
   oder teile den Tab erneut (Kapitel 4).
3. **Du siehst dein Signal im Wasserfall, aber keinen Burst?** Dann ist das Signal beim SDR zu
   schwach oder liegt außerhalb des Durchlassbereichs des SDR (meist 0 bis 3 kHz Audio). Versuche
   einen näheren SDR oder das schmale Profil.
4. **Steht *Suchen auf* auf einem Profil?** Stelle es auf *alle Profile*.
5. **Eine WAV-Datei bringt nichts?** Nimm die ganze Aussendung auf und speichere als WAV (nicht MP3).

## 14. Dateien

| Was | Wo |
|---|---|
| Einstellungen | `%APPDATA%\KOGGEMonitor\config.json` |
| Statistik | `%APPDATA%\KOGGEMonitor\statistiek.json` |
| Protokolldatei des Programms | `%APPDATA%\KOGGEMonitor\kogge.log` |
| Hörlogbuch | `Dokumente\KOGGE Monitor\swl-logboek.jsonl` |

Einen Pfad mit `%APPDATA%` fügst du einfach in die Adressleiste des Explorers ein.

**Wenn das Programm hängt.** Es gibt einen Wächter. Reagiert der Kern länger als sechs Sekunden
nicht, erscheint oben ein roter Balken (*Keine Verbindung zum Programm*), und der Monitor schreibt
in `kogge.log` genau auf, wo er in diesem Moment stand. Schicke diese Datei mit, wenn du es
meldest. Bleibt der rote Balken stehen, laufen die Zahlen nach **Strg+R** aber weiter, lag es am
Fenster und nicht am Programm.

## 15. Feedback und Hilfe

Läuft etwas schief, oder hast du eine Idee? Klicke oben auf das **Feedback-Symbol** (die
Sprechblase): Es öffnet das Feedback-Formular auf koggemode.org. Nenne die Version (unten im
Bildschirm), welchen SDR du benutzt und was passiert ist.

- Website: https://koggemode.org
- Quellcode: https://github.com/PD3RAH/kogge-monitor
- Facebook-Gruppe: https://www.facebook.com/groups/koggechat/

KOGGE Monitor ist freie Software unter der MIT-Lizenz, ohne jede Gewährleistung. Die technische
Beschreibung der Betriebsart steht in `SPEC.md` im Installationsordner.
