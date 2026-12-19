# Changelog

## 1.0.1 — beta, hotfix (2026-12)
- Fixed: on some PCs the window showed "127.0.0.1 refused to connect" right after starting. When Edge or Chrome handed the window over to a browser that was already running (for example with Startup boost), the Monitor thought the window had closed and stopped. It now stays running as long as the window is connected, like KOGGE Chat.
- A crash is now written to `kogge.log` instead of being lost.

## 1.0.0 — beta (2026-12)
First public release of KOGGE Monitor.

- Passive decoder for KOGGE Chat (CHAT-W, CHAT-M and CHAT-N at once): header, data blocks and text.
- Audio from a shared browser tab, your speakers ([meeluisteren] input), Stereo Mix, VB-Cable, or a WAV recording up to 200 MB.
- Listening post: listening log (CSV/ADIF), statistics, optional reporting to the KOGGE Spot station map (off by default).
- *On the air now*: who the station map saw transmitting; one click sets band and dial.
- Waterfall in 2D and 3D, several colour palettes.
- Demo mode with two simulated stations, in the language of the interface.
- Interface, manual and installer in six languages (the manual in five; Italian uses English).
- The Monitor never transmits: there is no PTT, and the local web interface only accepts requests from its own pages.
