# KOGGE Monitor — beta

> **⚠ BETA SOFTWARE.** KOGGE Monitor 1.0 works, but it is new. Please report what you find
> (see [Feedback](#feedback)). Windows only for now; a version for Chromebook (Linux) will follow.

**KOGGE Monitor** listens along with [KOGGE Chat](https://github.com/PD3RAH/kogge-chat). You
transmit with KOGGE Chat and let the Monitor decode the audio of an online SDR (WebSDR, KiwiSDR,
OpenWebRX) somewhere else in the world. Every burst the SDR hears is decoded — header, data blocks
and text — so you see exactly what another station would receive from your transmission, without
needing a second station on the air.

**The Monitor never transmits.** It has no CAT and no PTT, and runs quietly next to KOGGE Chat on
the same computer.

![KOGGE Monitor in demo mode: two simulated stations hold a contact](docs/images/main.png)

- **Hear yourself.** Set an online SDR to the same dial frequency, in USB, and watch your own bursts arrive.
- **Listening post.** Hears everyone on the air with KOGGE Chat, keeps a listening log (SWL, CSV/ADIF) and, if you switch it on, reports what it hears to the station map.
- **All three profiles at once.** CHAT-W (480 Hz), CHAT-M (300 Hz) and CHAT-N (187.5 Hz), over the whole passband.
- **Five ways to get the SDR audio in.** Share a browser tab, listen to your speakers, Stereo Mix, VB-Cable, or open a WAV recording (up to 200 MB).
- **Waterfall in 2D and 3D**, with pennants per station in the colour of its report.
- **On the air now.** Who the station map saw transmitting; one click sets band and dial.
- **Six languages:** English, Nederlands, Deutsch, Français, Español, Italiano.
- **Demo mode.** Two simulated stations hold a contact so you can see how it works.

Website: **[koggemode.org](https://koggemode.org)** · Nederlandse uitleg: [LEESMIJ.md](LEESMIJ.md)

---

## Download and install

**Requirements:** Windows 10 or 11 (64-bit), Microsoft Edge or Google Chrome (the interface opens
as an app window).

1. Go to **[Releases](../../releases)** and download `KOGGE-Monitor-Setup-1.0.0.exe`.
2. *(Optional)* check the download. In PowerShell:
   ```powershell
   Get-FileHash .\KOGGE-Monitor-Setup-1.0.0.exe -Algorithm SHA256
   ```
   The result must match the SHA-256 published with the release.
3. Double-click the installer. **Windows SmartScreen** may show *"Windows protected your PC"*:
   the installer is not code-signed. Click **More info**, then **Run anyway**.
   ![SmartScreen: More info](docs/images/install-1-smartscreen-en.png)
   ![SmartScreen: Run anyway](docs/images/install-2-runanyway-en.png)
4. Choose your language (English, Nederlands, Deutsch, Français, Español, Italiano), then
   *Welcome → Licence (MIT) → Folder → Install → Finish*.

   ![Language choice](docs/images/install-0-language.png)
   ![Installer welcome page](docs/images/install-3-welcome.png)
   ![Licence](docs/images/install-4-licence.png)
   ![Install folder](docs/images/install-5-folder.png)
   ![Installer finished](docs/images/install-6-finish.png)
5. Start **KOGGE Monitor** from the Start menu or the desktop shortcut.

**Uninstall:** *Settings → Apps → KOGGE Monitor → Uninstall*. Your settings and listening log are
kept in `%APPDATA%\KOGGEMonitor` and `Documents\KOGGE Monitor` and can be deleted by hand.

## First start

1. **Who is listening?** Your call sign (you appear on the map as `CALLSIGN/SDR`) or your listener number (SWL).
2. **Settings → Listening post:** the locator and dial frequency of the **online SDR**, not your own.
3. **Settings → Audio:** the input on which the SDR sound arrives.

The most common reason nothing comes in: **set the SDR to exactly the same dial frequency as KOGGE
Chat, in USB** — for example 7051.000 kHz on 40 m or 14083.000 kHz on 20 m.

## Manual

Full user manual: **[English](ui/handleiding/MANUAL-en.md)** ·
[Nederlands](ui/handleiding/MANUAL-nl.md) · [Deutsch](ui/handleiding/MANUAL-de.md) ·
[Français](ui/handleiding/MANUAL-fr.md) · [Español](ui/handleiding/MANUAL-es.md).
The manual is also built into the program (**Help** button) and installed with it.

## Screenshots

| 2D waterfall | 3D waterfall |
|---|---|
| ![2D](docs/images/main.png) | ![3D](docs/images/main-3d.png) |

![Settings: listening post](docs/images/settings.png)

The screenshots are taken in demo mode with test call signs.

## How it works

The Monitor uses the same modem as KOGGE Chat (`modem/`), written from scratch in Go with only the
standard library: 4-FSK, a 48-symbol preamble found anywhere in the passband, polar codes with
symbol-level list decoding, and an own text compressor. Where KOGGE Chat takes part in a contact,
the Monitor only reads along: `modem/monitor.go` follows every station's rounds, repeats and
acknowledgements and puts the messages back together.

Protocol specification: **[res/SPEC-EN.md](res/SPEC-EN.md)** (English) · [res/SPEC.md](res/SPEC.md) (Nederlands).

| Path | Contents |
|---|---|
| `modem/monitor.go` | The passive decoder: parses bursts, follows rounds per station, assembles messages |
| `modem/chatphy.go` | Burst structure, preamble detection, 4-FSK demodulation (shared with KOGGE Chat) |
| `modem/qpolar.go` | Polar codec with symbol-level list decoder |
| `modem/textcomp.go`, `modem/rangecoder.go` | Text decompression |
| `modem/wav.go` | Reading WAV recordings |
| `monengine.go` | Continuous search through the audio stream, all profiles at once |
| `engine.go`, `audio*.go` | Audio input (also from a shared browser tab), waterfall, demo |
| `swllog.go` | Listening log and statistics |
| `server.go`, `ui/` | Local web server (127.0.0.1 only) and interface |
| `installer.nsi`, `res/` | NSIS installer, icon, texts |

## Building from source

Requires Go ≥ 1.23. Only the Go standard library is used.

```bash
# Run on Linux/macOS (demo mode, WAV files), open http://127.0.0.1:47327/
go run . -nowindow

# Tests
go test ./...

# Windows program and installer (from Linux; needs nsis, binutils-mingw-w64-x86-64 and python3)
./build.sh
```

## Feedback

- **Bugs and suggestions:** open an [issue](../../issues). Please include the version, the SDR you
  used and, if possible, `kogge.log` from `%APPDATA%\KOGGEMonitor`.
- **E-mail:** feedback@koggemode.org
- **In the program:** the speech-bubble button at the top.

## Privacy

No telemetry, no account. The program only contacts other systems for these functions:

| Function | Default | What is sent | Where |
|---|---|---|---|
| Update check | on, once a day | only a request for one small file (`versie.json`) | koggemode.org |
| On the air now | when the panel refreshes | only a request for the map data; nothing of yours | koggemode.org |
| Reporting to the station map | **off** | your listening-post name, the SDR's locator and dial, and the stations it hears | koggemode.org |

The web interface listens on 127.0.0.1 only. Full privacy policy: <https://koggemode.org/privacy.html>.

## Verifying a download

The installer is not code-signed. Every push is built and tested by [GitHub Actions](../../actions),
and each release lists the SHA-256 of the installer; check it with `Get-FileHash` as shown above.

## Credits

Designed and maintained by Richard A. Hendriksen, PD3RAH. Parts of the code and documentation
were written with the help of AI tools (Claude); every design decision, the testing on the air
and the responsibility for the program are his.

## Licence

MIT — © 2026 Richard A. Hendriksen, PD3RAH. See [LICENSE](LICENSE)
(Dutch translation: [LICENSE.nl.txt](LICENSE.nl.txt)).
