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
  await showNote();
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
  $("status").textContent = hits.length ? `${plural(hits.length, "note")} found` : "No note has all of these words.";
  $("list").replaceChildren(...hits.map((h) => {
    const text = el("span");
    for (const s of h.Snippet || []) text.append(s.Hit ? el("mark", { textContent: s.Text }) : s.Text);
    return el("a", { className: "hit", href: linkTo(h.Path) },
      el("strong", { textContent: h.Title }), el("small", { textContent: h.Path }), text);
  }));
  $("list").scrollTop = 0;
}

function markCurrent() {
  const here = linkTo(currentPath());
  for (const a of $("list").querySelectorAll("a")) {
    if (a.getAttribute("href") === here) a.setAttribute("aria-current", "page");
    else a.removeAttribute("aria-current");
  }
}

async function showNote() {
  const mine = ++opening;
  const path = currentPath();
  const box = $("note");
  markCurrent();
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
    box.replaceChildren(el("p", { className: "about", textContent: `${n.Path}, file last changed ${when}` }), props, body);
  } catch (e) {
    if (mine !== opening) return;
    box.replaceChildren(el("p", { className: "error", textContent: e.message }));
  }
  box.scrollTop = 0;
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
window.onhashchange = showNote;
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
  } catch { /* the next click shows the message */ }
};

begin().catch((e) => { $("start").hidden = false; $("open-error").textContent = e.message; });
