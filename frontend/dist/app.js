const $ = id => document.getElementById(id);
const api = () => window.go.main.App;
const ZOOMS = [100, 150, 200, 250];

let lang = localStorage.getItem("lang") || (navigator.language.startsWith("hi") ? "hi" : "en");
let byPassword = false, busy = false, working = false, file = null, report = null, savedTo = "", error = null, zoom = 0, titled = false;

const t = k => TEXT[lang][k];
const icon = (id, name) => $(id).setAttribute("href", "#i-" + name);

// paint puts the current state on screen in the current language.
function paint() {
  document.documentElement.lang = lang;
  if (document.title !== t("app") || !titled) {
    document.title = t("app");
    if (window.runtime) { window.runtime.WindowSetTitle(t("app")); titled = true; }
  }
  document.querySelectorAll("[data-t]").forEach(e => e.textContent = t(e.dataset.t));
  document.querySelectorAll("[data-ph]").forEach(e => e.placeholder = t(e.dataset.ph));
  document.querySelectorAll("#lang button").forEach(b => b.setAttribute("aria-pressed", b.dataset.lang === lang));

  const locked = file && file.needsPassword;
  const step = report ? 2 : file ? 1 : 0;
  [...$("steps").children].forEach((li, i) => {
    const done = i < step && !(i === 1 && report && !report.valid);
    li.className = done ? "done" : i === step ? "now" : "";
    if (i === step) li.setAttribute("aria-current", "step"); else li.removeAttribute("aria-current");
  });

  $("drop").classList.toggle("has", !!file);
  $("dropTitle").textContent = file ? file.name : t("drop");
  $("dropSub").textContent = t(file ? "other" : "dropSub");
  icon("dropIcon", file ? "file" : "upload");
  $("dropSwap").toggleAttribute("hidden", !file);

  $("form").hidden = !file || !!report;
  $("lock").hidden = !locked;
  $("byName").hidden = byPassword;
  $("byPw").hidden = !byPassword;
  $("swap").textContent = t(byPassword ? "useName" : "usePw");
  $("eye").setAttribute("aria-label", t("showPw"));
  $("goText").textContent = t(working ? "busy" : locked ? "go" : "goOpen");
  icon("goIcon", locked ? "unlock" : "shield");

  icon("emptyIcon", report ? "file" : locked ? "lock" : file ? "shield" : "file");
  $("emptyTitle").textContent = t(report ? "loading" : locked ? "locked" : file ? "ready" : "empty");
  $("emptySub").textContent = report ? "" : t(locked ? "lockedSub" : file ? "readySub" : "emptySub");

  $("error").hidden = !error;
  $("error").textContent = error ? (TEXT[lang][error] || sentence(translate(error, lang))) : "";
  $("pages").setAttribute("aria-label", t("pv"));
  for (const [id, k] of [["zoomIn", "zoomIn"], ["zoomOut", "zoomOut"], ["eye", "showPw"]]) { $(id).title = t(k); $(id).setAttribute("aria-label", t(k)); }
  $("zoomNow").textContent = ZOOMS[zoom] + "%";
  $("pages").style.setProperty("--zoom", ZOOMS[zoom] + "%");
  $("zoomOut").disabled = busy || zoom === 0;
  $("zoomIn").disabled = busy || zoom === ZOOMS.length - 1;
  $("saved").textContent = savedTo ? t("saved") + savedTo : "";
  paintReport();
}

const sentence = s => s[0].toUpperCase() + s.slice(1) + (/[.!?।]$/.test(s) ? "" : ".");

function paintReport() {
  $("result").hidden = !report;
  if (!report) return;
  const ok = report.valid;
  $("banner").className = ok ? "" : "bad";
  icon("bannerIcon", ok ? "shield" : "shieldx");
  $("verdict").textContent = t(ok ? "valid" : "invalid");
  const when = new Date(report.signedAt).toLocaleString(lang + "-IN", { timeZone: "Asia/Kolkata", dateStyle: "medium", timeStyle: "short" });
  $("who").textContent = ok ? t("who")(report.signer, when) : t("noCopy");
  $("checks").replaceChildren(...report.checks.map(c => {
    const li = document.createElement("li"), i = document.createElement("i"), d = document.createElement("div");
    li.className = c.status;
    i.setAttribute("role", "img");
    i.setAttribute("aria-label", t(c.status));
    i.innerHTML = `<svg><use href="#i-${c.status}"/></svg>`;
    d.textContent = translate(c.title, lang);
    if (c.detail) { const s = document.createElement("small"); s.textContent = translate(c.detail, lang); d.append(s); }
    li.append(i, d);
    return li;
  }));
  $("saveDisplay").hidden = !ok;
  $("previewTitle").textContent = t(ok ? "pvValid" : "pvPlain");
}

function showFile(f) {
  if (!f) return;
  file = f; report = null; error = null; savedTo = ""; zoom = 0;
  $("pw").value = "";
  clearPreview();
  paint();
  if (f.needsPassword) $(byPassword ? "pw" : "name").focus();
}

async function guard(fn) {
  if (busy) return;
  busy = true; error = null;
  document.querySelectorAll("button").forEach(b => b.disabled = true);
  paint();
  try { await fn(); } catch (e) { error = String(e && e.message ? e.message : e); }
  busy = false;
  document.querySelectorAll("button").forEach(b => b.disabled = false);
  paint();
}

$("drop").onclick = () => guard(async () => showFile(await api().Choose(t("choose"))));
document.querySelectorAll("#lang button").forEach(b => b.onclick = () => { lang = b.dataset.lang; localStorage.setItem("lang", lang); paint(); });
$("swap").onclick = () => { byPassword = !byPassword; error = null; paint(); $(byPassword ? "pw" : "name").focus(); };
$("eye").onclick = () => {
  const show = $("pw").type === "password";
  $("pw").type = show ? "text" : "password";
  $("eye").setAttribute("aria-pressed", show);
};
$("zoomIn").onclick = () => { zoom++; paint(); };
$("zoomOut").onclick = () => { zoom--; paint(); };

$("form").onsubmit = e => {
  e.preventDefault();
  guard(async () => {
    const locked = file.needsPassword;
    if (locked && byPassword && !$("pw").value) throw "typePw";
    working = true;
    paint();
    try {
      report = await api().Check({
        name: byPassword ? "" : $("name").value, dob: byPassword ? "" : $("dob").value,
        password: locked && byPassword ? $("pw").value : "", online: $("online").checked });
      $("pw").value = "";
      showPreview().catch(e => { console.error("preview", e); error = "noPreview"; paint(); });
    } catch (err) {
      throw locked && !byPassword && /does not open/.test(String(err)) ? "wrongName" : err;
    } finally { working = false; }
  });
};

let shown = 0;
function clearPreview() {
  shown++;
  $("preview").hidden = true;
  $("pages").replaceChildren();
}

async function showPreview() {
  clearPreview();
  const mine = shown;
  const pdfjs = await import("./pdfjs/pdf.min.mjs");
  pdfjs.GlobalWorkerOptions.workerSrc = new URL("./pdfjs/pdf.worker.min.mjs", location.href).href;
  const data = Uint8Array.from(atob(await api().Preview()), c => c.charCodeAt(0));
  const task = pdfjs.getDocument({ data, enableXfa: false });
  try {
    const doc = await task.promise;
    for (let n = 1; n <= Math.min(doc.numPages, 5); n++) {
      const page = await doc.getPage(n);
      const canvas = document.createElement("canvas");
      const viewport = page.getViewport({ scale: 2600 / page.getViewport({ scale: 1 }).width });
      canvas.width = viewport.width;
      canvas.height = viewport.height;
      // "print" keeps drawing while the window is covered; "display" waits for screen frames
      await page.render({ canvas, viewport, intent: "print" }).promise;
      if (mine !== shown) return; // another file was opened meanwhile
      $("pages").append(canvas);
      $("preview").hidden = false;
    }
  } finally { task.destroy(); }
}

const save = fn => guard(async () => { const p = await api()[fn](t(fn[0].toLowerCase() + fn.slice(1))); if (p) savedTo = p; });
$("saveDisplay").onclick = () => save("SaveDisplay");
$("saveUnlocked").onclick = () => save("SaveUnlocked");

if (window.runtime) {
  window.runtime.EventsOn("file", f => { if (!busy) showFile(f); });
  window.runtime.EventsOn("drop-error", m => { error = m; paint(); });
}
paint();
