"use strict";
// KOGGE — gebruikersinterface. © Richard A. Hendriksen, PD3RAH (MIT)
const $ = s => document.querySelector(s), $$ = s => [...document.querySelectorAll(s)];
const WFMAX = 3000; let BW = 49;
let S = {}, cfg = null, devs = null;
let chatFreq = 0, txFreq = 0, heardMarks = [];

// ------------------------------------------------------------ helpers
async function api(cmd, data = {}) {
  try {
    const r = await fetch("/api/cmd", { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ cmd, ...data }) });
    const j = await r.json();
    if (!j.ok && j.msg) toast(j.msg, "err");
    return j;
  } catch (e) { toast("Geen verbinding met KOGGE-kern", "err"); }
}
function toast(t, cls = "") {
  const d = document.createElement("div");
  d.className = "toast " + cls; d.textContent = typeof T === "function" ? T(t) : t;
  $("#toasts").appendChild(d);
  setTimeout(() => d.remove(), 6000);
}
const esc = s => String(s).replace(/[&<>"]/g, c => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;" }[c]));
const fmtUtc = u => u ? `${u.slice(0, 2)}:${u.slice(2, 4)}:${u.slice(4, 6)}` : "";
const fmtDial = hz => { if (!hz) return "--.---.---"; const s = String(Math.round(hz)).padStart(8, "0"); return `${s.slice(0, -6)}.${s.slice(-6, -3)}.${s.slice(-3)}`; };
const sgn = v => (v >= 0 ? "+" : "") + v;
function gridLL(g) {
  if (!g) return null; g = g.toUpperCase();
  if (!/^[A-R]{2}[0-9]{2}/.test(g)) return null;
  let lon = (g.charCodeAt(0) - 65) * 20 - 180 + (+g[2]) * 2, lat = (g.charCodeAt(1) - 65) * 10 - 90 + (+g[3]);
  if (/^[A-R]{2}[0-9]{2}[A-X]{2}/.test(g)) { lon += (g.charCodeAt(4) - 65) * (2 / 24) + 1 / 24; lat += (g.charCodeAt(5) - 65) / 24 + 0.5 / 24; }
  else { lon += 1; lat += 0.5; }
  return [lat, lon];
}
function distBear(a, b) {
  const p = gridLL(a), q = gridLL(b); if (!p || !q) return null;
  const r = Math.PI / 180, f1 = p[0] * r, f2 = q[0] * r, dl = (q[1] - p[1]) * r;
  const km = 6371 * Math.acos(Math.min(1, Math.max(-1, Math.sin(f1) * Math.sin(f2) + Math.cos(f1) * Math.cos(f2) * Math.cos(dl))));
  const br = (Math.atan2(Math.sin(dl) * Math.cos(f2), Math.cos(f1) * Math.sin(f2) - Math.sin(f1) * Math.cos(f2) * Math.cos(dl)) / r + 360) % 360;
  return [Math.round(km), Math.round(br)];
}
const arrowSvg = deg => `<span class="arrow" style="transform:rotate(${deg}deg)"><svg viewBox="0 0 12 12"><path d="M6 0l4 8H7v4H5V8H2z"/></svg></span>`;
function snrColor(s) { return s >= -8 ? ["#14532d", "#86efac"] : s >= -14 ? ["#134e4a", "#5eead4"] : s >= -18 ? ["#78350f", "#fcd34d"] : ["#7f1d1d", "#fca5a5"]; }

// ------------------------------------------------------------ waterval
const wf = $("#wf"), wfx = wf.getContext("2d", { willReadFrequently: false });
const over = $("#wfOver"), ox = over.getContext("2d");
const scale = $("#wfScale"), sx = scale.getContext("2d");
const spec = $("#spec"), spx = spec.getContext("2d");
let lastRow = new Uint8Array(1024), specAvg = new Float32Array(1024);
let specSm = new Float32Array(1024), specFloor = null, specPiek = new Float32Array(1024);
const row = document.createElement("canvas"); row.width = 1024; row.height = 1;
const rx = row.getContext("2d"); const rowImg = rx.createImageData(1024, 1);
let lut = new Uint8ClampedArray(256 * 3);
// De Elfsteden-schaal, dezelfde als in KOGGE Chat: van nachtblauw via blauw,
// violet en rood naar oranje en strogeel. Sterker is altijd lichter.
const ELF = [[0, [11, 26, 51]], [1 / 6, [29, 95, 168]], [2 / 6, [106, 84, 184]], [3 / 6, [185, 71, 142]],
  [4 / 6, [232, 97, 12]], [5 / 6, [246, 165, 49]], [1, [253, 240, 184]]];
function elfKleur(v) {
  v = Math.min(1, Math.max(0, v));
  let k = 0; while (k < ELF.length - 2 && v > ELF[k + 1][0]) k++;
  const [p0, c0] = ELF[k], [p1, c1] = ELF[k + 1], t = (v - p0) / (p1 - p0);
  return c0.map((x, j) => Math.round(x + (c1[j] - x) * t));
}
// kleur voor een rapport: -24 dB blauw, +16 dB strogeel
function snrKleur(snr) {
  const t = Math.min(1, Math.max(0, ((snr || 0) + 24) / 40));
  const c = elfKleur(1 / 6 + t * (5.5 / 6 - 1 / 6));
  const lum = (0.2126 * c[0] + 0.7152 * c[1] + 0.0722 * c[2]) / 255;
  return { bg: `rgb(${c.join(",")})`, rgb: c, fg: lum > 0.45 ? "#0b1a33" : "#ffffff" };
}
const MONO = '"Martian Mono", Consolas, monospace';
// Kleurschalen voor de waterval. Elfsteden is de eigen schaal van KOGGE; de
// andere zijn voor wie iets anders gewend is of kleuren slecht onderscheidt.
// Bij alle schalen blijft de ruis in het donker.
const PALETTEN = {
  elf: [[0, ELF[0][1]], [0.26, [15, 42, 88]], [0.42, ELF[1][1]], [0.54, ELF[2][1]], [0.65, ELF[3][1]],
    [0.77, ELF[4][1]], [0.88, ELF[5][1]], [1, ELF[6][1]]],
  spectrum: [[0, [0, 0, 18]], [0.26, [6, 16, 90]], [0.42, [15, 111, 224]], [0.56, [25, 195, 125]], [0.7, [229, 230, 25]],
    [0.85, [255, 138, 30]], [1, [255, 42, 42]]],
  vuur: [[0, [0, 0, 0]], [0.3, [40, 8, 0]], [0.5, [150, 30, 0]], [0.7, [255, 110, 0]], [0.88, [255, 211, 77]], [1, [255, 251, 230]]],
  viridis: [[0, [20, 5, 31]], [0.28, [52, 36, 110]], [0.45, [44, 95, 142]], [0.62, [33, 145, 140]], [0.8, [94, 201, 98]], [1, [253, 231, 37]]],
  grijs: [[0, [0, 0, 0]], [0.26, [20, 20, 20]], [1, [255, 255, 255]]],
};
function buildLut() {
  const b = +$("#wfBright").value, c = +$("#wfContrast").value / 100;
  // de ruis blijft in het donkere blauw, anders kleurt de hele waterval
  const stops = PALETTEN[$("#wfPalet").value] || PALETTEN.elf;
  for (let i = 0; i < 256; i++) {
    let v = Math.min(1, Math.max(0, ((i - 60) * c + 60 + b) / 255));
    let k = 0; while (k < stops.length - 2 && v > stops[k + 1][0]) k++;
    const [p0, c0] = stops[k], [p1, c1] = stops[k + 1], t = (v - p0) / (p1 - p0);
    for (let j = 0; j < 3; j++) lut[i * 3 + j] = c0[j] + (c1[j] - c0[j]) * Math.min(1, Math.max(0, t));
  }
  if (wf3d) wf3d.palet(lut);
}
// de 3D-waterval; null als deze computer geen WebGL 2 heeft
let wf3d = null;
try { wf3d = maakWf3D($("#wf3d")); } catch (e) { wf3d = null; }
try { if (localStorage.wfPalet) $("#wfPalet").value = localStorage.wfPalet; $("#wfPiek").checked = localStorage.wfPiek === "1"; } catch (e) { }
buildLut();
$("#wfPalet").onchange = () => { buildLut(); try { localStorage.wfPalet = $("#wfPalet").value; } catch (e) { } };
$("#wfPiek").onchange = () => { specPiek.fill(0); drawSpec(); try { localStorage.wfPiek = $("#wfPiek").checked ? "1" : "0"; } catch (e) { } };
$("#wfBright").oninput = $("#wfContrast").oninput = () => { buildLut(); localStorage.wfb = $("#wfBright").value; localStorage.wfc = $("#wfContrast").value; };
try { if (localStorage.wfb) { $("#wfBright").value = localStorage.wfb; $("#wfContrast").value = localStorage.wfc; buildLut(); } } catch (e) { }

function sizeWf() {
  const st = wf.parentElement, dpr = window.devicePixelRatio || 1;
  const w = Math.max(100, Math.round(st.clientWidth * dpr)), h = Math.max(50, Math.round(st.clientHeight * dpr));
  if (wf.width !== w || wf.height !== h) {
    const old = document.createElement("canvas"); old.width = wf.width; old.height = wf.height;
    old.getContext("2d").drawImage(wf, 0, 0);
    wf.width = w; wf.height = h; wfx.fillStyle = "#0b1a33"; wfx.fillRect(0, 0, w, h);
    wfx.drawImage(old, 0, 0, w, old.height * (w / Math.max(1, old.width)));
  }
  over.width = w; over.height = h;
  scale.width = Math.round(scale.clientWidth * dpr); scale.height = Math.round(22 * dpr);
  spec.width = Math.round(spec.clientWidth * dpr); spec.height = Math.round(58 * dpr);
  drawSpec();
  drawOverlay();
}
function wfLine(b64) {
  const bin = atob(b64), d = rowImg.data;
  for (let i = 0; i < 1024; i++) { const v = bin.charCodeAt(i) * 3; d[i * 4] = lut[v]; d[i * 4 + 1] = lut[v + 1]; d[i * 4 + 2] = lut[v + 2]; d[i * 4 + 3] = 255; lastRow[i] = bin.charCodeAt(i);
    specAvg[i] = specAvg[i] * 0.86 + lastRow[i] * 0.14; }
  if (wf3d) wf3d.duw(lastRow);
  drawSpec();
  rx.putImageData(rowImg, 0, 0);
  const w = wf.width, h = wf.height, dpr = window.devicePixelRatio || 1, step = Math.max(1, Math.round(dpr));
  wfx.drawImage(wf, 0, 0, w, h - step, 0, step, w, h - step);
  wfx.imageSmoothingEnabled = true;
  wfx.drawImage(row, 0, 0, 1024, 1, 0, 0, w * 1024 / 1024 * (3000 / 3000), step);
}
// spectrumcurve boven de waterval, met de band waarin jij zendt eronder
function drawSpec() {
  const w = spec.width, h = spec.height, dpr = window.devicePixelRatio || 1;
  if (!w || !h) return;
  spx.fillStyle = "#0e2140"; spx.fillRect(0, 0, w, h);
  const band = (f, col) => { if (!f) return; spx.fillStyle = col; spx.fillRect(f / WFMAX * w, 0, BW / WFMAX * w, h); };
  band(chatFreq, "#f07a2e1f");
  if (txFreq && Math.abs(txFreq - chatFreq) > 1) band(txFreq, "#ef444418");
  spx.strokeStyle = "#1d3558"; spx.lineWidth = 1;
  for (let f = 500; f < WFMAX; f += 500) {
    const x = Math.round(f / WFMAX * w) + .5;
    spx.beginPath(); spx.moveTo(x, 0); spx.lineTo(x, h); spx.stroke();
  }
  // over een paar naburige bins uitsmeren: de ruisvloer wordt glad en een
  // signaal blijft als bult staan
  const sm = specSm;
  for (let i = 0; i < 1024; i++) {
    let a = 0, n = 0;
    for (let k = -3; k <= 3; k++) { const j = i + k; if (j >= 0 && j < 1024) { a += specAvg[j]; n++; } }
    sm[i] = a / n;
  }
  // vaste schaal boven de ruisvloer (de mediaan): ruis blijft laag en vlak,
  // een signaal steekt er echt bovenuit
  const samp = [];
  for (let i = 0; i < 1024; i += 8) samp.push(sm[i]);
  samp.sort((a, b) => a - b);
  const med = samp[samp.length >> 1];
  specFloor = specFloor === null ? med : specFloor * 0.85 + med * 0.15;
  const base = specFloor - 5, span = 105;
  const yOf = i => h - Math.max(0, Math.min(1, (sm[i] - base) / span)) * (h - 4 * dpr);
  spx.beginPath();
  spx.moveTo(0, h);
  for (let i = 0; i < 1024; i++) spx.lineTo(i / 1024 * w, yOf(i));
  spx.lineTo(w, h); spx.closePath();
  spx.fillStyle = "#8dbbf02e"; spx.fill();
  spx.strokeStyle = "#8dbbf0"; spx.lineWidth = 1.3 * dpr;
  spx.beginPath();
  for (let i = 0; i < 1024; i++) { const x = i / 1024 * w, y = yOf(i); i ? spx.lineTo(x, y) : spx.moveTo(x, y); }
  spx.stroke();
  // piek vasthouden: de hoogste stand zakt langzaam terug, zodat je ook ziet
  // wie er net nog was
  if ($("#wfPiek").checked) {
    for (let i = 0; i < 1024; i++) specPiek[i] = Math.max(specPiek[i] - 0.35, sm[i]);
    spx.strokeStyle = "#f58c1ecc"; spx.lineWidth = 1 * dpr; spx.beginPath();
    for (let i = 0; i < 1024; i++) { const x = i / 1024 * w, y = h - Math.max(0, Math.min(1, (specPiek[i] - base) / span)) * (h - 4 * dpr); i ? spx.lineTo(x, y) : spx.moveTo(x, y); }
    spx.stroke();
  }
}

function drawOverlay() {
  const w = over.width, h = over.height, dpr = window.devicePixelRatio || 1;
  ox.clearRect(0, 0, w, h);
  // Elke opgevangen burst krijgt een zwaluwstaartwimpel met roepnaam en
  // rapport, in de kleur van dat rapport. Je eigen uitzending heeft een rode
  // rand. Hoe ouder, hoe vager; na tien minuten verdwijnt hij.
  ox.font = `700 ${Math.round(11.5 * dpr)}px ${MONO}`; ox.fontStretch = "semi-condensed"; ox.textBaseline = "middle";
  const now = Date.now(), wh = 19 * dpr, inkeping = 8 * dpr, rijen = [];
  for (const m of [...heardMarks].sort((a, b) => a.freq - b.freq)) {
    const age = (now - m.t) / 1000;
    if (age > 600) continue;
    const bw = { "CHAT-N": 187.5, "CHAT-M": 300 }[m.prof] || 480;
    const x0 = m.freq / WFMAX * w, x1 = (m.freq + bw) / WFMAX * w;
    const fade = Math.max(0.3, 1 - age / 600), k = snrKleur(m.snr);
    ox.globalAlpha = fade;
    // in 3D alleen de wimpels: een rechte lijn door een schuin landschap
    // zou op de verkeerde plek uitkomen
    if (!wf3dAan) {
      ox.fillStyle = `rgba(${k.rgb.join(",")},0.10)`; ox.fillRect(x0, 0, x1 - x0, h);
      ox.strokeStyle = k.bg; ox.lineWidth = 1.5 * dpr;
      ox.beginPath(); ox.moveTo(x0, 0); ox.lineTo(x0, h); ox.stroke();
    }
    const lab = `${m.call} ${m.snr >= 0 ? "+" : ""}${Math.round(m.snr)}`;
    const tw = ox.measureText(lab).width + 12 * dpr + inkeping;
    let r = 0; while (rijen[r] !== undefined && rijen[r] > x0) r++;
    rijen[r] = x0 + tw + 4 * dpr;
    const y = 3 * dpr + r * (wh + 3 * dpr);
    const pad = () => { ox.beginPath(); ox.moveTo(x0, y); ox.lineTo(x0 + tw, y); ox.lineTo(x0 + tw - inkeping, y + wh / 2);
      ox.lineTo(x0 + tw, y + wh); ox.lineTo(x0, y + wh); ox.closePath(); };
    pad(); ox.fillStyle = k.bg; ox.fill();
    if (m.mine) { ox.strokeStyle = "#ff4d40"; ox.lineWidth = 3 * dpr; pad(); ox.stroke(); }
    ox.fillStyle = k.fg; ox.fillText(lab, x0 + 7 * dpr, y + wh / 2 + 0.5 * dpr);
  }
  ox.globalAlpha = 1;
  // schaal
  const sw = scale.width, sh = scale.height;
  sx.fillStyle = "#0b1a33"; sx.fillRect(0, 0, sw, sh);
  sx.strokeStyle = "#3d5a80"; sx.fillStyle = "#c8d6ea";
  sx.font = `${Math.round(10 * dpr)}px ${MONO}`; sx.textBaseline = "top";
  for (let f = 0; f <= WFMAX; f += 100) {
    const x = Math.round(f / WFMAX * sw) + .5, big = f % 500 === 0;
    sx.beginPath(); sx.moveTo(x, sh); sx.lineTo(x, sh - (big ? 9 : 5) * dpr); sx.stroke();
    if (big && f > 0 && f < WFMAX) sx.fillText(f, x + 3 * dpr, 2 * dpr);
  }
}
// 2D of 3D. De keuze wordt bewaard; zonder WebGL 2 blijft de knop 3D uit.
var wf3dAan = false;
function zetWfModus(m) {
  wf3dAan = m === "3d" && !!wf3d;
  document.querySelectorAll("#wfModus button").forEach(b => b.classList.toggle("on", b.dataset.m === (wf3dAan ? "3d" : "2d")));
  $("#wf").classList.toggle("hidden", wf3dAan);
  $("#wf3d").classList.toggle("hidden", !wf3dAan);
  $("#wf3dHint").classList.toggle("hidden", !wf3dAan);
  $("#wfHoogteL").classList.toggle("hidden", !wf3dAan);
  $(".wfstack").classList.toggle("drie", wf3dAan);
  if (wf3d) wf3d.zet(wf3dAan);
  try { localStorage.wfModus = wf3dAan ? "3d" : "2d"; } catch (e) { }
  drawOverlay();
}
document.querySelectorAll("#wfModus button").forEach(b => b.onclick = () => zetWfModus(b.dataset.m));
if (!wf3d) {
  const b3 = $('#wfModus button[data-m="3d"]'); b3.disabled = true;
  b3.title = T("3D kan niet op deze computer: de grafische kaart ondersteunt geen WebGL 2.");
}
$("#wfHoogte").oninput = () => { if (wf3d) wf3d.hoogte(+$("#wfHoogte").value); try { localStorage.wfHoogte = $("#wfHoogte").value; } catch (e) { } };
try { if (localStorage.wfHoogte) $("#wfHoogte").value = localStorage.wfHoogte; } catch (e) { }
if (wf3d) { wf3d.bereik(WFMAX); wf3d.hoogte(+$("#wfHoogte").value); buildLut(); }
try { zetWfModus(localStorage.wfModus || "2d"); } catch (e) { zetWfModus("2d"); }

function wfFreq(ev) { const r = over.getBoundingClientRect(); return Math.round((ev.clientX - r.left) / r.width * WFMAX / 5) * 5; }

over.addEventListener("mousemove", e => { over.title = `${wfFreq(e)} Hz`; });
new ResizeObserver(sizeWf).observe($(".wfstack"));


// ------------------------------------------------------------ status
function onState(s) {
  S = s;
  $("#clock").textContent = s.utc;
  const lv = Math.max(0, Math.min(100, (s.level + 60) / 60 * 100));
  $("#lvl").style.width = lv + "%";
  $("#lvlTxt").textContent = (s.level > -100 ? s.level.toFixed(0) : "--") + " dB";
  if (s.level > peakLvl || Date.now() - peakAt > 4000) { peakLvl = s.level; peakAt = Date.now(); }
  $("#lvlPk").textContent = peakLvl > -100 ? Tf("piek {0}", peakLvl.toFixed(0)) : "—";
  $("#myCall").textContent = s.postID || "—";
  $("#myGrid").textContent = s.postGrid || "";
  toonPost(s);
  $("#demoBadge").classList.toggle("hidden", !s.demo);
  $("#btnDemo").classList.toggle("off", !s.demo);
  const ok = !s.audioErr;
  $("#audioPill").classList.toggle("off", !ok || s.demo);
  $("#audioStatus").textContent = s.browser ? "gedeeld tabblad"
    : s.demo ? "demo" : (s.audioErr ? "geen audio" : (s.level > -70 ? "signaal binnen" : "stil"));
  $("#audioHint").textContent = s.browser
    ? "De klank komt uit het gedeelde tabblad binnen."
    : s.demo ? "Demo-modus: de audio komt uit het programma zelf."
      : "Zet de audio van de online SDR op deze ingang, of deel het tabblad.";
}
let peakLvl = -120, peakAt = 0;

// ------------------------------------------------- meeluisterlogboek
let bursts = [], msgSeen = 0;
// Heeft de gebruiker de lijst zelf leeggemaakt, dan mag hij niet bij de
// eerstvolgende peiling weer teruggehaald worden. Nieuwe bursts komen er
// natuurlijk gewoon weer in.
let lijstGewist = false;
function fmtF(v, n) { return (v >= 0 ? "+" : "") + v.toFixed(n); }

// De kern geeft een roepnaam, "allen", of "merk 37" zolang de roepnaam van een
// korte kop nog niet bekend is.
function vertaalNaam(s) {
  if (s === "allen") return T("allen");
  const m = /^merk (\d+)$/.exec(s || "");
  return m ? Tf("merk {0}", m[1]) : s;
}
function burstRow(e) {
  const mine = e.mine ? ' class="mine"' : "";
  const snr = e.hdrOK || e.snr ? (k => `<span class="wimpel" style="background:${k.bg};color:${k.fg}">${fmtF(e.snr, 1)}</span>`)(snrKleur(e.snr)) : "—";
  return `<tr${mine} data-n="${e.n}">
    <td>${esc(e.utc)}</td>
    <td class="mod">${esc(e.profile.replace("CHAT-", ""))}</td>
    <td>${Math.round(e.freq)}</td>
    <td class="snr">${snr}</td>
    <td class="typ">${esc(e.type)}</td>
    <td class="call">${esc(vertaalNaam(e.from))}${e.mine ? " ★" : ""}</td>
    <td>${esc(vertaalNaam(e.to))}</td>
    <td>${e.hdrOK ? e.level : "—"}</td>
    <td class="${e.badBlk ? "bad" : ""}">${esc(e.blocks)}</td>
    <td class="note">${esc(vertaalNoot(e.note))}</td></tr>`;
}
function renderBursts() {
  const only = $("#onlyMine").checked;
  const list = only ? bursts.filter(b => b.mine) : bursts;
  const TB = $("#burstBody");
  $("#burstEmpty").classList.toggle("hidden", list.length > 0);
  // de nieuwste bovenaan, zodat je hem ziet zonder te scrollen. Wie naar
  // beneden gescrold is om iets terug te lezen, blijft op dezelfde regel staan.
  const W = TB.parentElement;
  const bovenaan = W.scrollTop < 40;
  const vanOnder = W.scrollHeight - W.scrollTop;
  TB.innerHTML = list.slice(-250).reverse().map(burstRow).join("");
  if (bovenaan) W.scrollTop = 0;
  else W.scrollTop = W.scrollHeight - vanOnder;
}
$("#onlyMine").onchange = renderBursts;
// alleen de lijst leegmaken: handig tussen twee proeven door. De tellers in
// de linkerkolom blijven staan; die zet je met Wissen in de bovenbalk terug.
$("#btnClearBursts").onclick = () => {
  // ook in het programma zelf wissen; anders staan ze er bij de volgende
  // start gewoon weer, want de lijst leeft daar en niet in dit scherm
  api("monClearLijst");
  bursts = [];
  lijstGewist = true;
  renderBursts();
  toast("Lijst gewist", "ok");
};

// laatste burst per roepnaam, voor de kaartjes onder Gehoord
const laatstePer = {};
function onthoud(e) {
  if (e && e.hdrOK && e.from) laatstePer[e.from.toUpperCase()] = { snr: e.snr, freq: e.freq, prof: e.profile, utc: e.utc };
}
function addBurst(e) {
  bursts.push(e); onthoud(e);
  if (e.hdrOK && e.freq > 0) {
    heardMarks = heardMarks.filter(m => !(Math.abs(m.freq - e.freq) < 60 && m.call === e.from));
    heardMarks.push({ call: e.from, freq: e.freq, snr: e.snr, prof: e.profile, mine: e.mine, t: Date.now() });
    if (heardMarks.length > 40) heardMarks = heardMarks.slice(-40);
    drawOverlay();
  }
  if (bursts.length > 400) bursts = bursts.slice(-400);
  renderBursts();
}

// ------------------------------------------------- meegelezen berichten
function msgLine(cls, html) {
  const L = $("#msgLog");
  const near = L.scrollHeight - L.scrollTop - L.clientHeight < 60;
  const d = document.createElement("div");
  d.className = "rxline " + cls;
  d.innerHTML = html;
  L.appendChild(d);
  if (near) L.scrollTop = L.scrollHeight;
  while (L.children.length > 300) L.firstChild.remove();
  return d;
}
let fotoRegel = null, fotoVan = "";
function onMsg(m) {
  const who = `<span class="c">${esc(m.from)}</span>${m.mine ? '<span class="jij">jij</span>' : ""}`;
  const kop = `<div class="rk">${who}<span class="t">${esc((m.utc || "").slice(0, 5))} · ${fmtF(m.snr, 0)} dB</span></div>`;
  if (m.kind !== "image") {
    msgLine(m.mine ? "me" : "them", kop + `<div class="m">${esc(m.text)}</div>`);
    fotoRegel = null; msgSeen++;
    return;
  }
  // een foto komt in stukken binnen: dezelfde regel bijwerken tot hij compleet is
  const html = kop + `<div class="m">${Tf("foto {0}", `${m.w}×${m.h}`)}${m.partial ? " · " + T("nog bezig…") : ""}</div>` +
    `<img class="rxfoto" src="${m.png}" alt="foto" title="Klik om groot te bekijken">`;
  if (fotoRegel && fotoVan === m.from) fotoRegel.innerHTML = html;
  else { fotoRegel = msgLine(m.mine ? "me" : "them", html); fotoVan = m.from; }
  if (!m.partial) { fotoRegel = null; msgSeen++; }
}
$("#msgLog").addEventListener("click", e => {
  const img = e.target.closest(".rxfoto"); if (!img) return;
  const w = window.open("", "_blank"); if (w) w.document.write(`<title>KOGGE foto</title><body style="margin:0;background:#111;display:grid;place-items:center;height:100vh"><img src="${img.src}" style="image-rendering:auto;max-width:96vw;max-height:96vh;min-width:50vw">`);
});
$("#btnClearMsg").onclick = () => {
  api("monClearBerichten");
  $("#msgLog").innerHTML = "";
};

// ------------------------------------------------------------ overzicht
async function pollMon() {
  try {
    const s = await fetch("/api/monstatus").then(r => r.json());
    toonUpdate(s.update); toonNieuws(s.update);
    if (!s.profiles) return;
    // het versienummer komt van het programma zelf, zodat het niet verjaart
    if (s.versie) { const v = $("#verLine"); if (v && v.dataset.v !== s.versie) {
      v.dataset.v = s.versie; v.firstChild.textContent = `KOGGE Monitor ${s.versie} ${T("bèta")} · `; } }
    $("#stProfiles").textContent = s.profiles.map(p => p.replace("CHAT-", "")).join(" + ");
    $("#identLine").textContent = Tf("luistert op {0} · 250–2500 Hz", s.profiles.join(", ")) +
      (s.post && s.post.aan ? Tf(" · luisterpost {0}", s.post.call) + (s.post.aantal ? Tf(" · {0} gemeld", s.post.aantal) : "") : "");
    $("#identLine").title = $("#identLine").textContent;
    $("#stBursts").textContent = s.bursts;
    $("#stHdr").textContent = s.hdrOK;
    $("#stBlk").textContent = Tf("{0} goed / {1} fout", s.blkOK, s.blkBad);
    $("#stMsgs").textContent = s.msgs;
    $("#stCand").textContent = s.cand;
    $("#stSince").textContent = s.sinceLast < 0 ? "—"
      : s.sinceLast < 60 ? Tf("{0} s geleden", Math.round(s.sinceLast))
        : Tf("{0} min geleden", Math.round(s.sinceLast / 60));
    $("#liveDot").className = "dot " + (s.sinceLast >= 0 && s.sinceLast < 30 ? "ok" : "");
    const C = $("#callList");
    C.innerHTML = s.calls.length
      ? s.calls.sort().map(c => {
          const l = laatstePer[c.toUpperCase()], jij = c.toUpperCase() === (S.myCall || "").toUpperCase();
          const w = l ? (k => `<span class="wimpel" style="background:${k.bg};color:${k.fg}">${fmtF(l.snr, 0)}</span>`)(snrKleur(l.snr))
            : `<span class="wimpel geen">—</span>`;
          const plek = l ? [l.prof ? l.prof.replace("CHAT-", "") : "", l.freq ? Math.round(l.freq) : ""].filter(Boolean).join(" · ") : "";
          return `<div class="hrd${jij ? " peer" : ""}"${l ? ` title="${esc(Tf("laatst {0}", l.utc || ""))}"` : ""}>${w}<b class="call">${esc(c)}</b>` +
            `${jij ? '<span class="jij">jij</span>' : ""}<span class="spacer"></span><span class="plek">${esc(plek)}</span></div>`;
        }).join("")
      : `<div class="empty">nog geen roepnamen</div>`;
    if (s.entries) s.entries.forEach(onthoud);
    if (!lijstGewist && !bursts.length && s.entries && s.entries.length) { bursts = s.entries; renderBursts(); }
  } catch (e) { }
}
setInterval(pollMon, 1500);
pollMon();

// ------------------------------------------------------------ bediening
$("#hdrProfile").onchange = e => {
  const v = e.target.value;
  api("profile", { text: v });
  // zoeken op één profiel betekent dat het andere voorbijkomt zonder dat
  // je het ziet; dat is de meest voorkomende reden voor een leeg scherm
  if (v !== "auto") {
    toast(Tf("Er wordt nu alleen op {0} gezocht — uitzendingen in de andere profielen ziet de monitor niet.", v));
  }
};
// de waterval leegmaken: het beeld, de wimpels en het gemiddelde spectrum
$("#btnWfWis").onclick = () => {
  wfx.fillStyle = "#0b1a33"; wfx.fillRect(0, 0, wf.width, wf.height);
  heardMarks = []; specAvg.fill(0); specFloor = null; specPiek.fill(0);
  if (wf3d) wf3d.wis();
  drawSpec(); drawOverlay();
};
$("#btnClear").onclick = () => {
  api("monClear"); bursts = []; lijstGewist = false; renderBursts();
  $("#msgLog").innerHTML = ""; toast("Logboek gewist", "ok");
};
$("#btnLearn").onclick = () => {
  const v = $("#learnCall").value.trim();
  if (!v) return;
  api("learn", { text: v.toUpperCase() });
  $("#learnCall").value = "";
  toast(Tf("{0} wordt voortaan herkend", v.toUpperCase()), "ok");
};
$("#learnCall").addEventListener("keydown", e => { if (e.key === "Enter") $("#btnLearn").click(); });
$("#btnDemo").onclick = () => { if (hdrCfg) pushHeader({ demoMode: !hdrCfg.demoMode }); };
$("#hdrIn").onchange = e => pushHeader({ audioIn: e.target.value });

// een opname van de online SDR laten nalopen
$("#btnWav").onclick = () => $("#wavFile").click();
$("#wavFile").onchange = async e => {
  const f = e.target.files[0];
  if (!f) return;
  const mb = (f.size / 1048576).toFixed(1);
  toast(Tf("Bezig met {0} ({1} MB)…", f.name, mb));
  wavBusy = true;
  try {
    // het bestand gaat ongewijzigd mee als body; geen base64, geen grens
    // van een paar tientallen megabytes meer
    const r = await fetch("/api/decodewav?name=" + encodeURIComponent(f.name), {
      method: "POST", headers: { "Content-Type": "application/octet-stream" }, body: f
    }).then(x => x.json());
    if (!r.ok) { toast(T("Mislukt:") + " " + T(r.error || "onbekende fout"), "err"); return; }
    const dur = r.seconds >= 60
      ? `${Math.floor(r.seconds / 60)} min ${Math.round(r.seconds % 60)} s`
      : `${Math.round(r.seconds)} s`;
    toast(Tf("{0} — {1}, {2}: {3} bursts gedecodeerd", f.name, r.info, dur, r.decoded), r.decoded ? "ok" : "err");
    // kwam er niets uit, dan is het enige nuttige antwoord wat er dan wél
    // in de opname stond; dat blijft staan tot je het wegklikt
    if (!r.decoded) wavUitleg(r.band, r.hint);
    else wavUitleg("", "");
  } catch (err) { toast(T("Mislukt:") + " " + err, "err"); }
  finally { wavBusy = false; wavProg(0); e.target.value = ""; }
};

function wavUitleg(band, hint) {
  const d = $("#wavUitleg");
  if (!band && !hint) { d.classList.add("hidden"); return; }
  $("#wavBand").textContent = band || "";
  $("#wavHint").textContent = hint || "";
  d.classList.remove("hidden");
}

// voortgangsbalk tijdens het doorzoeken van een bestand
let wavBusy = false;
function wavProg(pct) {
  const p = $("#progFill");
  p.classList.toggle("wav", pct > 0);
  p.style.width = pct + "%";
}

// --- de keuzelijst in de bovenbalk ----------------------------------------
let hdrCfg = null;
devs = { ins: [], outs: [], ports: [], rigs: [] };
function d_(a) { return a || []; }
function opts(sel, list, val, blank) {
  const l = [...list]; if (val && !l.includes(val)) l.unshift(val);
  sel.innerHTML = (blank ? `<option value="">${blank}</option>` : "") + l.map(v => `<option>${esc(v)}</option>`).join("");
  sel.value = val || "";
}
function fillHeader(c, d) {
  hdrCfg = c;
  // geen geluidsapparaten (Linux/Chromebook): dan is tabblad delen de weg
  const leeg = !d_(d.ins).length;
  opts($("#hdrIn"), d_(d.ins), leeg ? "" : c.audioIn,
    leeg ? "geen geluidsapparaten - deel een tabblad" : "Windows-standaard");
  $("#hdrIn").disabled = leeg;
  $("#hdrProfile").value = c.profile || "auto";
  $("#btnDemo").classList.toggle("off", !c.demoMode);
  $("#bandRow").innerHTML = (c.bands || []).map(b =>
    `<button data-b="${esc(b.name)}" title="${esc(b.name)} · dial ${fmtKHz(b.dialHz)} kHz">${esc(/cm$/.test(b.name) ? b.name.replace(/cm$/, " cm") : b.name.replace(/m$/, ""))}</button>`).join("");
  $$("#bandRow button").forEach(b => {
    b.onclick = () => api("band", { text: b.dataset.b }).then(() => { verversPostVelden(); }).then(() => toast(Tf("Zet de SDR op {0} kHz, USB", fmtKHz(bandDial(b.dataset.b))), "ok"));
    b.classList.toggle("on", b.dataset.b === S.postBand);
  });
  toonFavSel();
}
function loadHeader() {
  Promise.all([fetch("/api/config").then(r => r.json()), fetch("/api/devices").then(r => r.json())])
    .then(([c, d]) => { devs = d; cfg = c; fillHeader(c, d); });
}
function pushHeader(patch) {
  if (!hdrCfg) return;
  Object.assign(hdrCfg, patch);
  fetch("/api/config", { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify(hdrCfg) })
    .then(() => { toast("Opgeslagen", "ok"); loadHeader(); });
}

// ------------------------------------------------------------ instellingen
function openSettings(first) {
  Promise.all([fetch("/api/config").then(r => r.json()), fetch("/api/devices").then(r => r.json())]).then(([c, d]) => {
    cfg = c; devs = d; fillSettings(); $("#welcome").classList.toggle("hidden", !first);
    $("#settings").classList.remove("hidden");
  });
}
function closeSettings() { $("#settings").classList.add("hidden"); if (taalHerladen) { taalHerladen = false; herlaadNaTaal(); } }
$("#btnSettings").onclick = () => openSettings(false);
$("#setClose").onclick = $("#setCancel").onclick = closeSettings;
$$(".stab").forEach(t => t.onclick = () => {
  $$(".stab").forEach(x => x.classList.toggle("active", x === t));
  $$('.sbody[id^="s-"]').forEach(b => b.classList.toggle("hidden", b.id !== "s-" + t.dataset.s));
});
function fillSettings() {
  const leegIn = !d_(devs.ins).length;
  opts($("#cfgIn"), d_(devs.ins), leegIn ? "" : cfg.audioIn,
    leegIn ? "geen geluidsapparaten - deel een tabblad" : "Windows-standaard");
  $("#cfgIn").disabled = leegIn;
  $("#cfgBlanker").checked = !!cfg.blanker; $("#cfgNotch").checked = !!cfg.notch;
  $("#cfgMelden").checked = !!cfg.melden;
  $("#cfgUpdate").checked = cfg.updateKijken !== false;
  $("#cfgUpdateURL").value = cfg.updateURL || "";
  $("#postId").textContent = postIdVan(cfg) || "nog niet ingevuld";
  $("#cfgPostGrid").value = cfg.postGrid || "";
  $("#cfgPostDial").value = cfg.postDial ? String(cfg.postDial / 1000) : "";
  $("#cfgPostURL").value = cfg.postURL || "";
  postHulp();
  $("#cfgMeldURL").value = cfg.meldURL || "";
  $("#cfgMeldSleutel").value = cfg.meldSleutel || "";
  toonFavLijst();
}
function postIdVan(c) { return !c || !c.station ? "" : c.swl ? c.station : c.station + "/SDR"; }
function leesSettings() {
  const c = Object.assign({}, cfg);
  c.audioIn = $("#cfgIn").value;
  c.blanker = $("#cfgBlanker").checked; c.notch = $("#cfgNotch").checked;
  c.melden = $("#cfgMelden").checked;
  c.updateKijken = $("#cfgUpdate").checked; c.updateURL = $("#cfgUpdateURL").value.trim();
  c.postGrid = $("#cfgPostGrid").value.trim();
  c.postDial = dialHz($("#cfgPostDial").value);
  c.postURL = $("#cfgPostURL").value.trim();
  c.meldURL = $("#cfgMeldURL").value.trim();
  c.meldSleutel = $("#cfgMeldSleutel").value.trim();
  return c;
}
$("#setSave").onclick = () => {
  const c = leesSettings();
  if (c.melden && !c.postGrid) { toast("Vul de locator van de luisterpost in", "err"); return; }
  if (c.melden && !c.postDial) { toast("Vul de dialfrequentie van de ontvanger in", "err"); return; }
  fetch("/api/config", { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify(c) })
    .then(r => r.json()).then(j => {
      if (j.ok === false) { toast(j.msg || "Opslaan mislukt", "err"); return; }
      cfg = c; toast("Instellingen opgeslagen", "ok"); closeSettings(); loadHeader();
    });
};

// ------------------------------------------------------------ gebeurtenissen
let es, laatsteGebeurtenis = Date.now();

// Hartslagbewaking. De kern stuurt vier keer per seconde een statusbericht.
// Blijft dat weg, dan staat er iets stil - en dan moet je dat kunnen ZIEN,
// want een scherm met oude getallen erop ziet er precies zo uit als een
// werkend scherm. Dit is het verschil tussen "het programma hapert" en
// "ik kijk naar een plaatje van een minuut geleden".
function hartslag() {
  const stil = Date.now() - laatsteGebeurtenis;
  const weg = stil > 8000;
  const b = $("#verbindingWeg");
  if (b) {
    b.classList.toggle("hidden", !weg);
    if (weg) b.textContent = Tf("Geen verbinding met het programma - {0} s geen bericht. De getallen hieronder zijn oud.", Math.round(stil / 1000));
  }
  if (stil > 12000 && es) { // zelf opnieuw proberen
    try { es.close(); } catch (e) {}
    connectEvents();
  }
}
setInterval(hartslag, 1000);

function connectEvents() {
  es = new EventSource("/events");
  es.addEventListener("state", e => { laatsteGebeurtenis = Date.now(); onState(JSON.parse(e.data)); });
  es.addEventListener("wf", e => wfLine(JSON.parse(e.data).b));
  es.addEventListener("monburst", e => addBurst(JSON.parse(e.data)));
  es.addEventListener("monmsg", e => onMsg(JSON.parse(e.data)));
  es.addEventListener("swl", e => { swlRegels.unshift(JSON.parse(e.data)); swlRegels = swlRegels.slice(0, 200); toonSwl(); });
  // wat er al meegelezen is terughalen, anders is het venster leeg terwijl
  // de bursts er wel staan (bijvoorbeeld na het openen van een WAV)
  fetch("/api/monmsgs").then(r => r.json()).then(d => (d.msgs || []).forEach(onMsg)).catch(() => {});
  es.addEventListener("notice", e => toast(JSON.parse(e.data).text, "err"));
  es.addEventListener("wavprog", e => { if (wavBusy) wavProg(JSON.parse(e.data).pct); });
  es.onmessage = () => { laatsteGebeurtenis = Date.now(); };
  es.onopen = () => { laatsteGebeurtenis = Date.now(); };
  es.onerror = () => { try { es.close(); } catch (e) {} setTimeout(connectEvents, 1500); };
}
connectEvents();

fetch("/api/config").then(r => r.json()).then(c => {
  cfg = c;
  if (!c.station) openIdent(true);
});
loadHeader();

document.addEventListener("keydown", e => {
  if (e.key === "Escape" && !$("#settings").classList.contains("hidden")) closeSettings();
});

// ------------------------------------------- audio uit een gedeeld tabblad
//
// De eenvoudigste weg naar een online SDR: deel het tabblad waarin de WebSDR
// draait, met "audio van tabblad" aan. De pagina vangt die klank op, maakt er
// mono 12 kHz van en stuurt de monsters naar de kern. Zo is er geen virtuele
// geluidskabel en geen Stereo Mix nodig.
let shareCtx = null, shareStream = null, shareNode = null, shareBuf = [], shareRate = 0;

async function startShare() {
  if (!navigator.mediaDevices || !navigator.mediaDevices.getDisplayMedia) {
    toast("Deze browser kan geen tabblad delen", "err");
    return;
  }
  try {
    shareStream = await navigator.mediaDevices.getDisplayMedia({
      video: true, audio: { echoCancellation: false, noiseSuppression: false, autoGainControl: false }
    });
  } catch (e) { toast("Delen afgebroken", "err"); return; }
  if (!shareStream.getAudioTracks().length) {
    stopShare();
    toast("Er werd geen audio meegedeeld — zet \"audio van tabblad delen\" aan", "err");
    return;
  }
  // het beeld hebben we niet nodig
  shareStream.getVideoTracks().forEach(t => t.stop());
  shareCtx = new (window.AudioContext || window.webkitAudioContext)();
  shareRate = shareCtx.sampleRate;
  const src = shareCtx.createMediaStreamSource(shareStream);
  shareNode = shareCtx.createScriptProcessor(4096, 1, 1);
  shareNode.onaudioprocess = ev => {
    const d = ev.inputBuffer.getChannelData(0);
    shareBuf.push(new Float32Array(d));
  };
  src.connect(shareNode);
  shareNode.connect(shareCtx.destination);   // nodig om te blijven lopen
  shareStream.getAudioTracks()[0].onended = stopShare;
  shareTimer = setInterval(flushShare, 250);
  $("#btnShare").classList.add("aan");
  $("#btnShare").textContent = "Delen actief";
  $("#btnShare2").classList.add("hidden");
  $("#btnStopShare").classList.remove("hidden");
  toast("Audio van het gedeelde tabblad komt binnen", "ok");
}
let shareTimer = null;
async function flushShare() {
  if (!shareBuf.length) return;
  let n = 0;
  for (const b of shareBuf) n += b.length;
  const all = new Float32Array(n);
  let o = 0;
  for (const b of shareBuf) { all.set(b, o); o += b.length; }
  shareBuf = [];
  const pcm = new Int16Array(all.length);
  for (let i = 0; i < all.length; i++) {
    let v = all[i] * 32767;
    pcm[i] = v > 32767 ? 32767 : v < -32768 ? -32768 : v;
  }
  try {
    await fetch("/api/audio?rate=" + Math.round(shareRate), {
      method: "POST", headers: { "Content-Type": "application/octet-stream" }, body: pcm.buffer
    });
  } catch (e) { }
}
function stopShare() {
  if (shareTimer) { clearInterval(shareTimer); shareTimer = null; }
  if (shareNode) { try { shareNode.disconnect(); } catch (e) { } shareNode = null; }
  if (shareCtx) { try { shareCtx.close(); } catch (e) { } shareCtx = null; }
  if (shareStream) { shareStream.getTracks().forEach(t => t.stop()); shareStream = null; }
  shareBuf = [];
  $("#btnShare").classList.remove("aan");
  $("#btnShare").textContent = "SDR-tabblad delen…";
  $("#btnShare2").classList.remove("hidden");
  $("#btnStopShare").classList.add("hidden");
}
$("#btnShare").onclick = () => (shareStream ? stopShare() : startShare());
$("#btnShare2").onclick = startShare;
$("#btnStopShare").onclick = stopShare;

// --- licht of donker -------------------------------------------------------
// Dag (licht, standaard) en nacht (donker), zoals in KOGGE Chat. De keuze
// blijft in dit venster bewaard.
function setTheme(naam) {
  naam = naam === "nacht" ? "nacht" : "dag";
  const b = document.body.classList;
  b.remove("dag", "nacht", "light"); b.add(naam);
  if (naam === "dag") b.add("light");
  try { localStorage.setItem("koggeThema", naam); } catch (e) { }
  drawOverlay(); drawSpec();
}
try { setTheme(localStorage.getItem("koggeThema") || "dag"); } catch (e) { }
$("#btnTheme").onclick = () => setTheme(document.body.classList.contains("nacht") ? "dag" : "nacht");

// --- luisterpost: proefmelding ---------------------------------------------
// Dialfrequentie: "14.083" of "14,083" is MHz, "14083" kHz, "14083000" Hz.
function leesDial(v) {
  v = String(v || "").trim();
  if (/^\d{1,4}[.,]\d+$/.test(v)) return Math.round(parseFloat(v.replace(",", ".")) * 1e6);
  return +v.replace(/[^0-9]/g, "") || 0;
}
// Amateurbanden (IARU regio 1), om te laten zien hoe de dial gelezen wordt.
const HAMBAND = [[1810e3, 2000e3, "160 m"], [3500e3, 3800e3, "80 m"], [5351.5e3, 5366.5e3, "60 m"],
  [7000e3, 7200e3, "40 m"], [10100e3, 10150e3, "30 m"], [14000e3, 14350e3, "20 m"],
  [18068e3, 18168e3, "17 m"], [21000e3, 21450e3, "15 m"], [24890e3, 24990e3, "12 m"],
  [28000e3, 29700e3, "10 m"], [50000e3, 54000e3, "6 m"], [70000e3, 70500e3, "4 m"],
  [144000e3, 146000e3, "2 m"], [430000e3, 440000e3, "70 cm"], [1240000e3, 1300000e3, "23 cm"]];
function dialHz(v) {           // zelfde regels als het programma (postDialHz)
  let n = leesDial(v);
  if (n <= 0) return 0;
  if (n < 1000) n *= 1e6; else if (n < 1e6) n *= 1e3;
  return n;
}
function postHulp() {
  const el = $("#dialUitleg"), hz = dialHz($("#cfgPostDial").value);
  if (!hz) { el.className = "veldhulp"; el.textContent = "14083 (kHz) of 14.083 (MHz)"; return; }
  const b = HAMBAND.find(([a, z]) => hz >= a && hz <= z);
  const mhz = (hz / 1e6).toLocaleString("nl-NL", { minimumFractionDigits: 3, maximumFractionDigits: 4 });
  el.className = "veldhulp " + (b ? "goed" : "fout");
  el.textContent = b ? `= ${mhz} MHz, ${b[2]}` : Tf("= {0} MHz: dat ligt in geen amateurband; klopt het aantal cijfers?", mhz);
}
$("#cfgPostDial").addEventListener("input", postHulp);

$("#btnMeldTest").onclick = async () => {
  const el = $("#meldStand");
  el.className = "muted"; el.textContent = "bezig…";
  // eerst opslaan, anders proeft hij met de oude instellingen
  const c = leesSettings();
  await fetch("/api/config", { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify(c) });
  try { cfg = await fetch("/api/config").then(r => r.json()); fillSettings(); } catch (e) { }
  const r = await fetch("/api/cmd", { method: "POST", headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ cmd: "meldTest" }) }).then(r => r.json()).catch(() => null);
  if (r && !r.ok && /^OK:/.test(r.msg || "")) { r.ok = true; r.msg = r.msg.slice(3); }
  if (!r || !r.ok) {
    el.className = "err"; el.textContent = T((r && r.msg) || "melden mislukt");
    return;
  }
  el.className = "ok"; el.textContent = T(r.msg || "gelukt — de melding is aangekomen");
};

// --- nieuwe versie: een balk rechtsboven, eenmaal per versie ---------------
function toonUpdate(u) {
  const balk = $("#updatebalk");
  if (!balk) return;
  const stand = $("#updateStand");
  if (stand && u) {
    stand.textContent = u.fout ? " " + T("Laatste poging:") + " " + u.fout
      : u.gekeken ? " " + Tf("Laatst gekeken: {0} UTC.", u.gekeken) : "";
  }
  if (!u || !u.versie || u.weg) { balk.classList.add("hidden"); return; }
  const nieuw = u.nieuw ? (u.nieuw[TAALNU] || (TAALNU === "nl" ? u.nieuw.nl : u.nieuw.en) || u.nieuw.nl || "") : "";
  $("#updateTekst").textContent = " " + Tf("{0} staat klaar", `${u.versie}${u.fase ? " " + u.fase : ""}`) +
    (nieuw ? " — " + nieuw : "") + " ";
  $("#updateLink").href = u.bestand || u.pagina || "https://koggemode.org/";
  balk.classList.remove("hidden");
}
$("#updateWeg").onclick = () => { $("#updatebalk").classList.add("hidden"); api("monUpdateWeg"); };
$("#btnUpdateNu").onclick = async () => {
  const stand = $("#updateStand");
  if (stand) stand.textContent = " " + T("Even kijken…");
  const r = await api("monUpdateNu");
  if (stand && r && r.ok === false) stand.textContent = " " + T(r.err || "het lukte niet");
};

// --- beeldvullend ------------------------------------------------------------
// Zonder Windows-balken, zoals de Spot-kaart. Esc of F11 brengt je terug. Een
// browser staat dit alleen toe na een klik of toets, daarom een knop.
function volAanUit() {
  if (document.fullscreenElement) document.exitFullscreen().catch(() => {});
  else document.documentElement.requestFullscreen({ navigationUI: "hide" }).catch(() => {});
}
document.getElementById("btnVol").onclick = volAanUit;
document.addEventListener("keydown", e => {
  if (e.key === "F11") { e.preventDefault(); volAanUit(); }
});
document.addEventListener("fullscreenchange", () => {
  const vol = !!document.fullscreenElement;
  document.body.classList.toggle("vol", vol);
  const tt = x => typeof T === "function" ? T(x) : x;
  document.getElementById("btnVol").title = tt(vol ? "Terug naar het venster (Esc)" : "Beeldvullend (F11 of Esc terug)");
  window.dispatchEvent(new Event("resize"));
});

// --- band en luisterpost in de balk ----------------------------------------
// kHz zonder duizendtalpunt (7051, niet 7.051: in het Engels leest dat als
// zeven kHz), met een decimaal zoals de taal hem schrijft
const fmtKHz = hz => hz ? (hz / 1000).toLocaleString(typeof TAALNU === "string" && TAALNU === "en" ? "en-GB" : "nl-NL",
  { maximumFractionDigits: 1, useGrouping: false }) : "—";
function bandDial(naam) { const b = ((hdrCfg || cfg || {}).bands || []).find(x => x.name === naam); return b ? b.dialHz : 0; }
let postGezien = "";
function toonPost(s) {
  $$("#bandRow button").forEach(b => b.classList.toggle("on", b.dataset.b === s.postBand));
  // de vakjes niet overschrijven terwijl je erin typt
  const sleutel = `${s.postGrid}|${s.postDial}`;
  if (sleutel !== postGezien) {
    postGezien = sleutel;
    if (document.activeElement !== $("#postGrid")) $("#postGrid").value = s.postGrid || "";
    if (document.activeElement !== $("#postDial")) $("#postDial").value = s.postDial ? String(s.postDial / 1000) : "";
    toonFavSel();
  }
  const band = s.postBand ? s.postBand.replace(/cm$/, " cm").replace(/(\d)m$/, "$1 m") : "";
  $("#postTxt").textContent = !s.postDial ? T("vul locator en dial van de SDR in")
    : `${band}${band ? " · " : ""}${fmtKHz(s.postDial)} kHz USB${s.postGrid ? "" : " · " + T("locator ontbreekt")}`;
}
async function zetPost(grid, dial, stil) {
  const r = await api("post", { text: grid || "", hz: dial || 0 });
  if (r && r.ok) {
    if (!stil) toast("Luisterpost bijgewerkt", "ok");
    await verversPostVelden();
  }
  return r;
}
// wat in de balk verandert, staat meteen ook in Instellingen → Luisterpost
async function verversPostVelden() {
  try {
    const c = await fetch("/api/config").then(r => r.json());
    if (!cfg) cfg = c;
    Object.assign(cfg, { postGrid: c.postGrid, postDial: c.postDial, postURL: c.postURL, band: c.band });
    if (!$("#settings").classList.contains("hidden")) {
      $("#cfgPostGrid").value = c.postGrid || "";
      $("#cfgPostDial").value = c.postDial ? String(c.postDial / 1000) : "";
      $("#cfgPostURL").value = c.postURL || "";
      postHulp();
    }
  } catch (e) { }
}
$("#postZet").onclick = () => zetPost($("#postGrid").value.trim(), dialHz($("#postDial").value));
["#postGrid", "#postDial"].forEach(id => {
  $(id).addEventListener("keydown", e => { if (e.key === "Enter") { e.preventDefault(); $(id).blur(); } });
  // na het typen (veld verlaten of Enter) meteen doorvoeren, ook zonder op Zet te drukken
  $(id).addEventListener("change", () => {
    const g = $("#postGrid").value.trim(), d = dialHz($("#postDial").value);
    if ((g && g.toUpperCase() !== (S.postGrid || "").toUpperCase()) || (d && d !== S.postDial)) zetPost(g, d);
  });
});

// --- favoriete SDR's ---------------------------------------------------------
function favs() { return (cfg && cfg.favorieten) || []; }
function toonFavSel() {
  const sel = $("#favSel"), lijst = favs();
  const g = (S.postGrid || "").toUpperCase(), d = S.postDial || 0;
  const hier = lijst.findIndex(f => (f.grid || "").toUpperCase() === g && f.dial === d);
  sel.innerHTML = `<option value="">${lijst.length ? "favoriete SDR…" : "nog geen favorieten"}</option>` +
    lijst.map((f, i) => `<option value="${i}" title="${esc(f.naam)} · ${esc(f.grid || "?")} · ${fmtKHz(f.dial)} kHz">${esc(f.naam)} · ${esc(f.grid || "?")}</option>`).join("");
  sel.value = hier >= 0 ? String(hier) : "";
}
$("#favSel").onchange = e => {
  const f = favs()[+e.target.value];
  if (!f) return;
  api("postURL", { text: f.url || "" }).then(() => zetPost(f.grid, f.dial));
};
function bewaarFavs(lijst) {
  cfg.favorieten = lijst;
  if (hdrCfg) hdrCfg.favorieten = lijst;
  return api("favorieten", { text: JSON.stringify(lijst) }).then(() => { toonFavSel(); toonFavLijst(); });
}
$("#favBewaar").onclick = () => {
  const grid = $("#postGrid").value.trim(), dial = dialHz($("#postDial").value);
  if (!grid || !dial) { toast("Vul eerst locator en dial van de SDR in", "err"); return; }
  vraagNaam(grid, dial);
};
// een klein venster om de naam te vragen (geen prompt(): dat blokkeert het venster)
function vraagNaam(grid, dial) {
  let d = $("#favDlg");
  if (!d) {
    d = document.createElement("div"); d.id = "favDlg"; d.className = "modal";
    d.innerHTML = `<div class="dialog" style="width:440px"><div class="dhead"><h2>SDR bewaren</h2></div>
      <div class="sbody"><label>Naam<input id="favNaam" maxlength="40" placeholder="bijv. Twente WebSDR"></label>
      <label>Website (mag leeg)<input id="favUrl" spellcheck="false" placeholder="http://websdr.ewi.utwente.nl:8901/"></label>
      <p class="note" id="favInfo"></p></div>
      <div class="dfoot"><button class="ghost" id="favAnn">Annuleren</button><button class="primary" id="favOk">Bewaren</button></div></div>`;
    document.body.appendChild(d);
    $("#favAnn").onclick = () => d.classList.add("hidden");
  }
  $("#favNaam").value = ""; $("#favUrl").value = (cfg && cfg.postURL) || "";
  $("#favInfo").textContent = `${T("Locator")} ${grid.toUpperCase()} · ${T("dial")} ${fmtKHz(dial)} kHz`;
  d.classList.remove("hidden"); $("#favNaam").focus();
  $("#favOk").onclick = () => {
    const naam = $("#favNaam").value.trim();
    if (!naam) { $("#favNaam").focus(); return; }
    const lijst = favs().filter(f => f.naam.toLowerCase() !== naam.toLowerCase());
    lijst.push({ naam, url: $("#favUrl").value.trim(), grid, dial });
    lijst.sort((a, b) => a.naam.localeCompare(b.naam));
    bewaarFavs(lijst).then(() => toast(Tf("{0} bewaard", naam), "ok"));
    d.classList.add("hidden");
  };
}
$("#favOpen").onclick = () => {
  const i = $("#favSel").value, f = i !== "" ? favs()[+i] : null;
  if (!f && !(cfg && cfg.postURL)) { const u = $("#cfgPostURL"); if (u && u.value) cfg.postURL = u.value; }
  const url = (f && f.url) || (cfg && cfg.postURL);
  if (!url) { toast("Geen website bekend voor deze SDR; vul hem in bij Instellingen → Luisterpost", "err"); return; }
  window.open(url, "_blank", "noopener");
};
function toonFavLijst() {
  const L = $("#favLijst"); if (!L) return;
  const lijst = favs();
  L.innerHTML = lijst.length ? lijst.map((f, i) => `<div class="favrij"><b>${esc(f.naam)}</b><span>${esc(f.grid || "")}</span>
      <span>${fmtKHz(f.dial)} kHz</span><span class="url">${esc(f.url || "")}</span>
      <button class="ghost small" data-i="${i}" title="Verwijderen">✕</button></div>`).join("")
    : `<div class="empty">nog geen favorieten</div>`;
  $$("#favLijst button").forEach(b => b.onclick = () => bewaarFavs(favs().filter((_, i) => i !== +b.dataset.i)));
}

// --- eenmalig: wie luistert er -----------------------------------------------
function identSoort() { return ($$('input[name="identSoort"]').find(x => x.checked) || {}).value || "ham"; }
function identHulp() {
  const swl = identSoort() === "swl", v = $("#identIn").value.trim().toUpperCase();
  $("#identLbl").firstChild.textContent = T(swl ? "Luisternummer" : "Roepnaam");
  $("#identIn").placeholder = swl ? "NL-12345" : "PA3TEST";
  $("#identVb").textContent = swl ? (v || "NL-12345") : (v || "PA3TEST") + "/SDR";
  $("#identUitleg").firstChild.textContent = T("Op de kaart verschijn je als") + " ";
  $("#identUitleg").lastChild.textContent = T(swl ? ": je luisternummer, zoals het is." :
    ": /SDR komt er vanzelf achter, zodat iedereen ziet dat het een ontvanger is en geen zender.");
}
$$('input[name="identSoort"]').forEach(r => r.onchange = identHulp);
$("#identIn").addEventListener("input", identHulp);
$("#identIn").addEventListener("keydown", e => { if (e.key === "Enter") $("#identOk").click(); });
let identEerst = false;
function openIdent(eerst) {
  identEerst = eerst;
  const swl = !!(cfg && cfg.swl);
  $$('input[name="identSoort"]').forEach(r => r.checked = r.value === (swl ? "swl" : "ham"));
  $("#identIn").value = (cfg && cfg.station) || "";
  $("#identFout").textContent = "";
  $("#identAnnuleer").classList.toggle("hidden", eerst);
  identHulp();
  $("#identDlg").classList.remove("hidden");
  $("#identIn").focus();
}
$("#identAnnuleer").onclick = () => $("#identDlg").classList.add("hidden");
$("#btnIdent").onclick = () => openIdent(false);
$("#identOk").onclick = async () => {
  const swl = identSoort() === "swl";
  let v = $("#identIn").value.trim().toUpperCase().replace(/\/SDR$/, "");
  const ok = swl ? /^[A-Z]{1,5}-[A-Z0-9]{1,8}$/.test(v) && /\d/.test(v) : /^[A-Z0-9]{1,3}[0-9][A-Z0-9]{0,3}[A-Z]$/.test(v);
  if (!ok) {
    $("#identFout").textContent = T(swl ? "Een luisternummer ziet eruit als NL-12345 (land, streepje, nummer)."
      : "Dat lijkt geen roepnaam. Luister je zonder roepnaam? Kies dan Luisteraar (SWL).");
    return;
  }
  const c = Object.assign({}, cfg, { station: v });
  const j = await fetch("/api/config", { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify(c) })
    .then(r => r.json()).catch(() => null);
  if (!j || j.ok === false) { $("#identFout").textContent = T((j && j.msg) || "Opslaan mislukt"); return; }
  cfg = await fetch("/api/config").then(r => r.json());
  $("#identDlg").classList.add("hidden");
  loadHeader();
  if (!$("#settings").classList.contains("hidden")) fillSettings();
  toast(Tf("Deze luisterpost heet {0}", postIdVan(cfg)), "ok");
  if (identEerst) openSettings(true);
};

// --- luisterlogboek ----------------------------------------------------------
let swlRegels = [];
const tijdUtc = t => new Date(t * 1000).toISOString().slice(11, 16);
const datumUtc = t => new Date(t * 1000).toISOString().slice(0, 10);
function toonSwl() {
  const L = $("#swlLijst");
  if (!swlRegels.length) { L.innerHTML = `<div class="empty">nog niets gelogd</div>`; return; }
  L.innerHTML = swlRegels.slice(0, 60).map(r => {
    const k = snrKleur(r.snr);
    return `<div class="swlrij" title="${esc(datumUtc(r.t))} · ${esc(r.mode)} · ${T("via")} ${esc(r.post || "")}">
      <span class="t">${tijdUtc(r.t)}</span><span class="wimpel" style="background:${k.bg};color:${k.fg}">${fmtF(r.snr, 0)}</span>
      <b class="call">${esc(r.call)}</b><span class="g">${esc(r.grid || "")}</span><span class="spacer"></span>
      <span class="plek">${esc((r.band || "").replace(/cm$/, " cm"))}${r.km ? " · " + r.km + " km" : ""}</span></div>`;
  }).join("");
}
function laadSwl() { fetch("/api/swllog?n=60").then(r => r.json()).then(j => { swlRegels = j.regels || []; toonSwl(); }).catch(() => {}); }
laadSwl();

// --- statistiek per station --------------------------------------------------
let statsData = [], statsSort = "laatst", statsOm = true, statsCall = "";
function openStats(call) {
  statsCall = call || "";
  $("#statsZoek").value = statsCall;
  fetch("/api/stats").then(r => r.json()).then(j => {
    statsData = j.stations || []; toonStats();
    $("#statsDlg").classList.remove("hidden");
  });
}
function toonStats() {
  const q = $("#statsZoek").value.trim().toUpperCase();
  let l = statsData.filter(s => !q || s.call.includes(q));
  const k = statsSort === "km" ? "maxKm" : statsSort;
  l.sort((a, b) => { const x = a[k] ?? "", y = b[k] ?? ""; const v = typeof x === "string" ? x.localeCompare(y) : x - y; return statsOm ? -v : v; });
  const lijstje = o => Object.entries(o || {}).sort((a, b) => b[1] - a[1]).map(([n, c]) => `${n.replace("CHAT-", "")}<small>×${c}</small>`).join(" ");
  $("#statsBody").innerHTML = l.map(s => {
    const kb = snrKleur(s.beste), kg = snrKleur(s.gem);
    return `<tr${s.demo ? ' class="demo"' : ""}><td class="call">${esc(s.call)}</td><td>${esc(s.grid || "")}</td>
      <td>${s.maxKm ? s.maxKm.toLocaleString("nl-NL") + " km" : "—"}</td><td>${s.bursts}</td>
      <td><span class="wimpel" style="background:${kb.bg};color:${kb.fg}">${fmtF(s.beste, 0)}</span></td>
      <td><span class="wimpel" style="background:${kg.bg};color:${kg.fg}">${fmtF(s.gem, 1)}</span></td>
      <td class="note">${lijstje(s.banden)}</td><td class="note">${lijstje(s.modi)}</td>
      <td>${datumUtc(s.eerst)} ${tijdUtc(s.eerst)}</td><td>${datumUtc(s.laatst)} ${tijdUtc(s.laatst)}</td></tr>`;
  }).join("");
  $("#statsLeeg").classList.toggle("hidden", l.length > 0);
}
$("#btnStats").onclick = () => openStats("");
$("#statsSluit").onclick = () => $("#statsDlg").classList.add("hidden");
$("#statsZoek").addEventListener("input", toonStats);
$$("#statsDlg th[data-k]").forEach(th => th.onclick = () => {
  if (statsSort === th.dataset.k) statsOm = !statsOm; else { statsSort = th.dataset.k; statsOm = !["call", "grid"].includes(statsSort); }
  toonStats();
});
let statsWisKlaar = 0;
$("#statsWis").onclick = () => {
  // twee keer klikken binnen vijf seconden: geen confirm(), die blokkeert het venster
  if (Date.now() - statsWisKlaar > 5000) { statsWisKlaar = Date.now(); toast("Nog een keer klikken om de statistiek op nul te zetten"); return; }
  statsWisKlaar = 0;
  api("statsWis").then(() => { statsData = []; toonStats(); toast("Statistiek op nul", "ok"); });
};
$("#callList").addEventListener("click", e => { const h = e.target.closest(".hrd"); if (h) openStats(h.querySelector(".call").textContent); });
document.addEventListener("keydown", e => {
  if (e.key === "Escape") { $("#statsDlg").classList.add("hidden"); const f = $("#favDlg"); if (f) f.classList.add("hidden"); }
});

// --- taal ----------------------------------------------------------------------
function kiesTaal(code, bewaar) {
  zetTaal(code);
  $("#hdrTaal").value = TAALNU; $("#cfgTaal").value = TAALNU;
  if (cfg) cfg.taal = TAALNU;
  if (bewaar) api("taal", { text: TAALNU });
  toonFavSel(); toonSwl();
  if (S && S.postID !== undefined) toonPost(S);
  renderBursts(); pollMon();
  if (nieuwsNu) toonNieuws({ nieuws: nieuwsNu });
}
$("#hdrTaal").onchange = e => { kiesTaal(e.target.value, true); herlaadNaTaal(); };
$("#cfgTaal").onchange = e => { kiesTaal(e.target.value, true); taalHerladen = true; };
fetch("/api/config").then(r => r.json()).then(c => { if (c.taal) kiesTaal(c.taal, false); else kiesTaal(standaardTaal(), true); });

// --- nieuws van de website -------------------------------------------------
// Staat er in het versiebestand een bericht dat je nog niet geopend hebt, dan
// kleurt de knop Nieuws oranje. Geen venster, geen geluid: alleen de kleur.
// Een klik opent de pagina in de browser; daarna is de knop weer gewoon.
let nieuwsNu = null;
function toonNieuws(u) {
  const k = document.getElementById("btnNieuws");
  if (!k) return;
  const n = u && u.nieuws;
  if (!n || !n.url) { k.hidden = true; return; }
  nieuwsNu = n;
  k.hidden = false;
  k.href = n.url;
  const kop = (n.kop && (n.kop[TAALNU] || n.kop.en || n.kop.nl)) || "";
  k.title = kop ? kop + " (" + n.datum + ")" : n.datum;
  k.classList.toggle("nieuw", !!n.nieuw);
}
document.getElementById("btnNieuws").addEventListener("click", () => {
  const k = document.getElementById("btnNieuws");
  k.classList.remove("nieuw");
  if (nieuwsNu) nieuwsNu.nieuw = false;
  fetch("/api/cmd", { method: "POST", headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ cmd: "nieuwsGezien" }) }).catch(() => {});
});

// --- de knop Handleiding: de handleiding in de taal van het scherm ---------------
// (Italiaans heeft nog geen eigen handleiding; die pagina valt terug op Engels)
document.getElementById("btnHandleiding").addEventListener("click", e => {
  e.currentTarget.href = "uitleg.html?taal=" + (typeof TAALNU === "string" ? TAALNU : "nl");
});

// --- linkerkolom in- en uitklappen; de stand wordt onthouden ----------------
(function () {
  const k = $("#btnLinksKlap");
  const zet = dicht => {
    document.body.classList.toggle("linksdicht", dicht);
    k.textContent = dicht ? "▶" : "◀";
    k.setAttribute("aria-expanded", String(!dicht));
  };
  try { zet(localStorage.getItem("koggeLinksDicht") === "1"); } catch (e) { }
  k.onclick = () => {
    const dicht = !document.body.classList.contains("linksdicht");
    zet(dicht);
    try { localStorage.setItem("koggeLinksDicht", dicht ? "1" : ""); } catch (e) { }
  };
})();

// --- waterval hoger of lager slepen; de hoogte wordt onthouden --------------
(function () {
  const g = $("#wfGreep"), w = $("#wfWrap"), stijl = document.documentElement.style;
  let hoogte = 0; // 0 = de gewone hoogte
  const zet = h => {
    hoogte = h;
    if (h) stijl.setProperty("--wfh", h + "px"); else stijl.removeProperty("--wfh");
  };
  const bewaar = () => { try { localStorage.setItem("koggeWfHoogte", hoogte ? String(hoogte) : ""); } catch (e) { } };
  try { const h = +localStorage.getItem("koggeWfHoogte"); if (h > 0) zet(h); } catch (e) { }
  let sleep = null;
  g.addEventListener("pointerdown", e => {
    e.preventDefault();
    sleep = { y: e.clientY, h: w.getBoundingClientRect().height };
    g.setPointerCapture(e.pointerId);
  });
  g.addEventListener("pointermove", e => {
    if (!sleep || e.clientY === sleep.y) return;
    const max = Math.max(120, Math.round(window.innerHeight * 0.5)); // zelfde grens als in style.css
    zet(Math.max(120, Math.min(max, Math.round(sleep.h + e.clientY - sleep.y))));
  });
  const los = () => { if (sleep) { sleep = null; bewaar(); } };
  g.addEventListener("pointerup", los);
  g.addEventListener("pointercancel", los);
  g.addEventListener("dblclick", () => { zet(0); bewaar(); });
})();

// --- nu in de lucht ---------------------------------------------------------
// De stations die de stationskaart het afgelopen halfuur zag zenden, zoals in
// KOGGE Chat. Een klik zet band en dial van de luisterpost zo dat het station
// in de waterval valt; de online SDR zelf stem je met de hand af.
let actiefData = [];
async function haalActief() {
  let d;
  try { d = await fetch("/api/actief").then(r => r.json()); } catch (e) { return; }
  actiefData = d.stations || [];
  const L = $("#actiefLijst");
  L.innerHTML = actiefData.map((s, i) => `
    <div class="ar${s.geleden < 180 ? " vers" : ""}" data-i="${i}" title="${esc(T("Klik: band en dial van de luisterpost op dit station zetten") + (s.grid ? " · " + s.grid : "") + (s.snr != null ? " · " + s.snr + " dB" : ""))}">
      <b>${esc(s.call)}</b><span>${esc(s.band)}</span>
      <span class="fq">${(s.freq / 1000).toFixed(1)} kHz</span><span>${esc((s.mode || "").replace("CHAT-", ""))}</span>
      <span class="st">${s.geleden < 60 ? T("nu") : Math.round(s.geleden / 60) + " min"}</span>
    </div>`).join("");
  $("#actiefHint").textContent = d.fout ? T("Stationskaart niet bereikbaar")
    : T("Nog niemand gezien in het afgelopen halfuur.");
  $("#actiefHint").classList.toggle("hidden", actiefData.length > 0 && !d.fout);
  for (const r of L.querySelectorAll(".ar")) r.onclick = () => luisterNaar(actiefData[+r.dataset.i]);
}
// luisterNaar zet de luisterpost op de band van het station, met een dial
// waarbij het station tussen 300 en 2400 Hz in de waterval valt.
async function luisterNaar(s) {
  if (!s) return;
  await api("band", { text: s.band });
  let dial = bandDial(s.band);
  const toon = s.freq - dial;
  if (!dial || toon < 300 || toon > 2400) dial = s.freq - 1000;
  await zetPost($("#postGrid").value.trim(), dial, true);
  toast(Tf("{0}: zet de SDR op {1} kHz, USB", s.call, fmtKHz(dial)), "ok");
}
$("#btnActiefVers").onclick = () => { haalActief(); };
haalActief();
setInterval(haalActief, 60000);

// --- taalwissel: het scherm opnieuw laden ---------------------------------
// Niet elke tekst op het scherm wordt bij een taalwissel opnieuw opgebouwd;
// sommige worden gemaakt als er iets binnenkomt. Daarom laadt het programma
// na een taalwissel zichzelf opnieuw, zoals F5 (19-12-2026). Met de keuze
// bovenin meteen; binnen Instellingen pas bij het sluiten, zodat andere
// wijzigingen daar niet verloren gaan. Wat er in het invoerveld stond, blijft.
let taalHerladen = false;
function herlaadNaTaal() {
  try {
    const t = document.getElementById("chatText");
    if (t && t.value) sessionStorage.setItem("koggeInvoer", t.value);
  } catch (e) { }
  setTimeout(() => location.reload(), 300); // even tijd om de keuze te bewaren
}
try {
  const v = sessionStorage.getItem("koggeInvoer");
  if (v !== null) {
    sessionStorage.removeItem("koggeInvoer");
    const t = document.getElementById("chatText");
    if (t) t.value = v;
  }
} catch (e) { }

// --- SDR zoeken (1.1): de bekendste sites met online ontvangers ------------
$("#btnSdrZoek").onclick = () => $("#sdrDlg").classList.remove("hidden");
$("#sdrClose").onclick = $("#sdrKlaar").onclick = () => $("#sdrDlg").classList.add("hidden");
