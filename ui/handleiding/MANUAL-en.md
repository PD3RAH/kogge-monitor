# KOGGE Monitor — manual (beta)

KOGGE Monitor 1.1 · Richard A. Hendriksen, PD3RAH · https://koggemode.org

Other languages: [Nederlands](MANUAL-nl.md) · [Deutsch](MANUAL-de.md) · [Français](MANUAL-fr.md) · [Español](MANUAL-es.md)

Choose the program language at the top (NL, EN, DE, FR, ES, IT) or under *Settings → Other → Language*.

## 1. What it is

KOGGE Monitor listens along with KOGGE Chat. You transmit with KOGGE Chat and let the Monitor
decode the audio of an online SDR (WebSDR, KiwiSDR, OpenWebRX) somewhere else in the world. Every
burst the SDR hears is decoded: the header, the data blocks and the text. So you see
exactly what another station would receive from your transmission, without needing a second
station on the air.

You can also use the Monitor as a listening post: it then hears everyone on the air with KOGGE
Chat, keeps a listening log (SWL) and, if you want, reports what it hears to the station map.

**The Monitor never transmits.** It has no CAT and no PTT, and runs quietly next to KOGGE Chat on
the same computer. Each program has its own port and its own settings.

The Monitor recognises all three KOGGE Chat profiles: wide (CHAT-W, 480 Hz), medium (CHAT-M,
300 Hz) and narrow (CHAT-N, 187.5 Hz).

## 2. Installing

1. Download `KOGGE-Monitor-Setup-<version>.exe` from koggemode.org or the release page on GitHub.
2. Does Windows say *"Windows protected your PC"* (SmartScreen)? Click **More info** and then
   **Run anyway**. The installer is not digitally signed yet.
3. Choose the installer language (English, Dutch, German, French, Spanish or Italian), then click *Next → I Agree → Install → Finish*.
4. Start KOGGE Monitor from the Start menu. It opens in its own window (an Edge or Chrome app
   window).

A version for Chromebook (Linux) will follow soon.

## 3. First start

1. **Who is listening?** Choose *Radio amateur* and enter your call sign, or choose *Listener (SWL)*
   and enter your listener number (for example NL-12345). As a radio amateur you appear on the map
   as `CALLSIGN/SDR`; the /SDR is added automatically, so everyone can see it is a receiver.
   You enter this once; you can change it later under *Settings → Listening post → Change*.
2. **Settings → Listening post**: the locator and the dial frequency of the **online SDR**, not
   your own (see chapter 5).
3. **Settings → Audio**: the input on which the SDR sound arrives (see chapter 4).

Want to look around first? Click **Demo** at the top: two simulated stations hold a contact and you
listen in. Nothing is reported or logged. Click **Demo** again to go back. The Monitor always starts
in normal mode.

## 4. Getting the SDR audio in

There are five ways. The first two are the easiest.

**1. Share a tab** (nothing to install). Open the online SDR in a tab of the same browser the
Monitor runs in. Press **Share SDR tab…**, choose that tab and switch on *Share tab audio* in the
window that appears. Stop with **Stop sharing**.

**2. Listen in on your speakers.** Choose as input a device with **[meeluisteren]** after its name,
for example *Speakers (Realtek(R) Audio) [meeluisteren]*. The Monitor then hears exactly what comes
out of that output, whichever program plays it, and you still hear the SDR yourself. If the SDR
plays on headphones or an HDMI output, choose that one. If it stays silent, check in the Windows
volume mixer which output the browser uses and choose the same.

**3. Stereo Mix.** If your sound card has it, enable it in the Windows sound settings and choose it
as input. It does pick up all sound on the PC.

**4. VB-Cable** (free virtual audio cable). In Windows set the browser's output to *CABLE Input* and
choose *CABLE Output* in the Monitor. The cleanest way. To hear the SDR yourself, enable *Listen to
this device* on CABLE Input in Windows.

**5. WAV file.** Record the SDR and press **Open WAV…**. The whole file is processed in one go,
about thirty times faster than playing it. Almost any WAV works: 8, 16, 24 or 32 bits, floating
point, A-law and mu-law, mono or multichannel, any sample rate, up to 200 MB (over half an hour of 48 kHz mono). With several channels the Monitor
takes the one with the most signal. MP3, FLAC, Opus, M4A and Ogg do *not* work: save as WAV. Record
the whole transmission, from before the first tone to after the last; half a burst is rejected by
the check.

The **Audio from the SDR** block on the left shows the level. At the top right a lamp shows *signal
in*, *silent* or *no audio*. Keep the level below −18 dB, out of the coloured part of the meter; if
it gets there, turn down the volume of the SDR or the browser.

## 5. The listening post: the same dial frequency

This is by far the most common reason nothing comes in: **set the online SDR to exactly the same
dial frequency as KOGGE Chat, in USB.** Then your signal appears in the Monitor at the same audio
frequency as in KOGGE Chat. If the SDR is 2 kHz off, your signal falls outside its window and the
Monitor hears nothing, even if your signal is crystal clear on the band.

The standard KOGGE Chat dials (kHz, USB):

| Band | Dial | Band | Dial |
|---|---|---|---|
| 160 m | 1843.000 | 17 m | 18097.000 |
| 80 m | 3581.000 | 15 m | 21083.000 |
| 60 m | 5359.000 | 12 m | 24917.000 |
| 40 m | 7051.000 | 10 m | 28083.000 |
| 30 m | 10133.000 | 6 m | 50320.000 |
| 20 m | 14083.000 | 2 m | 144180.000 |
| 70 cm | 432070.000 | 23 cm | 1296600.000 |

The **Listening post** bar below the bands:

- **Band** — choose the band; the dial frequency jumps to the KOGGE Chat standard.
- **locator** and **dial** — of the SDR. Press **Set** (or Enter). The Monitor only hears audio and
  does not know where the SDR is tuned; it uses these values for distances, the log and the map.
- **★ Save** — save this SDR as a favourite. From then on you choose it with one click in the list
  on the left, and locator and dial are set at once.
- **Open SDR** — opens the SDR's website (entered under *Settings → Listening post*).

Note: if you listen through an SDR in, say, Andorra, enter the locator of Andorra, not your own.

## 6. The screen

| Part | What you see |
|---|---|
| Top bar | your listening post, the UTC clock, the buttons **Share SDR tab…**, **Demo**, **Open WAV…**, **Clear**, **Settings**, **Manual**, feedback, full screen and day/night. Below: the audio source, which profiles are searched, the language and the signal lamp |
| Band bar | the bands, brightness and contrast, the colour palette, **Peak**, **2D/3D** and **Clear** for the waterfall |
| Listening post | favourites, locator and dial of the SDR, **Set**, **★ Save**, **Open SDR** |
| Waterfall | the audio spectrum from 250 to 2500 Hz, with the spectrum curve above it (see chapter 7) Drag the bottom edge to make it taller or shorter |
| Audio from the SDR | the input level |
| Listening in | the counters (see chapter 8) |
| Read along | every message that arrived complete. Use **◀** in front of the heading to collapse the left column and gain space; **▶** brings it back |
| Caught bursts | every decoded transmission, newest at the top (see chapter 8) |
| On the air now | who the station map saw transmitting in the last half hour, with band, frequency and profile. A click sets band and dial of the listening post so the station falls in the waterfall; then tune the online SDR by hand to the dial shown |
| Heard | the stations the Monitor knows; click for statistics |
| Listening log | every station heard, to save as CSV or ADIF (see chapter 10) |

**Search on** (top): normally the Monitor searches all three profiles. If you know only one profile
is in use, choose *wide only*, *medium only* or *narrow only*; that saves work on a slow computer.

## 7. The waterfall

**Colour is strength**: blue is weak, orange and yellow are strong. This also applies to the
pennants and the lists.

Every caught burst gets a **pennant** with call sign and report (SNR in dB), in the colour of that
report. A pennant with a **red edge** is your own transmission. The older, the fainter; after ten
minutes it disappears. In 2D a light band marks the width of the burst.

- **Bright** and **Contrast** — adjust the waterfall to the noise of the SDR.
- **Colour palette** — Elfsteden, Spectrum, Fire, Viridis (suitable for colour blindness) or Grey.
- **Peak** — holds the highest value in the spectrum curve, handy for finding a weak signal again.
- **Taller or shorter** — drag the small bar at the bottom of the waterfall. *Double-click* it for the
  normal height. The Monitor remembers your choice.
- **2D / 3D** — the 3D waterfall shows the spectrum as a landscape: strong signals are mountains.
  *Drag* to rotate and tilt, *scroll* to zoom in or out, *double-click* for the starting view.
  **Height** sets how high the mountains get. The Monitor remembers your choice.
- **Clear** — empties the waterfall.

## 8. What the numbers mean

**Listening in**

| Counter | Meaning |
|---|---|
| Profiles | which profiles are searched (W, M, N) |
| Bursts caught | transmissions whose header was decoded |
| Headers good | of those, the headers with a correct check (CRC). Should equal the number of bursts |
| Data blocks | how many blocks arrived good and how many bad. Bad is not lost: KOGGE Chat repeats them automatically |
| Messages complete | messages that arrived in full |
| Last burst | how long ago the last burst came in |
| Candidates rejected | the search also reacts to noise; the header check throws that out again. Thousands per quarter of an hour is normal and says nothing about reception |

**Caught bursts** — per transmission:

| Column | Meaning |
|---|---|
| UTC | time |
| Mode | profile: W (wide), M (medium) or N (narrow) |
| Hz | audio frequency of the burst |
| SNR | signal-to-noise ratio in dB; the colour follows the strength |
| Type | CQ, connect, message, acknowledgement, and so on |
| From / To | call signs; a star ★ is your own station |
| Lvl | the protection level: how much error correction the burst carried |
| Blocks | good data blocks / total |
| What it contained | a short summary of the contents |

With **only mine** only your own transmissions remain. **Clear** empties the list; the listening log
and the statistics stay.

## 9. Call signs

KOGGE Chat sends call signs over the air as a short key; the full call sign is in the first message
of a connection. If the Monitor misses that message, it shows the key as `#XXXX`. Enter the call
sign under **Add call sign** and press **Link**: from then on the Monitor recognises it.

## 10. Listening log and statistics

Every station that comes through with a readable call sign goes into the **listening log**: one line
per station, band and listening post per five minutes, so it stays a log and not a recording. Save
the log with **CSV** or **ADIF**. The ADIF follows ADIF 3, with `SWL=Y` and your listening post as
`STATION_CALLSIGN`, so you can import it into your own logging program.

Click **Statistics** under **Heard** (or a station) for an overview per station: number of bursts,
best and average SNR, bands, profiles, the greatest distance to your listening post, and when the
station was first and last heard. **Reset** starts the statistics again.

Demo stations and what comes from a WAV file are not logged or counted.

## 11. On the map: KOGGE Spot

Under *Settings → Listening post* switch on **Report to KOGGE Spot what this receiver hears**. Every
station that comes through with a readable call sign is then reported to the station map at
https://koggemode.org/spot/. A line appears there from the transmitter to your listening post.
This is especially useful with a distant SDR: you see paths without anyone else having to be on
the air with KOGGE.

The locator and dial frequency of the SDR must be right for this; otherwise the report ends up at
the wrong place or frequency. Use **Send a test report** to check that reports arrive. You normally do
not need to change the address of the reporting point or the key.

## 12. Settings

| Tab | What |
|---|---|
| Listening post | who is listening, reporting to the map, locator, dial frequency and website of the SDR, the reporting point |
| Audio | the input, with an explanation of the five ways |
| Other | language, the **noise blanker**, and whether the Monitor tells you a new version is ready |

The **noise blanker** suppresses short, loud pulses (lightning, switching power supplies) before
decoding. With a clean signal it makes little difference, on a busy band sometimes a lot. It is on
by default.

**New version.** Once a day the Monitor fetches one small file from koggemode.org to see whether a
newer version exists. Nothing is sent. If one is ready, a bar appears at the top right with
**Download** and **Later**. If there is news on the website, the **News** button turns orange.

## 13. When nothing comes in

1. **Is the SDR on the same dial frequency as KOGGE Chat, in USB?** That is the cause nine times out
   of ten (see chapter 5).
2. **Does the level meter move?** If not, no audio is coming in: choose another input or share the
   tab again (chapter 4).
3. **You see your signal in the waterfall, but no burst?** Then the signal is too weak at the SDR, or
   falls outside the SDR's passband (usually 0 to 3 kHz audio). Try an SDR closer by, or the
   narrow profile.
4. **Is *Search on* set to one profile?** Set it to *all profiles*.
5. **A WAV file gives nothing?** Record the whole transmission, and save as WAV (not MP3).

## 14. Files

| What | Where |
|---|---|
| Settings | `%APPDATA%\KOGGEMonitor\config.json` |
| Statistics | `%APPDATA%\KOGGEMonitor\statistiek.json` |
| Program log file | `%APPDATA%\KOGGEMonitor\kogge.log` |
| Listening log | `Documents\KOGGE Monitor\swl-logboek.jsonl` |

Paste a path with `%APPDATA%` straight into the address bar of File Explorer.

**If the program freezes.** There is a watchdog. If the core does not respond for more than six
seconds, a red bar appears at the top (*No connection to the program*) and the Monitor writes in
`kogge.log` exactly where it was at that moment. Send that file along when you report it. If the
red bar stays but the numbers keep running after **Ctrl+R**, the window was the problem, not the
program.

## 15. Feedback and help

Something wrong, or an idea? Click the **feedback icon** at the top (the speech bubble): it opens
the feedback form on koggemode.org. Mention the version (at the bottom of the screen), which SDR
you use and what happened.

- Website: https://koggemode.org
- Source code: https://github.com/PD3RAH/kogge-monitor
- Facebook group: https://www.facebook.com/groups/koggechat/

KOGGE Monitor is free software under the MIT licence, without any warranty. The technical
description of the mode is in `SPEC.md` in the installation folder.
