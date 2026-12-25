"use strict";

const $ = (id) => document.getElementById(id);
let notes = [];     // every note, for the list
let searching = 0;  // number of the latest search, so late answers are dropped
let opening = 0;

async function api(url, body) {
  let res;
  try {
    res = await fetch(url, {
      method: body ? "POST" : "GET",
      headers: { "X-Explorer": "1" },
      body: body && JSON.stringify(body),
    });
  } catch {
    throw new Error("The app has stopped. Start it again and use the new window.");
  }
  const data = await res.json();
  if (!res.ok) throw new Error(data.Error);
  return data;
}

// el makes an element. Text is always set as text, never as HTML.
function el(tag, props = {}, ...children) {
  const e = Object.assign(document.createElement(tag), props);
  e.append(...children);
  return e;
}

const linkTo = (path) => "#/" + path.split("/").map(encodeURIComponent).join("/");
const currentPath = () => {
  try { return location.hash.startsWith("#/") ? decodeURIComponent(location.hash.slice(2)) : ""; } catch { return ""; }
};
const mapOf = (path) => "#map/" + linkTo(path).slice(2);
const folderOf = (path) => path.includes("/") ? path.slice(0, path.lastIndexOf("/")) : "";

async function begin() {
  const state = await api("/api/state");
  $("start").hidden = !!state.Folder;
  $("app").hidden = !state.Folder;
  if (!state.Folder) return showStart(state);
  $("folder-name").textContent = state.Folder.split(/[\\/]/).pop();
  $("folder-name").title = state.Folder;
  notes = await api("/api/notes");
  await fillList();
  await show();
}

function showStart(state) {
  document.title = "Second Brain Explorer";
  $("suggestions").replaceChildren(...(state.Suggestions || []).map((s) => {
    const b = el("button", {}, el("strong", { textContent: s.Label }), el("small", { textContent: s.Path }));
    b.onclick = () => openFolder(s.Path);
    return b;
  }));
}

async function openFolder(path) {
  $("open-error").textContent = "";
  try {
    await api("/api/open", { path });
    $("search").value = "";
    history.replaceState(null, "", "/");
    await begin();
    $("search").focus();
  } catch (e) {
    $("open-error").textContent = e.message;
  }
}

async function fillList() {
  const mine = ++searching;
  const query = $("search").value.trim();
  try {
    if (!query) {
      const state = await api("/api/state");
      if (mine !== searching) return;
      listNotes(state.Problems);
    } else {
      const hits = await api("/api/search?q=" + encodeURIComponent(query));
      if (mine !== searching) return;
      listHits(hits);
    }
    markCurrent();
  } catch (e) {
    if (mine === searching) $("status").replaceChildren(el("span", { className: "error", textContent: e.message }));
  }
}

const plural = (n, word) => `${n} ${word}${n === 1 ? "" : "s"}`;

function listNotes(problems) {
  const status = [plural(notes.length, "note")];
  if (problems.length) {
    status.push(el("span", { className: "error", title: problems.join("\n"),
      textContent: `${plural(problems.length, "file")} could not be read fully: ${problems[0]}` }));
  }
  $("status").replaceChildren(...status);
  const groups = new Map();
  for (const n of notes) {
    const f = folderOf(n.Path);
    if (!groups.has(f)) groups.set(f, []);
    groups.get(f).push(n);
  }
  const rows = [];
  for (const f of [...groups.keys()].sort((a, b) => a.localeCompare(b, "vi"))) {
    if (f) rows.push(el("h2", { textContent: f.replaceAll("/", " / ") }));
    const group = groups.get(f).sort((a, b) => a.Title.localeCompare(b.Title, "vi", { numeric: true }));
    rows.push(...group.map((n) => el("a", { href: linkTo(n.Path), textContent: n.Title, title: n.Path })));
  }
  $("list").replaceChildren(...rows);
}

function listHits(hits) {
  const most = 200; // the app sends text for this many
  $("status").textContent = !hits.length ? "No note has all of these words."
    : `${plural(hits.length, "note")} found${hits.length > most ? `, the best ${most} are shown` : ""}`;
  $("list").replaceChildren(...hits.slice(0, most).map((h) => {
    const text = el("span");
    for (const s of h.Snippet || []) text.append(s.Hit ? el("mark", { textContent: s.Text }) : s.Text);
    return el("a", { className: "hit", href: linkTo(h.Path) },
      el("strong", { textContent: h.Title }), el("small", { textContent: h.Path }), text);
  }));
  $("list").scrollTop = 0;
}

function markCurrent() {
  const here = linkTo(currentPath());
  for (const a of $("views").querySelectorAll("a")) {
    a.classList.toggle("on", location.hash === a.getAttribute("href") || location.hash.startsWith(a.getAttribute("href") + "/"));
  }
  for (const a of $("list").querySelectorAll("a")) {
    if (a.getAttribute("href") === here) a.setAttribute("aria-current", "page");
    else a.removeAttribute("aria-current");
  }
}

// show puts on the right what the address asks for: a note, the map or the check.
async function show() {
  const mine = ++opening;
  const map = location.hash === "#map" || location.hash.startsWith("#map/");
  const check = location.hash === "#check";
  $("map").hidden = !map;
  $("check").hidden = !check;
  $("note").hidden = map || check;
  markCurrent();
  await (map ? showMap(mine) : check ? showCheck(mine) : showNote(mine));
}

let fitMap = () => {};
async function showMap(mine) {
  let center = "";
  try { center = decodeURIComponent(location.hash.slice(5)); } catch { /* show every note */ }
  try {
    const [all, graph] = await Promise.all([api("/api/notes"), api("/api/links")]);
    if (mine !== opening) return;
    const note = all.find((n) => n.Path === center);
    const drawn = drawMap($("map-box"), all, graph.Links, note ? center : "", linkTo);
    fitMap = drawn.fit;
    document.title = note ? `Map: ${note.Title}` : "Link map";
    $("map-title").textContent = note ? `Around “${note.Title}”` : "Link map";
    $("map-about").replaceChildren(...(note
      ? ["Notes one link away. ", el("a", { href: "#map", textContent: "Show every note" })]
      : [`${drawn.shown < all.length ? `The ${drawn.shown} most linked of ` : ""}${plural(all.length, "note")}, ${plural(drawn.lines, "connection")}. Click a dot to open the note. Scroll to zoom, drag to move.`]));
  } catch (e) {
    if (mine === opening) $("map-about").replaceChildren(el("span", { className: "error", textContent: e.message }));
  }
}

async function showCheck(mine) {
  document.title = "Notes to check";
  $("check-error").textContent = "";
  try {
    const found = await api("/api/check?days=" + $("days").value);
    if (mine !== opening) return;
    const old = found.Outdated, broken = found.Broken;
    $("old-about").textContent = old.length
      ? `${plural(old.length, "note")}, oldest first. The date is the latest one the note gives for itself, or else the day its file last changed.`
      : "Every note has a newer date.";
    $("old").hidden = !old.length;
    $("old").replaceChildren(
      el("tr", {}, ...["Note", "Latest date", "Days ago"].map((t) => el("th", { textContent: t, scope: "col" }))),
      ...old.map((o) => el("tr", {},
        el("td", {}, el("a", { href: linkTo(o.Path), textContent: o.Title }), el("small", { textContent: o.Path + (o.Status ? `, status: ${o.Status}` : "") })),
        el("td", {}, new Date(o.Date + "T12:00").toLocaleDateString(undefined, { dateStyle: "medium" }), el("small", { textContent: o.Said ? "in the note" : "file changed" })),
        el("td", { textContent: o.Days }))));
    const groups = new Map();
    for (const b of broken) {
      if (!groups.has(b.Path)) groups.set(b.Path, []);
      groups.get(b.Path).push(b);
    }
    $("broken-about").textContent = broken.length
      ? `${plural(broken.length, "link")} in ${plural(groups.size, "note")} ${broken.length === 1 ? "leads" : "lead"} to a note that is not in this folder.`
      : "Every link between notes leads somewhere.";
    $("broken").replaceChildren(...[...groups.values()].map((g) => el("section", {},
      el("a", { href: linkTo(g[0].Path), textContent: g[0].Title, title: g[0].Path }),
      el("ul", {}, ...g.map((b) => el("li", { textContent: b.Target }))))));
  } catch (e) {
    if (mine === opening) $("check-error").textContent = e.message;
  }
}

async function showNote(mine) {
  const path = currentPath();
  const box = $("note");
  if (!path) {
    document.title = "Second Brain Explorer";
    box.replaceChildren(el("p", { className: "about",
      textContent: notes.length ? "Pick a note on the left, or search." : "This folder has no markdown notes (.md files)." }));
    return;
  }
  try {
    const n = await api("/api/note?path=" + encodeURIComponent(path));
    if (mine !== opening) return;
    document.title = n.Title;
    const when = new Date(n.Modified).toLocaleDateString(undefined, { dateStyle: "medium" });
    const body = el("div", { className: "body" });
    body.innerHTML = n.HTML; // made safe by the app: HTML in a note arrives as text
    for (const a of body.querySelectorAll("a.missing")) a.title = "There is no note with this name";
    const props = el("dl", {}, ...(n.Props || []).map((p) =>
      el("div", {}, el("dt", { textContent: p.Key }), el("dd", { textContent: p.Value }))));
    box.replaceChildren(el("p", { className: "about", textContent: `${n.Path}, file last changed ${when}. ` }), props, body, linkedFrom(n));
    box.firstChild.append(el("a", { href: mapOf(n.Path), textContent: "Show on map" }));
  } catch (e) {
    if (mine !== opening) return;
    box.replaceChildren(el("p", { className: "error", textContent: e.message }));
  }
  box.scrollTop = 0;
}

function linkedFrom(n) {
  const from = n.LinkedFrom || [];
  if (!from.length) return el("p", { className: "from", textContent: "No other note links here." });
  return el("section", { className: "from" }, el("h2", { textContent: `Linked from ${plural(from.length, "note")}` }),
    el("ul", {}, ...from.map((f) => el("li", {}, el("a", { href: linkTo(f.Path), textContent: f.Title, title: f.Path })))));
}

$("open").onsubmit = (e) => { e.preventDefault(); openFolder($("folder").value); };
$("change").onclick = async () => {
  $("app").hidden = true;
  $("start").hidden = false;
  showStart(await api("/api/state"));
};
let wait;
$("search").oninput = () => { clearTimeout(wait); wait = setTimeout(fillList, 120); };
$("search").onkeydown = (e) => {
  if (e.key === "Enter") $("list").querySelector("a")?.click();
};
$("note").onclick = (e) => { if (e.target.closest("a.missing")) e.preventDefault(); };
window.onhashchange = show;
$("days").onchange = show;
let resized;
window.onresize = () => { clearTimeout(resized); resized = setTimeout(() => { if (!$("map").hidden) fitMap(); }, 150); };
window.onkeydown = (e) => {
  const typing = e.target.matches?.("input");
  if (!$("app").hidden && (e.key === "/" && !typing || e.key.toLowerCase() === "k" && (e.ctrlKey || e.metaKey))) {
    e.preventDefault();
    $("search").select();
  }
};
// Notes edited in another program show up when you come back to this window.
window.onfocus = async () => {
  if ($("app").hidden) return;
  try {
    notes = await api("/api/notes");
    if (!$("search").value.trim()) await fillList();
    if (!$("check").hidden) await show();
  } catch { /* the next click shows the message */ }
};

// While this connection is open the app keeps running. It stops soon after the
// last window closes.
async function stay() {
  for (;;) {
    try {
      const reader = (await fetch("/api/stay", { headers: { "X-Explorer": "1" } })).body.getReader();
      while (!(await reader.read()).done);
    } catch { /* try again: the computer may have been asleep */ }
    await new Promise((done) => setTimeout(done, 2000));
  }
}

stay();
begin().catch((e) => { $("start").hidden = false; $("open-error").textContent = e.message; });
