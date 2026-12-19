// KOGGE Monitor - meeluisteren met KOGGE Chat
// Copyright (c) 2026 Richard A. Hendriksen, PD3RAH
// Vrije software onder de MIT-licentie; zie het bestand LICENSE.

// De 3D-waterval: dezelfde regels als de gewone waterval, maar als een
// landschap. Vooraan de nieuwste regel, naar achteren en omhoog de
// geschiedenis; de hoogte is de sterkte.
//
// Geen camera: de voorste regel ligt altijd precies onder de frequentieschaal
// van het spectrum en loopt over de volle breedte, zodat 1500 Hz in het
// landschap ook onder 1500 Hz in de schaal staat. Oudere regels schuiven naar
// achteren, komen hoger te liggen en worden smaller, zoals in perspectief.
//
// Pure WebGL 2, geen bibliotheek: het programma moet ook zonder internet
// werken. Kan de computer geen WebGL 2, dan geeft maakWf3D null terug en
// blijft de gewone waterval de enige keuze.

function maakWf3D(canvas) {
  const gl = canvas.getContext("webgl2", { antialias: true, alpha: false, preserveDrawingBuffer: false });
  if (!gl || gl.getParameter(gl.MAX_VERTEX_TEXTURE_IMAGE_UNITS) < 1) return null;

  const COLS = 512, ROWS = 200;

  // ---------------------------------------------------------- shaders
  // aUV.x: frequentie 0..1 (links..rechts), aUV.y: leeftijd 0 (nu) .. 1 (oud).
  // uPos is de weergavepositie in de ringbuffer, met een fractie: daardoor
  // schuift het landschap vloeiend in plaats van per regel te verspringen.
  const vs = `#version 300 es
  precision highp float;
  in vec2 aUV;
  uniform sampler2D uData;
  uniform float uPos, uHoog, uVloer, uDiep, uKrimp, uScheef;
  out float vV; out float vAge; out float vLicht; out float vX;
  const float R = ${ROWS}.0, C = ${COLS}.0;
  float lees(vec2 p) { return texture(uData, p).r; }
  float h(vec2 p) { return pow(max(lees(p) - uVloer, 0.0) / (1.0 - uVloer), 1.25); }
  void main() {
    float age = aUV.y;
    float rij = uPos - age * (R - 2.0);
    vec2 p = vec2(aUV.x, (rij + 0.5) / R);
    float v = h(p);
    float dx = h(p + vec2(1.5 / C, 0.0)) - h(p - vec2(1.5 / C, 0.0));
    float dz = h(p + vec2(0.0, 1.0 / R)) - h(p - vec2(0.0, 1.0 / R));
    // licht en schaduw alleen op de hellingen van signalen; de ruisvloer blijft vlak
    float licht = clamp(0.85 + dx * 2.2 + dz * 1.0, 0.5, 1.35);
    vLicht = mix(1.0, licht, clamp(v * 6.0, 0.0, 1.0));
    vV = lees(p); vAge = age; vX = aUV.x;
    float krimp = 1.0 - uKrimp * age;                     // achteraan smaller
    float x = (aUV.x * 2.0 - 1.0) * krimp + uScheef * age;
    float y = -0.97 + uDiep * age * (1.0 - 0.25 * age)     // achteraan hoger, steeds minder
              + v * uHoog * krimp;
    gl_Position = vec4(x, y, age * 2.0 - 1.0, 1.0);       // voor bedekt achter
  }`;
  const fs = `#version 300 es
  precision mediump float;
  uniform sampler2D uPal;
  uniform float uMax, uVloerK;
  in float vV; in float vAge; in float vLicht; in float vX;
  out vec4 kleur;
  const vec3 NEVEL = vec3(0.02, 0.035, 0.07);                       // = achtergrond
  void main() {
    // De kleur volgt de hoogte boven de ruisvloer: ruis wordt een rustige,
    // donkere vloer en alleen wat erboven uitkomt kleurt op naar oranje/geel.
    float n = clamp((vV - uVloerK) / (1.0 - uVloerK), 0.0, 1.0);
    // ruis: een fijne textuur in het donkerste blauw van het palet, zodat het
    // vlak zichtbaar blijft; erboven kleurt het op
    float ruis = clamp(vV / max(uVloerK, 0.05), 0.0, 1.0);
    vec3 c = texture(uPal, vec2(0.16 + 0.84 * pow(n, 0.65), 0.5)).rgb;
    c *= mix(0.55 + 0.45 * ruis, 1.0, smoothstep(0.0, 0.12, n)) * vLicht;
    float f = vX * uMax / 500.0, g = abs(f - floor(f + 0.5));      // elke 500 Hz een lijntje
    if (f > 0.5) c += vec3(0.06, 0.08, 0.12) * smoothstep(0.010, 0.0, g) * (1.0 - vAge);
    c = mix(c, NEVEL, smoothstep(0.25, 1.0, vAge) * 0.85);         // nevel naar achteren
    kleur = vec4(c, 1.0);
  }`;
  function shader(type, src) {
    const s = gl.createShader(type); gl.shaderSource(s, src); gl.compileShader(s);
    if (!gl.getShaderParameter(s, gl.COMPILE_STATUS)) { console.warn(gl.getShaderInfoLog(s)); return null; }
    return s;
  }
  const prog = gl.createProgram();
  const v = shader(gl.VERTEX_SHADER, vs), f = shader(gl.FRAGMENT_SHADER, fs);
  if (!v || !f) return null;
  gl.attachShader(prog, v); gl.attachShader(prog, f); gl.linkProgram(prog);
  if (!gl.getProgramParameter(prog, gl.LINK_STATUS)) { console.warn(gl.getProgramInfoLog(prog)); return null; }
  gl.useProgram(prog);
  const loc = n => gl.getUniformLocation(prog, n);
  const L = { pos: loc("uPos"), hoog: loc("uHoog"), vloer: loc("uVloer"), diep: loc("uDiep"),
    krimp: loc("uKrimp"), scheef: loc("uScheef"), max: loc("uMax"), data: loc("uData"), pal: loc("uPal"),
    vloerK: loc("uVloerK") };

  // ---------------------------------------------------------- rooster
  const uv = new Float32Array(COLS * ROWS * 2);
  for (let r = 0; r < ROWS; r++) for (let c = 0; c < COLS; c++) {
    const i = (r * COLS + c) * 2; uv[i] = c / (COLS - 1); uv[i + 1] = r / (ROWS - 1);
  }
  const idx = new Uint32Array((COLS - 1) * (ROWS - 1) * 6);
  let k = 0;
  for (let r = 0; r < ROWS - 1; r++) for (let c = 0; c < COLS - 1; c++) {
    const a = r * COLS + c, b = a + 1, d = a + COLS, e = d + 1;
    idx[k++] = a; idx[k++] = d; idx[k++] = b; idx[k++] = b; idx[k++] = d; idx[k++] = e;
  }
  const vao = gl.createVertexArray(); gl.bindVertexArray(vao);
  const vb = gl.createBuffer(); gl.bindBuffer(gl.ARRAY_BUFFER, vb); gl.bufferData(gl.ARRAY_BUFFER, uv, gl.STATIC_DRAW);
  const aUV = gl.getAttribLocation(prog, "aUV"); gl.enableVertexAttribArray(aUV); gl.vertexAttribPointer(aUV, 2, gl.FLOAT, false, 0, 0);
  const ib = gl.createBuffer(); gl.bindBuffer(gl.ELEMENT_ARRAY_BUFFER, ib); gl.bufferData(gl.ELEMENT_ARRAY_BUFFER, idx, gl.STATIC_DRAW);

  // ---------------------------------------------------------- texturen
  gl.pixelStorei(gl.UNPACK_ALIGNMENT, 1);
  const tData = gl.createTexture();
  gl.activeTexture(gl.TEXTURE0); gl.bindTexture(gl.TEXTURE_2D, tData);
  gl.texImage2D(gl.TEXTURE_2D, 0, gl.R8, COLS, ROWS, 0, gl.RED, gl.UNSIGNED_BYTE, new Uint8Array(COLS * ROWS));
  gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.LINEAR);
  gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MAG_FILTER, gl.LINEAR);
  gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_S, gl.CLAMP_TO_EDGE);
  gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_T, gl.REPEAT);
  const tPal = gl.createTexture();
  gl.activeTexture(gl.TEXTURE1); gl.bindTexture(gl.TEXTURE_2D, tPal);
  gl.texImage2D(gl.TEXTURE_2D, 0, gl.RGB8, 256, 1, 0, gl.RGB, gl.UNSIGNED_BYTE, new Uint8Array(256 * 3));
  gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.LINEAR);
  gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MAG_FILTER, gl.LINEAR);
  gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_S, gl.CLAMP_TO_EDGE);
  gl.uniform1i(L.data, 0); gl.uniform1i(L.pal, 1);

  // ---------------------------------------------------------- stand
  // scheef: links/rechts slepen; diep: op/neer slepen; krimp: scrollen
  const BEGIN = { scheef: 0, diep: 2.15, krimp: 0.32 };
  const st = Object.assign({ hoog: 0.9, max: 3000 }, BEGIN);
  try {
    const b = JSON.parse(localStorage.wf3dVlak2 || "{}");
    for (const n of ["scheef", "diep", "krimp"]) if (typeof b[n] === "number") st[n] = b[n];
  } catch (e) { }
  const bewaar = () => { try { localStorage.wf3dVlak2 = JSON.stringify({ scheef: st.scheef, diep: st.diep, krimp: st.krimp }); } catch (e) { } };

  let aan = false, vloer = 0.35;
  // Ontvangen regels gaan meteen de ringbuffer in; de weergave loopt er
  // gelijkmatig achteraan, met ongeveer één regel buffer. Komen regels wat
  // onregelmatig binnen, dan vangt die buffer dat op in plaats van dat het
  // beeld schokt.
  let ontvangen = 0, pos = -1, interval = 100, laatste = 0, vorigeFrame = 0;
  const rij = new Float32Array(COLS), vorige = new Float32Array(COLS), uit = new Uint8Array(COLS);

  // een regel van 1024 bins erbij
  function duw(r) {
    // per twee bins de hoogste (een smal signaal valt dan niet weg), daarna
    // licht gladstrijken over de frequentie (1-2-1) en in de tijd
    for (let i = 0; i < COLS; i++) rij[i] = Math.max(r[i * 2], r[i * 2 + 1]);
    for (let i = 0; i < COLS; i++) {
      const a = rij[Math.max(0, i - 2)], b = rij[Math.max(0, i - 1)], c = rij[i],
        d = rij[Math.min(COLS - 1, i + 1)], e = rij[Math.min(COLS - 1, i + 2)];
      const g = (a + 4 * b + 6 * c + 4 * d + e) / 16;     // zachte heuvels in plaats van naalden
      vorige[i] = ontvangen ? vorige[i] * 0.5 + g * 0.5 : g;
      uit[i] = vorige[i];
    }
    gl.activeTexture(gl.TEXTURE0); gl.bindTexture(gl.TEXTURE_2D, tData);
    gl.texSubImage2D(gl.TEXTURE_2D, 0, 0, ontvangen % ROWS, COLS, 1, gl.RED, gl.UNSIGNED_BYTE, uit);
    ontvangen++;
    const nu = performance.now();
    if (laatste) interval = interval * 0.9 + Math.min(1000, Math.max(10, nu - laatste)) * 0.1;
    laatste = nu;
    // de ruisvloer volgen (mediaan), zodat ruis vlak blijft en een signaal
    // als berg omhoog komt
    const s = Array.from(uit.subarray(40, 490)).sort((a, b) => a - b);
    const doel = Math.min(0.7, s[s.length >> 1] / 255 + 0.13);
    vloer = ontvangen < 5 ? doel : vloer * 0.95 + doel * 0.05;
  }
  function palet(lut) {   // 256 x RGB, dezelfde als de gewone waterval
    gl.activeTexture(gl.TEXTURE1); gl.bindTexture(gl.TEXTURE_2D, tPal);
    gl.texSubImage2D(gl.TEXTURE_2D, 0, 0, 0, 256, 1, gl.RGB, gl.UNSIGNED_BYTE, new Uint8Array(lut.buffer, lut.byteOffset, 768));
  }
  function wis() {
    gl.activeTexture(gl.TEXTURE0); gl.bindTexture(gl.TEXTURE_2D, tData);
    gl.texSubImage2D(gl.TEXTURE_2D, 0, 0, 0, COLS, ROWS, gl.RED, gl.UNSIGNED_BYTE, new Uint8Array(COLS * ROWS));
    ontvangen = 0; pos = -1; vorige.fill(0);
  }
  // de weergavepositie een frame verder zetten
  function schuif(nu) {
    const dt = vorigeFrame ? Math.min(250, nu - vorigeFrame) : 0;
    vorigeFrame = nu;
    if (ontvangen < 2) { pos = ontvangen - 1; return; }
    const doel = ontvangen - 2.5;          // tweeënhalve regel achter de nieuwste
    if (pos < 0 || doel - pos > 6 || pos > ontvangen - 1) { pos = doel; return; }
    // gewoon doorlopen op het gemeten tempo, met een kleine bijsturing naar
    // het doel: te ver achter iets sneller, te dicht op de nieuwste iets trager
    pos += (dt / interval) * Math.max(0.5, Math.min(1.6, 1 + (doel - pos) * 0.35));
    if (pos > ontvangen - 1) pos = ontvangen - 1;
  }
  function teken(nu) {
    if (!aan) return;
    const dpr = window.devicePixelRatio || 1, w = Math.round(canvas.clientWidth * dpr), h = Math.round(canvas.clientHeight * dpr);
    if (!w || !h) { requestAnimationFrame(teken); return; }
    if (canvas.width !== w || canvas.height !== h) { canvas.width = w; canvas.height = h; }
    schuif(nu);
    gl.viewport(0, 0, w, h);
    gl.clearColor(0.02, 0.035, 0.07, 1); gl.clear(gl.COLOR_BUFFER_BIT | gl.DEPTH_BUFFER_BIT);
    gl.enable(gl.DEPTH_TEST); gl.depthFunc(gl.LESS);
    gl.useProgram(prog); gl.bindVertexArray(vao);
    gl.uniform1f(L.pos, ((pos % ROWS) + ROWS) % ROWS);
    gl.uniform1f(L.hoog, st.hoog);
    gl.uniform1f(L.vloer, vloer);
    gl.uniform1f(L.vloerK, Math.max(0, vloer - 0.06));
    gl.uniform1f(L.diep, st.diep);
    gl.uniform1f(L.krimp, st.krimp);
    gl.uniform1f(L.scheef, st.scheef);
    gl.uniform1f(L.max, st.max);
    gl.activeTexture(gl.TEXTURE0); gl.bindTexture(gl.TEXTURE_2D, tData);
    gl.activeTexture(gl.TEXTURE1); gl.bindTexture(gl.TEXTURE_2D, tPal);
    gl.drawElements(gl.TRIANGLES, idx.length, gl.UNSIGNED_INT, 0);
    requestAnimationFrame(teken);
  }

  // ---------------------------------------------------------- muis
  let sleep = null;
  canvas.addEventListener("pointerdown", e => { sleep = { x: e.clientX, y: e.clientY, s: st.scheef, d: st.diep }; canvas.setPointerCapture(e.pointerId); });
  canvas.addEventListener("pointermove", e => {
    if (!sleep) return;
    st.scheef = Math.max(-0.6, Math.min(0.6, sleep.s + (e.clientX - sleep.x) / Math.max(200, canvas.clientWidth) * 1.2));
    st.diep = Math.max(0.35, Math.min(2.6, sleep.d - (e.clientY - sleep.y) / Math.max(80, canvas.clientHeight) * 1.5));
  });
  canvas.addEventListener("pointerup", () => { sleep = null; bewaar(); });
  canvas.addEventListener("wheel", e => {
    e.preventDefault(); st.krimp = Math.max(0, Math.min(0.6, st.krimp + (e.deltaY > 0 ? 0.03 : -0.03))); bewaar();
  }, { passive: false });
  canvas.addEventListener("dblclick", () => { Object.assign(st, BEGIN); bewaar(); });

  return {
    duw, palet, wis,
    stand() { return { pos, ontvangen, interval }; },   // voor tests
    // v: 20..100 van de schuif; 55 geeft bergen van ongeveer een derde van het vak
    hoogte(v) { st.hoog = v / 55 * 0.62; },
    bereik(hz) { st.max = hz; },
    zet(a) { const was = aan; aan = !!a; if (aan && !was) { vorigeFrame = 0; requestAnimationFrame(teken); } },
  };
}
