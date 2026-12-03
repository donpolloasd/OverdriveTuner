"use strict";
/* 3.4: modo simple (para quien no sabe del tema) y modo avanzado (F2, como en una BIOS), con un cuestionario
   de opción múltiple que arma la recomendación de ajustes. Los textos van con los dos idiomas: tt(es, en). */

const SIMPLE_VIEWS = ["home", "quiz", "play", "clean", "check", "help"];
// Los que ya usaban el programa siguen en avanzado; las instalaciones nuevas empiezan en simple.
function uiMode() {
  if (!S || !S.settings) return "advanced";
  if (!S.settings.uiMode) {
    S.settings.uiMode = window.BOOT && window.BOOT.termsOk ? "advanced" : "simple";
    api("settings", { uiMode: S.settings.uiMode }).catch(() => { });
  }
  return S.settings.uiMode;
}
const isSimple = () => uiMode() === "simple";
function applyModeClass() { document.body.classList.toggle("simple", isSimple()); }

async function setMode(m, quiet) {
  if (!S) return;
  S.settings.uiMode = m;
  try { await api("settings", { uiMode: m }); } catch (e) { /* se vuelve a guardar la próxima vez */ }
  if (m === "simple" && !SIMPLE_VIEWS.includes(view)) view = { overlay: "play", gamemode: "play", fluidez: "check" }[view] || "home";
  if (m === "advanced") view = { play: "overlay", check: "fluidez" }[view] || view;
  query = "";
  render();
  $("#main").scrollTop = 0;
  if (!quiet) toast(m === "simple" ? tt("Modo simple. F2 para volver al avanzado.", "Simple mode. Press F2 to go back to advanced.") : tt("Modo avanzado. F2 para volver al simple.", "Advanced mode. Press F2 to go back to simple."), 4000);
}
const toggleMode = () => setMode(isSimple() ? "advanced" : "simple");
document.addEventListener("keydown", e => {
  if (e.key === "F2" && !e.ctrlKey && !e.altKey && !e.metaKey && S) { e.preventDefault(); toggleMode(); }
});

function modeButton() {
  const adv = isSimple();
  return `<button class="mode-btn ${adv ? "" : "back"}" id="modeBtn" title="${adv ? tt("Todos los ajustes y herramientas", "Every tweak and tool") : tt("Menos opciones, más fácil", "Fewer options, easier")}">${adv ? tt("MODO AVANZADO", "ADVANCED MODE") : tt("MODO SIMPLE", "SIMPLE MODE")} <span>(F2)</span></button>`;
}

const _renderNav = renderNav;
renderNav = function () {
  applyModeClass();
  if (!isSimple()) {
    _renderNav();
    $("#foot").insertAdjacentHTML("afterbegin", modeButton());
    $("#modeBtn").onclick = toggleMode;
    if (!$("#nav [data-v=quiz]")) { // el cuestionario también está en avanzado, arriba de todo
      const b = document.createElement("button");
      b.dataset.v = "quiz"; b.className = view === "quiz" ? "on" : ""; b.innerHTML = `<span>${tt("Asistente de ajustes", "Tweak assistant")}</span>`;
      b.onclick = () => { view = "quiz"; render(); $("#main").scrollTop = 0; };
      const home = $("#nav [data-v=home]"); if (home) home.after(b);
    }
    return;
  }
  const items = [["home", tt("Inicio", "Home")], ["quiz", tt("Optimizar mi PC", "Optimize my PC")], ["play", tt("Jugar", "Play")], ["clean", tt("Limpiar", "Clean up")], ["check", tt("Revisar mi PC", "Check my PC")], ["help", tt("Ayuda", "Help")]];
  $("#nav").innerHTML = items.map(([id, n]) => `<button data-v="${id}" class="big ${view === id ? "on" : ""}" ${view === id ? 'aria-current="page"' : ""}><span>${n}</span></button>`).join("");
  $("#nav").querySelectorAll("button").forEach(b => b.onclick = () => { view = b.dataset.v; query = ""; render(); $("#main").scrollTop = 0; });
  $("#foot").innerHTML = modeButton() + (S.admin ? `<span class="pill ok">${tt("Administrador", "Administrator")}</span>` : `<span class="pill bad">${tt("Sin permisos de administrador", "No administrator rights")}</span>`);
  $("#modeBtn").onclick = toggleMode;
};

const _render = render;
render = function () {
  if (!S) return;
  const m = $("#main");
  if (isSimple()) {
    if (!SIMPLE_VIEWS.includes(view)) view = "home";
    renderNav();
    if (view === "home") return renderSimpleHome(m);
    if (view === "quiz") return renderQuiz(m);
    if (view === "play") return renderPlay(m);
    if (view === "check") return renderCheck(m);
    if (view === "clean") return renderClean(m);
    return renderHelp(m);
  }
  if (view === "play") view = "overlay";
  if (view === "check") view = "fluidez";
  if (view === "quiz") { renderNav(); return renderQuiz(m); }
  _render();
};

// Si una herramienta del modo simple lleva a algo avanzado, se cambia de modo y se avisa.
const _goTo = goTo;
goTo = function (v, sel) {
  if (isSimple() && !SIMPLE_VIEWS.includes(v)) {
    S.settings.uiMode = "advanced";
    api("settings", { uiMode: "advanced" }).catch(() => { });
    toast(tt("Esto está en el modo avanzado. F2 para volver al simple.", "This is in advanced mode. Press F2 to go back to simple."), 4500);
  }
  _goTo(v, sel);
};

// El asistente de la primera vez (y «Abrir el asistente») ahora es el cuestionario.
showWizard = function (onDone) {
  api("settings", { wizardDone: true }).catch(() => { });
  window.BOOT = Object.assign(window.BOOT || {}, { wizardDone: true });
  quizA = null; view = "quiz"; render(); $("#main").scrollTop = 0;
  if (onDone) setTimeout(onDone, 0);
};

/* ---------- Inicio simple ---------- */
function renderSimpleHome(m) {
  const h = S.hardware || {}, [pct, on] = score();
  const msg = pct >= 80 ? tt("Tu PC está optimizada.", "Your PC is optimized.") : pct >= 30 ? tt("Tu PC está optimizada en parte.", "Your PC is partly optimized.") : tt("Tu PC todavía no está optimizada.", "Your PC is not optimized yet.");
  const tile = (v, t, p) => `<button class="s-tile" data-go="${v}"><b>${t}</b><span>${p}</span></button>`;
  const gpu = (h.gpus || []).map(g => g.name).join(" + ");
  m.innerHTML = `<div class="top"><div><h2>${tt("Hola", "Hi")}</h2><p>${tt("Elegí qué querés hacer. Todo lo que cambia el programa se puede deshacer.", "Choose what you want to do. Everything the program changes can be undone.")}</p></div></div>${banners()}
    <div class="s-hero"><div class="s-pct">${pct}%</div><div><h3>${msg}</h3><p class="note">${on ? tt(`${on} ajustes recomendados ya están aplicados.`, `${on} recommended tweaks are already applied.`) : tt("Respondé unas preguntas y te decimos qué conviene cambiar.", "Answer a few questions and we tell you what is worth changing.")}</p><div class="sp-bar"><i style="width:${pct}%"></i></div></div></div>
    <div class="s-tiles">
      ${tile("quiz", tt("Optimizar mi PC", "Optimize my PC"), tt("Unas preguntas simples y te recomendamos qué cambiar.", "A few simple questions and we recommend what to change."))}
      ${tile("clean", tt("Limpiar", "Clean up"), tt("Borra archivos que no sirven y libera memoria.", "Deletes useless files and frees up memory."))}
      ${tile("check", tt("Revisar mi PC", "Check my PC"), tt("Busca problemas y te dice cómo arreglarlos.", "Looks for problems and tells you how to fix them."))}
      ${tile("play", tt("Jugar", "Play"), tt("FPS en pantalla y menos interrupciones mientras jugás.", "FPS on screen and fewer interruptions while you play."))}
    </div>
    <p class="note" style="margin-top:18px">${esc([h.cpu, gpu, h.ramGB ? h.ramGB + " GB RAM" : ""].filter(Boolean).join(" · "))}</p>
    <div class="bar" style="margin-top:14px"><button class="btn danger" id="sUndo">${tt("Deshacer todo lo que cambió el programa", "Undo everything the program changed")}</button></div>`;
  m.querySelectorAll("[data-go]").forEach(b => b.onclick = () => { view = b.dataset.go; render(); $("#main").scrollTop = 0; });
  $("#sUndo").onclick = undoAll;
}

/* ---------- cuestionario ---------- */
let quizA = null, quizStep = 0, quizSel = null;
const QUIZ = () => [
  { k: "use", multi: true, q: tt("¿Para qué usás más tu PC?", "What do you use your PC for the most?"), o: [
    ["comp", tt("Juegos competitivos", "Competitive games"), tt("CS2, Valorant, Fortnite, LoL…", "CS2, Valorant, Fortnite, LoL…")],
    ["casual", tt("Otros juegos", "Other games"), tt("Historia, mundo abierto, Minecraft, simuladores…", "Story, open world, Minecraft, simulators…")],
    ["stream", tt("Transmitir o grabar", "Streaming or recording"), tt("OBS, Discord con pantalla compartida…", "OBS, Discord screen sharing…")],
    ["work", tt("Trabajo o estudio", "Work or school"), tt("Office, videollamadas, programas de diseño…", "Office, video calls, design software…")],
    ["web", tt("Navegar y ver videos", "Browsing and videos"), ""]] },
  { k: "genres", multi: true, skip: a => !a.use.has("comp") && !a.use.has("casual"), q: tt("¿Qué tipo de juegos?", "What kind of games?"), o: [
    ["shooter", tt("Shooters", "Shooters"), ""], ["moba", tt("MOBA o estrategia", "MOBA or strategy"), ""], ["sports", tt("Deportes o carreras", "Sports or racing"), ""],
    ["open", tt("Mundo abierto o AAA", "Open world or AAA"), ""], ["sim", tt("Simuladores", "Simulators"), ""], ["indie", tt("Indies o juegos livianos", "Indie or light games"), ""]] },
  { k: "device", q: tt("¿Qué equipo tenés?", "What kind of computer do you have?"), o: [
    ["desktop", tt("PC de escritorio", "Desktop PC"), ""], ["laptop", tt("Notebook", "Laptop"), tt("No tocamos nada que gaste más batería o caliente más.", "We do not touch anything that uses more battery or runs hotter.")]] },
  { k: "speed", q: tt("¿Cómo anda tu PC hoy?", "How does your PC run today?"), o: [
    ["ok", tt("Bien", "Fine"), ""], ["slow", tt("Algo lenta", "A bit slow"), ""], ["old", tt("Muy lenta o es vieja", "Very slow or old"), ""]] },
  { k: "bother", multi: true, q: tt("¿Qué te molesta?", "What bothers you?"), o: [
    ["fps", tt("Pocos FPS", "Low FPS"), ""], ["stutter", tt("Tirones o microcortes", "Stutters"), ""], ["lag", tt("Lag o ping alto", "Lag or high ping"), ""],
    ["boot", tt("Tarda en prender", "Slow to start up"), ""], ["ads", tt("Publicidad y cosas de Microsoft", "Ads and Microsoft extras"), ""], ["none", tt("Nada en especial", "Nothing in particular"), ""]] },
  { k: "keep", multi: true, q: tt("¿Usás alguna de estas cosas?", "Do you use any of these?"), hint: tt("Lo que marques no se toca.", "Whatever you select is left alone."), o: [
    ["xbox", tt("App de Xbox o Game Pass", "Xbox app or Game Pass"), ""], ["clips", tt("Grabar clips con Win+G", "Recording clips with Win+G"), ""], ["onedrive", "OneDrive", ""],
    ["search", tt("Buscar archivos desde Inicio", "Searching files from Start"), ""], ["copilot", tt("Copilot", "Copilot"), ""], ["mail", tt("Correo y Calendario de Windows", "Windows Mail and Calendar"), ""],
    ["teams", "Teams", ""], ["phone", tt("Vínculo con el móvil", "Phone Link"), ""], ["notifs", tt("Notificaciones de Windows", "Windows notifications"), ""]] },
  { k: "level", q: tt("¿Cuánto querés que cambiemos?", "How much should we change?"), o: [
    ["low", tt("Poco", "A little"), tt("Solo lo más seguro.", "Only the safest things.")],
    ["normal", tt("Lo recomendado", "The recommended amount"), tt("Lo que conviene a casi todos.", "What suits almost everyone.")],
    ["high", tt("Todo lo que sume", "Everything that helps"), tt("Incluye cosas que conviene probar con un juego antes y después.", "Includes things worth testing in a game before and after.")]] },
  { k: "extra", multi: true, q: tt("¿Querés algo más?", "Anything else?"), o: [
    ["apps", tt("Quitar apps que vienen con Windows", "Remove apps that come with Windows"), tt("Se pueden volver a instalar.", "They can be reinstalled.")],
    ["anim", tt("Menos animaciones y efectos", "Fewer animations and effects"), tt("Windows se siente más rápido.", "Windows feels faster.")],
    ["privacy", tt("Más privacidad", "More privacy"), tt("Menos datos enviados a Microsoft.", "Less data sent to Microsoft.")],
    ["files", tt("Ver las extensiones de los archivos", "Show file extensions"), tt("Por ejemplo .exe o .pdf.", "For example .exe or .pdf.")]] },
];
const QUIZ_DEF = () => ({ use: new Set(), genres: new Set(), device: S.hardware && S.hardware.laptop ? "laptop" : "desktop", speed: "ok", bother: new Set(), keep: new Set(), level: "normal", extra: new Set() });

// quizPick arma la recomendación. Nunca incluye ajustes avanzados ni los que molestan a los anti-cheat.
function quizPick(a) {
  const cand = S.tweaks.filter(t => t.suitable && !t.ac && t.risk < 2 && t.cat !== "advanced" && !t.active);
  const byId = new Map(cand.map(t => [t.id, t]));
  const out = new Map(), skip = new Set();
  const add = (t, why) => { if (t && !out.has(t.id)) out.set(t.id, { t, why }); };
  const addId = (id, why) => add(byId.get(id), why);
  const lvl = { low: 0, normal: 1, high: 2 }[a.level];
  const gaming = a.use.has("comp") || a.use.has("casual"), comp = a.use.has("comp") || a.bother.has("fps") || ["shooter", "sports", "moba"].some(g => a.genres.has(g));
  const cleanWin = lvl >= 1 || a.bother.has("ads") || a.extra.has("privacy");
  for (const t of cand) {
    if (t.cat === "apps" || t.cat === "comfort" || !t.rec || t.test) continue;
    if ((t.cat === "debloat" || t.cat === "privacy") && !cleanWin) continue;
    if (t.risk === 0 || lvl >= 1) add(t, tt("Recomendado para casi todos", "Recommended for almost everyone"));
  }
  if (gaming || a.bother.has("fps")) for (const t of cand) {
    if (!t.comp || (!comp && t.risk > 0)) continue;
    if (t.test ? lvl === 2 : (t.risk === 0 || lvl >= 1)) add(t, t.test ? tt("Para juegos: probalo antes y después", "For games: test it before and after") : tt("Más FPS y menos latencia en juegos", "More FPS and less latency in games"));
  }
  if (a.bother.has("stutter")) {
    ["mem.ntfsmem", "mem.pagingexec", "fps.mmcss", "fps.hpet"].forEach(id => addId(id, tt("Ayuda con los tirones", "Helps with stutters")));
    if (lvl === 2) ["gpu.mpo", "lat.dyntick"].forEach(id => addId(id, tt("Ayuda con los tirones: probalo antes y después", "Helps with stutters: test it before and after")));
  }
  if (a.bother.has("lag")) ["net.nagle", "net.rsc", "net.adapterpower", "net.delivopt"].forEach(id => addId(id, tt("Menos lag en juegos en línea", "Less lag in online games")));
  if (a.speed !== "ok") {
    ["ui.anim", "gpu.transp", "ui.menudelay", "svc.unneeded", "fps.bgapps", "disk.indexing"].forEach(id => addId(id, tt("Libera recursos en una PC lenta", "Frees up resources on a slow PC")));
    if (a.speed === "old") ["apps.msbloat", "apps.thirdparty"].forEach(id => addId(id, tt("Libera recursos en una PC lenta", "Frees up resources on a slow PC")));
  }
  if (a.extra.has("apps")) cand.filter(t => t.cat === "apps" && (t.rec || t.id === "apps.copilot")).forEach(t => add(t, tt("Quitar apps que no usás", "Remove apps you do not use")));
  if (a.extra.has("anim")) ["ui.anim", "gpu.transp", "ui.menudelay"].forEach(id => addId(id, tt("Menos efectos", "Fewer effects")));
  if (a.extra.has("privacy")) cand.filter(t => t.cat === "privacy" && (t.risk === 0 || lvl === 2)).forEach(t => add(t, tt("Más privacidad", "More privacy")));
  if (a.extra.has("files")) addId("ux.fileext", tt("Lo pediste", "You asked for it"));
  // Lo que el usuario usa no se toca.
  const keep = { xbox: ["svc.xbox", "fps.gamebar", "fps.gamingoverlay"], clips: ["fps.gamedvr", "fps.dvrcapture", "fps.gamebar"], onedrive: ["db.onedrive"], search: ["disk.indexing"],
    copilot: ["db.copilot", "apps.copilot", "db.recall"], mail: ["apps.mail"], teams: ["apps.teams", "db.chat"], phone: ["apps.phone"], notifs: ["ui.notifs"] };
  a.keep.forEach(k => (keep[k] || []).forEach(id => skip.add(id)));
  if (a.use.has("stream")) ["fps.sysresp", "fps.bgapps"].forEach(id => skip.add(id));
  if (a.use.has("work")) ["fps.bgapps", "ui.notifs"].forEach(id => skip.add(id));
  if (a.bother.has("boot")) skip.add("pw.faststart"); // apagar el inicio rápido hace que tarde más en prender
  if (a.device === "laptop") cand.filter(t => t.cat === "power" && t.risk > 0).forEach(t => skip.add(t.id));
  const list = [...out.values()].filter(x => !skip.has(x.t.id));
  const tips = [];
  if (a.bother.has("lag")) tips.push([tt("Probá qué DNS responde más rápido desde tu conexión.", "Test which DNS answers fastest from your connection."), tt("Probar DNS", "Test DNS"), () => goTo("fluidez", "#tDns")]);
  if (a.bother.has("boot")) tips.push([tt("Sacá los programas que arrancan con Windows y no usás.", "Remove programs that start with Windows that you do not use."), tt("Inicio de Windows", "Windows startup"), () => goTo("startup")]);
  if (a.speed !== "ok") tips.push([tt("Limpiá archivos temporales y liberá espacio.", "Clean temporary files and free up space."), tt("Limpiar", "Clean up"), () => { view = "clean"; render(); }]);
  if (gaming) tips.push([tt("Mostrá los FPS en el juego y cerrá programas al jugar.", "Show FPS in game and close programs while playing."), tt("Jugar", "Play"), () => { view = isSimple() ? "play" : "overlay"; render(); }]);
  return { list, tips };
}

function renderQuiz(m) {
  if (!quizA) { quizA = QUIZ_DEF(); quizStep = 0; quizSel = null; }
  const Q = QUIZ(), a = quizA;
  while (quizStep < Q.length && Q[quizStep].skip && Q[quizStep].skip(a)) quizStep++;
  const head = `<div class="top"><div><h2>${tt("Optimizar mi PC", "Optimize my PC")}</h2><p>${tt("Respondé estas preguntas y te recomendamos qué cambiar. Antes de aplicar ves la lista y podés sacar lo que no quieras.", "Answer these questions and we recommend what to change. Before applying you see the list and can remove whatever you do not want.")}</p></div></div>`;
  if (quizStep >= Q.length) return quizResult(m, head);
  const q = Q[quizStep], val = a[q.k], shown = Q.filter(x => !(x.skip && x.skip(a))), pos = shown.indexOf(q) + 1;
  const on = id => (q.multi ? val.has(id) : val === id);
  m.innerHTML = head + `<div class="q-prog"><i style="width:${Math.round((pos - 1) / shown.length * 100)}%"></i></div>
    <p class="note">${tt("Pregunta", "Question")} ${pos} ${tt("de", "of")} ${shown.length}${q.multi ? " · " + tt("podés elegir varias", "you can choose several") : ""}</p>
    <h3 class="q-title">${q.q}</h3>${q.hint ? `<p class="note">${q.hint}</p>` : ""}
    <div class="q-opts" role="${q.multi ? "group" : "radiogroup"}">${q.o.map(([id, n, d]) => `<button class="q-opt ${on(id) ? "on" : ""}" data-o="${id}" role="${q.multi ? "checkbox" : "radio"}" aria-checked="${on(id)}"><b>${n}</b>${d ? `<span>${d}</span>` : ""}</button>`).join("")}</div>
    <div class="bar" style="margin-top:18px">${quizStep ? `<button class="btn" id="qBack">${tt("Atrás", "Back")}</button>` : ""}<span class="sp"></span><button class="btn primary" id="qNext">${pos === shown.length ? tt("Ver mi recomendación", "See my recommendation") : tt("Siguiente", "Next")}</button></div>`;
  m.querySelectorAll("[data-o]").forEach(b => b.onclick = () => {
    const id = b.dataset.o;
    if (!q.multi) a[q.k] = id;
    else if (id === "none") a[q.k] = new Set(val.has("none") ? [] : ["none"]);
    else { val.delete("none"); val.has(id) ? val.delete(id) : val.add(id); }
    renderQuiz(m);
  });
  $("#qNext").onclick = () => { quizStep++; renderQuiz(m); };
  if ($("#qBack")) $("#qBack").onclick = () => { do { quizStep--; } while (quizStep > 0 && Q[quizStep].skip && Q[quizStep].skip(a)); renderQuiz(m); };
}

const QUIZ_GROUPS = () => ({ fps: tt("Para jugar mejor", "For better gaming"), latency: tt("Para jugar mejor", "For better gaming"), gpu: tt("Para jugar mejor", "For better gaming"), power: tt("Energía", "Power"),
  memory: tt("Windows más liviano", "A lighter Windows"), services: tt("Windows más liviano", "A lighter Windows"), ui: tt("Windows más liviano", "A lighter Windows"), network: tt("Internet y ping", "Internet and ping"),
  privacy: tt("Menos publicidad y rastreo", "Less ads and tracking"), debloat: tt("Menos publicidad y rastreo", "Less ads and tracking"), apps: tt("Apps que se quitan", "Apps that are removed"), comfort: tt("Comodidad", "Comfort"), updates: tt("Actualizaciones", "Updates") });

function quizResult(m, head) {
  const { list, tips } = quizPick(quizA);
  if (!quizSel) quizSel = new Set(list.map(x => x.t.id));
  const G = QUIZ_GROUPS(), groups = [...new Set(list.map(x => G[x.t.cat] || x.t.cat))];
  const reboot = list.some(x => x.t.reboot && quizSel.has(x.t.id));
  m.innerHTML = head + `<div class="q-prog"><i style="width:100%"></i></div><h3 class="q-title">${tt("Tu recomendación", "Your recommendation")}</h3>` +
    (list.length ? `<p>${tt(`Te recomendamos ${list.length} cambios. Antes de aplicarlos se guarda una copia y se crea un punto de restauración, y todos se pueden deshacer.`, `We recommend ${list.length} changes. Before applying them a backup is saved and a restore point is created, and all of them can be undone.`)}</p>
      ${groups.map(g => `<h4 class="q-grp">${esc(g)}</h4><div class="list">${list.filter(x => (G[x.t.cat] || x.t.cat) === g).map(x => `<label class="row q-item"><div><h4>${esc(x.t.name)}</h4><p>${esc(x.why)}${x.t.reboot ? " · " + tt("necesita reiniciar", "needs a restart") : ""}</p></div><input type="checkbox" data-t="${esc(x.t.id)}" ${quizSel.has(x.t.id) ? "checked" : ""} aria-label="${esc(x.t.name)}"></label>`).join("")}</div>`).join("")}`
      : `<div class="banner">${stIc("ok")}${tt("Tu PC ya tiene aplicado todo lo que te recomendaríamos con estas respuestas.", "Your PC already has everything we would recommend for these answers.")}</div>`) +
    (tips.length ? `<h4 class="q-grp">${tt("También te puede servir", "This may also help")}</h4><div class="list">${tips.map((x, i) => `<div class="row"><div><p>${x[0]}</p></div><button class="btn" data-tip="${i}">${x[1]}</button></div>`).join("")}</div>` : "") +
    `${S.admin ? "" : `<div class="banner bad">${tt("El programa no tiene permisos de administrador, así que no puede aplicar cambios.", "The program has no administrator rights, so it cannot apply changes.")}</div>`}
    <div class="bar" style="margin-top:18px"><button class="btn" id="qAgain">${tt("Responder de nuevo", "Answer again")}</button><span class="sp">${reboot ? tt("Algunos cambios necesitan reiniciar.", "Some changes need a restart.") : ""}</span>
      ${list.length ? `<button class="btn primary big" id="qApply" ${S.admin && quizSel.size ? "" : "disabled"}>${tt(`Aplicar ${quizSel.size} cambios`, `Apply ${quizSel.size} changes`)}</button>` : ""}</div>`;
  m.querySelectorAll("[data-t]").forEach(c => c.onchange = () => { c.checked ? quizSel.add(c.dataset.t) : quizSel.delete(c.dataset.t); quizResult(m, head); });
  m.querySelectorAll("[data-tip]").forEach(b => b.onclick = () => tips[+b.dataset.tip][2]());
  $("#qAgain").onclick = () => { quizA = null; renderQuiz(m); };
  if ($("#qApply")) $("#qApply").onclick = () => quizApply(list.filter(x => quizSel.has(x.t.id)).map(x => x.t));
}

async function quizApply(pick) {
  if (busyOp || !pick.length) return;
  busyOp = true;
  await autoSnapshot(tt("Antes del asistente", "Before the assistant"));
  modal.open(tt("Optimizando tu PC", "Optimizing your PC"));
  modal.log(tt("Creando punto de restauración…", "Creating a restore point…"), "note");
  try { await api("restorepoint", {}); modal.log(tt("Punto de restauración creado.", "Restore point created."), "ok"); } catch (e) { modal.log(e.message, "bad"); }
  let ok = 0, reboot = false;
  for (let i = 0; i < pick.length; i++) {
    const t = pick[i];
    try { const r = await api("apply", { id: t.id, confirm: 1 }); if (r.ok) { ok++; reboot = reboot || r.reboot; } modal.log((r.ok ? "✔ " : "✖ ") + t.name + (r.ok ? "" : ": " + (r.errors || []).join("; ")), r.ok ? "ok" : "bad"); }
    catch (e) { modal.log("✖ " + t.name + ": " + e.message, "bad"); }
    modal.progress((i + 1) / pick.length);
  }
  modal.log(tt(`Listo: ${ok} de ${pick.length} cambios aplicados.`, `Done: ${ok} of ${pick.length} changes applied.`), ok === pick.length ? "ok" : "bad");
  if (reboot) modal.log(tt("Reiniciá la PC para terminar.", "Restart the PC to finish."), "note");
  modal.done(); busyOp = false;
  quizA = null; quizSel = null;
  await refreshTweaks();
  if (isSimple()) view = "home";
}

/* ---------- Jugar (simple) ---------- */
async function renderPlay(m) {
  const head = `<div class="top"><div><h2>${tt("Jugar", "Play")}</h2><p>${tt("Mirá los FPS mientras jugás y evitá interrupciones. No se mete en el juego, así que no molesta a los anti-cheat.", "See your FPS while you play and avoid interruptions. It does not touch the game, so anti-cheats are fine with it.")}</p></div></div>`;
  let d;
  try { d = await api("overlay"); } catch (e) { m.innerHTML = head + `<div class="banner bad">${esc(e.message)}</div>`; return; }
  if (view !== "play") return;
  const cfg = d.config, games = (cfg.games || []).filter(g => g.launch);
  const save = async () => { try { Object.assign(cfg, await api("overlay/config", cfg)); } catch (e) { toast(e.message, 5000); } renderPlay(m); };
  const lay = [["card", tt("Completo", "Full"), tt("FPS, gráfico, CPU, GPU y RAM", "FPS, graph, CPU, GPU and RAM")], ["line", tt("Una línea", "One line"), tt("Todo en una tira chica", "Everything in a small strip")], ["mini", tt("Solo FPS", "FPS only"), tt("Un número en la esquina", "A number in the corner")]];
  m.innerHTML = head + banners() + `<div class="list">
    <div class="row ${d.running ? "on" : ""}"><div><h4>${tt("Mostrar los FPS en los juegos", "Show FPS in games")}</h4><p>${d.running ? (d.state.gameRunning ? tt(`Activo: midiendo ${d.state.game}.`, `On: measuring ${d.state.game}.`) : tt("Activo: aparece cuando abrís un juego.", "On: it appears when you open a game.")) : tt("Apagado.", "Off.")}</p></div><button class="sw" id="pOv" role="switch" aria-checked="${d.running}" aria-label="${tt("Mostrar los FPS en los juegos", "Show FPS in games")}" ${S.admin ? "" : "disabled"}></button></div></div>
    <h3 style="margin-top:20px">${tt("Cómo se ve", "How it looks")}</h3><div class="q-opts three">${lay.map(([id, n, p]) => `<button class="q-opt ${cfg.layout === id ? "on" : ""}" data-lay="${id}" role="radio" aria-checked="${cfg.layout === id}"><b>${n}</b><span>${p}</span></button>`).join("")}</div>
    <div class="list" style="margin-top:12px">
     <div class="row"><div><h4>${tt("Silenciar las notificaciones mientras juego", "Silence notifications while I play")}</h4><p>${tt("Vuelven solas al cerrar el juego.", "They come back by themselves when you close the game.")}</p></div><button class="sw" id="pQuiet" role="switch" aria-checked="${!!cfg.quietGame}" aria-label="${tt("Silenciar las notificaciones mientras juego", "Silence notifications while I play")}"></button></div>
     <div class="row"><div><h4>${tt("Cerrar programas al jugar", "Close programs while playing")}</h4><p>${(cfg.closeList || []).length ? tt(`Se cierran ${cfg.closeList.length}: ${cfg.closeList.join(", ")}.`, `${cfg.closeList.length} get closed: ${cfg.closeList.join(", ")}.`) : tt("Ninguno elegido todavía.", "None chosen yet.")}</p></div><button class="btn" id="pClose">${tt("Elegir programas", "Choose programs")}</button></div>
    </div>
    <h3 style="margin-top:20px">${tt("Mis juegos", "My games")}</h3>
    ${games.length ? `<div class="s-tiles">${games.map((g, i) => `<button class="s-tile" data-play="${i}"><b>${esc(g.exe.replace(/\.exe$/i, ""))}</b><span>${tt("Jugar con el perfil optimizado", "Play with the optimized profile")}</span></button>`).join("")}</div>` : `<p class="note">${tt("Agregá tus juegos para abrirlos desde acá con todo optimizado.", "Add your games to open them from here with everything optimized.")}</p>`}
    <div class="bar" style="margin-top:12px"><button class="btn" id="pAdd">${tt("Agregar o configurar juegos", "Add or set up games")}</button></div>`;
  $("#pOv").onclick = async () => { try { await api(d.running ? "overlay/stop" : "overlay/start", {}); toast(d.running ? tt("Apagando…", "Turning off…") : tt("Encendiendo…", "Turning on…")); setTimeout(() => { if (view === "play") renderPlay(m); }, 1800); } catch (e) { toast(e.message, 6000); } };
  m.querySelectorAll("[data-lay]").forEach(b => b.onclick = () => { cfg.layout = b.dataset.lay; save(); });
  $("#pQuiet").onclick = () => { cfg.quietGame = !cfg.quietGame; save(); };
  $("#pClose").onclick = () => goTo("gamemode", "#gmPick");
  $("#pAdd").onclick = () => goTo("gamemode", "#gpNew");
  m.querySelectorAll("[data-play]").forEach(b => b.onclick = async () => {
    b.disabled = true;
    try { await api("gamemode/launch", { exe: games[+b.dataset.play].exe }); toast(tt("Abriendo el juego…", "Opening the game…"), 4000); } catch (e) { toast(e.message, 6000); }
    setTimeout(() => { b.disabled = false; }, 4000);
  });
}

/* ---------- Revisar mi PC (semáforo) ---------- */
async function renderCheck(m, fresh) {
  const head = `<div class="top"><div><h2>${tt("Revisar mi PC", "Check my PC")}</h2><p>${tt("Buscamos lo que más suele hacer que una PC ande mal para jugar. No cambia nada solo.", "We look for what most often makes a PC run badly for gaming. It changes nothing by itself.")}</p></div></div>`;
  m.innerHTML = head + `<p class="note">${tt("Revisando…", "Checking…")}</p>`;
  let d;
  try { d = await api(fresh ? "diag?fresh=1" : "diag"); } catch (e) { m.innerHTML = head + `<div class="banner bad">${esc(e.message)}</div>`; return; }
  if (view !== "check") return;
  const bad = d.checks.filter(c => c.status === "bad"), warn = d.checks.filter(c => c.status === "warn"), ok = d.checks.filter(c => c.status === "ok");
  const lvl = bad.length ? "bad" : warn.length ? "warn" : "ok";
  const title = { bad: tt(`Hay ${bad.length} cosa(s) importante(s) para arreglar`, `There are ${bad.length} important thing(s) to fix`), warn: tt(`Todo bien, con ${warn.length} cosa(s) para mejorar`, `All good, with ${warn.length} thing(s) to improve`), ok: tt("Todo en orden", "Everything looks good") }[lvl];
  const row = c => `<div class="row"><div><h4>${stIc(c.status)}${esc(c.title)}</h4><p>${esc(c.detail)}</p></div>${c.action ? `<button class="btn" data-a="${esc(c.action)}">${esc(c.actionLabel)}</button>` : ""}</div>`;
  m.innerHTML = head + banners() + `<div class="s-light ${lvl}"><i></i><div><h3>${title}</h3><p class="note">${tt("Verde: bien. Amarillo: se puede mejorar. Rojo: conviene arreglarlo.", "Green: fine. Yellow: can be improved. Red: worth fixing.")}</p></div></div>
    ${bad.length || warn.length ? `<div class="list">${bad.concat(warn).map(row).join("")}</div>` : ""}
    ${ok.length ? `<details style="margin-top:14px"><summary>${tt(`${ok.length} cosas están bien`, `${ok.length} things are fine`)}</summary><div class="list">${ok.map(row).join("")}</div></details>` : ""}
    <div class="bar" style="margin-top:16px"><button class="btn" id="cAgain">${tt("Revisar de nuevo", "Check again")}</button><button class="btn" id="cHelp">${tt("Tengo otro problema", "I have another problem")}</button></div>`;
  m.querySelectorAll("[data-a]").forEach(b => b.onclick = () => api("diag/action", { action: b.dataset.a }).catch(e => toast(e.message, 5000)));
  $("#cAgain").onclick = () => renderCheck(m, true);
  $("#cHelp").onclick = () => { view = "help"; render(); };
}

applyModeClass();
