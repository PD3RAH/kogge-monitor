# Changelog

## 1.1.0 — beta (2026-12)
- New: **Find SDR…** next to the favourites opens the best-known websites with online receivers (websdr.org, rx-tx.info, rx.linkfanel.net, kiwisdr.com/public and receiverbook.de), with a short note on what each one offers.
- Decoder fixes from KOGGE Chat 3.5.1: damaged compressed text is rejected instead of shown as garbage, the notch filter no longer hangs on empty input, and an old session's acknowledgements are recognised as such.
- Long bursts (up to the 146 s the protocol allows) are no longer lost: the receive buffer now holds 160 s.
- More robust Windows audio input: return values are checked, buffers are only freed once the driver has returned them, and a sound device that has disappeared gives a clear message instead of silently switching to the default device.
- As in KOGGE Chat: drag the bottom edge of the waterfall to make it taller or shorter (double-click resets it), collapse the left column with the arrow button, and open the manual with the **Manual** button at the top (previously *Help*). The Monitor remembers the height and the column. Some texts that stayed Dutch in other languages (such as "piek" and "allen") are now translated. The clock is no longer cut off on smaller screens, and the CSV and ADIF buttons are readable in the night theme.
- Ready for KOGGE Chat 3.6, which sends a short identification burst during a contact. The Monitor took it for a new CQ and lost the message in progress; now the message simply continues, a repeated round is not shown twice, and a new message after a real CQ is still recognised. In recordings, bursts are now processed in order of time.
- Fixed: *Share SDR tab* on a PC whose sound card runs at 44.1 kHz decoded nothing, because every tone was shifted by about 20 %.
- Uncompressed text with control characters or invalid characters (a damaged block that passed the check by chance) is no longer shown.
- A notice when the audio input is overloaded.
- Two sound devices with the same name can now be told apart: the second one gets "(2)".
- Ctrl+C or a stop signal closes the Monitor as neatly as closing the window.
- The installer shows accented letters correctly, also when it is built on Windows.
- The News button points to the new news page.
- The browser's own translate function is switched off for the Monitor screen, so texts no longer jump between two translations.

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
