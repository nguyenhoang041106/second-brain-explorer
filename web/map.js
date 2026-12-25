"use strict";
// The link map: notes are dots, links are lines, and linked notes pull each
// other closer. The same notes always give the same picture.

// layoutMap returns a position for every node. links holds pairs of indexes.
function layoutMap(count, links) {
  const x = new Float64Array(count), y = new Float64Array(count);
  for (let i = 0; i < count; i++) { // start on a spiral, so nothing overlaps
    const r = 60 * Math.sqrt(i + 0.5), a = i * 2.399963;
    x[i] = r * Math.cos(a);
    y[i] = r * Math.sin(a);
  }
  const degree = new Array(count).fill(0);
  for (const [a, b] of links) { degree[a]++; degree[b]++; }
  const ideal = 120, rounds = count > 400 ? 120 : 300;
  for (let round = 0; round < rounds; round++) {
    const dx = new Float64Array(count), dy = new Float64Array(count);
    for (let i = 0; i < count; i++) {
      for (let j = i + 1; j < count; j++) {
        const ex = x[i] - x[j], ey = y[i] - y[j];
        const push = (ideal * ideal) / Math.max(ex * ex + ey * ey, 1);
        dx[i] += ex * push; dy[i] += ey * push;
        dx[j] -= ex * push; dy[j] -= ey * push;
      }
      const home = degree[i] ? 0.6 : 1.6; // no link holds an unlinked note, so the middle pulls it harder
      dx[i] -= x[i] * home;
      dy[i] -= y[i] * home;
    }
    for (const [a, b] of links) {
      const ex = x[a] - x[b], ey = y[a] - y[b];
      const pull = Math.hypot(ex, ey) / ideal / Math.sqrt(Math.max(degree[a], degree[b]));
      dx[a] -= ex * pull; dy[a] -= ey * pull;
      dx[b] += ex * pull; dy[b] += ey * pull;
    }
    const most = ideal * 0.6 * (1 - round / rounds) + 0.5;
    for (let i = 0; i < count; i++) {
      const far = Math.hypot(dx[i], dy[i]) || 1, step = Math.min(far, most) / far;
      x[i] += dx[i] * step;
      y[i] += dy[i] * step;
    }
  }
  return Array.from(x, (v, i) => ({ x: v, y: y[i] }));
}

// placeLabels picks which names can be shown without covering another name or a
// dot. unit is how many map units one screen pixel covers. Important notes first.
function placeLabels(nodes, unit) {
  const boxes = nodes.map((n) => ({ l: n.x - n.r, r: n.x + n.r, t: n.y - n.r, b: n.y + n.r, of: n }));
  const free = (box, own) => boxes.every((o) => o.of === own ||
    box.r < o.l || box.l > o.r || box.b < o.t || box.t > o.b);
  const out = new Map();
  for (const n of [...nodes].sort((a, b) => b.weight - a.weight)) {
    const w = (n.label.length * 6.9 + 6) * unit, h = 15 * unit, gap = 3 * unit;
    const spots = [
      { l: n.x - w / 2, t: n.y + n.r + gap, anchor: "middle", x: n.x },
      { l: n.x - w / 2, t: n.y - n.r - gap - h, anchor: "middle", x: n.x },
      { l: n.x + n.r + gap, t: n.y - h / 2, anchor: "start", x: n.x + n.r + gap },
      { l: n.x - n.r - gap - w, t: n.y - h / 2, anchor: "end", x: n.x - n.r - gap },
    ];
    for (const s of spots) {
      const box = { l: s.l, r: s.l + w, t: s.t, b: s.t + h };
      if (!free(box, n)) continue;
      boxes.push(box);
      out.set(n, { x: s.x, y: s.t + h * 0.78, anchor: s.anchor });
      break;
    }
  }
  return out;
}

function svg(tag, attrs = {}, ...children) {
  const e = document.createElementNS("http://www.w3.org/2000/svg", tag);
  for (const [k, v] of Object.entries(attrs)) e.setAttribute(k, v);
  e.append(...children);
  return e;
}

// drawMap builds the map. notes: {Path, Title}; links: {From, To}; center is
// the path to show the surroundings of, or "" for every note.
function drawMap(box, notes, links, center, linkTo) {
  // Colours belong to the three folders with the most notes; the rest are grey.
  const folder = (p) => p.includes("/") ? p.slice(0, p.lastIndexOf("/")) : "";
  const sizes = new Map();
  for (const n of notes) sizes.set(folder(n.Path), (sizes.get(folder(n.Path)) || 0) + 1);
  const named = [...sizes].sort((a, b) => b[1] - a[1] || (a[0] < b[0] ? -1 : 1)).slice(0, 3).map((f) => f[0]);

  const near = new Map(notes.map((n) => [n.Path, new Set()]));
  for (const l of links) { near.get(l.From)?.add(l.To); near.get(l.To)?.add(l.From); }
  const most = 1000; // more dots than this are slow to draw and impossible to read
  const kept = center ? notes.filter((n) => n.Path === center || near.get(center).has(n.Path)) : notes;
  const shown = kept.length <= most ? kept
    : [...kept].sort((a, b) => (b.Path === center) - (a.Path === center) || near.get(b.Path).size - near.get(a.Path).size).slice(0, most);
  const index = new Map(shown.map((n, i) => [n.Path, i]));
  const lines = new Map(); // one line for two notes, whichever way the links go
  for (const l of links) {
    const a = index.get(l.From), b = index.get(l.To);
    if (a !== undefined && b !== undefined) lines.set(Math.min(a, b) + " " + Math.max(a, b), [a, b]);
  }
  const spots = layoutMap(shown.length, [...lines.values()]);
  const nodes = shown.map((n, i) => {
    const count = near.get(n.Path).size;
    return { ...spots[i], note: n, r: 0, size: 6 + 2.2 * Math.sqrt(count), weight: n.Path === center ? 1e9 : count,
      label: n.Title.length > 30 ? n.Title.slice(0, 29) + "…" : n.Title };
  });

  const dots = nodes.map((n) => {
    const slot = named.indexOf(folder(n.note.Path)) + 1;
    const count = near.get(n.note.Path).size;
    const says = `${n.note.Title}: ${count} linked note${count === 1 ? "" : "s"}`;
    return svg("a", { href: linkTo(n.note.Path), class: `dot s${slot}${n.note.Path === center ? " center" : ""}`, "aria-label": says },
      svg("title", {}, says),
      svg("circle", { cx: n.x, cy: n.y, class: "reach" }),
      svg("circle", { cx: n.x, cy: n.y }),
      svg("text"));
  });
  const strokes = [...lines.values()].map(([a, b]) =>
    Object.assign(svg("line", { x1: nodes[a].x, y1: nodes[a].y, x2: nodes[b].x, y2: nodes[b].y }), { ends: [a, b] }));
  const picture = svg("svg", { role: "group", "aria-label": "Map of links between notes" }, ...strokes, ...dots);

  // Pointing at a note, or reaching it with Tab, brings out its links.
  const point = (i) => {
    picture.classList.toggle("pointing", i >= 0);
    const around = i >= 0 ? near.get(nodes[i].note.Path) : new Set();
    dots.forEach((d, k) => d.classList.toggle("near", k === i || around.has(nodes[k].note.Path)));
    strokes.forEach((s) => s.classList.toggle("near", s.ends.includes(i)));
  };
  dots.forEach((d, i) => {
    d.addEventListener("pointerenter", () => point(i));
    d.addEventListener("pointerleave", () => point(-1));
    d.addEventListener("focus", () => point(i));
    d.addEventListener("blur", () => point(-1));
  });

  const legend = document.createElement("p");
  legend.className = "legend";
  for (const [i, name] of named.entries()) legend.append(key(i + 1, name || "Top folder"));
  if (sizes.size > named.length) legend.append(key(0, "Other folders"));
  function key(slot, text) {
    const k = document.createElement("span");
    k.append(svg("svg", { class: `dot s${slot}`, viewBox: "0 0 12 12" }, svg("circle", { cx: 6, cy: 6, r: 5 })), " ", text);
    return k;
  }

  const size = () => [box.clientWidth || 900, box.clientHeight || 600];
  let view; // the part of the map in sight: middle x and y, and units per pixel
  const look = () => {
    const [w, h] = size();
    picture.setAttribute("viewBox", [view.x - w * view.u / 2, view.y - h * view.u / 2, w * view.u, h * view.u].join(" "));
  };
  const refresh = () => {
    look();
    for (const [i, n] of nodes.entries()) { // far out, dots stop shrinking so they stay easy to see and hit
      n.r = n.size * Math.max(1, view.u * 0.55);
      const [reach, dot] = dots[i].querySelectorAll("circle");
      reach.setAttribute("r", n.r + 7 * view.u);
      dot.setAttribute("r", n.r);
    }
    const labels = placeLabels(nodes, view.u);
    nodes.forEach((n, i) => {
      const text = dots[i].lastChild, at = labels.get(n) || { x: n.x, y: n.y + n.r + 15 * view.u, anchor: "middle" };
      dots[i].classList.toggle("unnamed", !labels.has(n));
      for (const [k, v] of Object.entries({ x: at.x, y: at.y, "text-anchor": at.anchor, "font-size": 12.5 * view.u, "stroke-width": 3.5 * view.u })) text.setAttribute(k, v);
      text.textContent = n.label;
    });
  };
  const fit = () => {
    const [w, h] = size();
    const xs = nodes.map((n) => n.x), ys = nodes.map((n) => n.y);
    const [l, r, t, b] = [Math.min(...xs), Math.max(...xs), Math.min(...ys), Math.max(...ys)];
    view = { x: (l + r) / 2, y: (t + b) / 2, u: Math.max((r - l) / (w - 180), (b - t) / (h - 90), 0.55) };
    refresh();
  };
  const zoom = (by, x = view.x, y = view.y) => {
    const u = Math.min(Math.max(view.u * by, 0.2), 12);
    view = { x: x + (view.x - x) * u / view.u, y: y + (view.y - y) * u / view.u, u };
    refresh();
  };
  picture.addEventListener("wheel", (e) => {
    e.preventDefault();
    const at = picture.getBoundingClientRect(), [w, h] = size();
    zoom(Math.exp(Math.sign(e.deltaY) * 0.18), view.x + (e.clientX - at.left - w / 2) * view.u, view.y + (e.clientY - at.top - h / 2) * view.u);
  }, { passive: false });
  let drag = null, moved = false;
  picture.addEventListener("pointerdown", (e) => { drag = { x: e.clientX, y: e.clientY, view: { ...view } }; moved = false; });
  picture.addEventListener("pointermove", (e) => {
    if (!drag || !(e.buttons & 1)) { drag = null; return; }
    const dx = e.clientX - drag.x, dy = e.clientY - drag.y;
    if (!moved && Math.hypot(dx, dy) < 5) return;
    moved = true;
    view = { ...view, x: drag.view.x - dx * view.u, y: drag.view.y - dy * view.u };
    look();
  });
  picture.addEventListener("pointerup", () => { drag = null; });
  picture.addEventListener("click", (e) => { if (moved) e.preventDefault(); moved = false; }, true);
  picture.addEventListener("dragstart", (e) => e.preventDefault());

  const button = (text, label, act) => {
    const b = document.createElement("button");
    Object.assign(b, { textContent: text, title: label, onclick: act });
    b.setAttribute("aria-label", label);
    return b;
  };
  const tools = document.createElement("div");
  tools.className = "tools";
  tools.append(button("+", "Zoom in", () => zoom(0.75)), button("−", "Zoom out", () => zoom(1.34)), button("Fit", "Show the whole map", fit));
  box.replaceChildren(picture, legend, tools);
  fit();
  return { fit, lines: lines.size, shown: shown.length };
}
