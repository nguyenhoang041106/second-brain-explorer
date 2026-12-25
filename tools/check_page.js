// Usage: node check_page.js http://127.0.0.1:PORT/ [folder for saved pages]
// Needs "npm install jsdom". Start the app first with -port=PORT -no-window, next to sample-notes.
// Drives the real page and server through a DOM library, then saves the page
// as it stands so that its layout can be drawn.
const { JSDOM, VirtualConsole } = require("jsdom");
const fs = require("fs");
const base = process.argv[2];
const ok = (name, c, extra = "") => { console.log(c ? "ok  " : "FAIL", name, c ? "" : extra); if (!c) process.exitCode = 1; };
const rest = (ms = 250) => new Promise((r) => setTimeout(r, ms));
(async () => {
  const vc = new VirtualConsole(); vc.on("jsdomError", (e) => ok("no page error", false, e.message));
  const dom = await JSDOM.fromURL(base, { runScripts: "dangerously", resources: "usable", pretendToBeVisual: true, virtualConsole: vc,
    beforeParse(w) { w.fetch = (u, o) => fetch(new URL(u, base), o); } });
  const w = dom.window, d = w.document, $ = (i) => d.getElementById(i);
  const save = (n) => { if (!process.argv[3]) return; const c = dom.serialize(); fs.writeFileSync(`${process.argv[3]}/${n}.html`, c); };
  const type = async (t) => { $("search").value = t; $("search").dispatchEvent(new w.Event("input")); await rest(); };
  await rest(400);
  ok("first screen shows", !$("start").hidden && $("app").hidden);
  ok("sample notes offered", /sample/i.test($("suggestions").textContent)); save("start");
  $("folder").value = "/nope"; $("open").requestSubmit(); await rest();
  ok("wrong folder explained", /could not be opened/.test($("open-error").textContent), $("open-error").textContent);
  [...$("suggestions").querySelectorAll("button")].find((b) => /sample/i.test(b.textContent)).click(); await rest();
  ok("notes listed", $("list").querySelectorAll("a").length === 17 && !$("app").hidden);
  await type("vòng phản hồi");
  ok("search shows 2 notes", $("list").querySelectorAll("a").length === 2 && /2 notes found/.test($("status").textContent));
  ok("words marked", $("list").querySelector("mark")?.textContent.toLowerCase().includes("vòng"));
  $("search").dispatchEvent(new w.KeyboardEvent("keydown", { key: "Enter" })); await rest();
  ok("Enter opens first result", /^Feedback loop/.test(d.title), d.title);
  const link = [...$("note").querySelectorAll("a")].find((a) => a.textContent === "Rooftop garden");
  link.click(); await rest();
  ok("link opens the other note", d.title === "Rooftop garden" && $("note").querySelector("table"), d.title); 
  await type("pump"); save("search");
  await type("zzzz"); ok("no result explained", /No note has all/.test($("status").textContent));
  await type(""); ok("clearing brings the list back", $("list").querySelectorAll("a").length === 17);
  ok("open note is marked in the list", $("list").querySelector("[aria-current]")?.textContent === "Rooftop garden");
  w.location.hash = "#/wiki/projects/Weather%20station.md"; await rest();
  const before = w.location.hash; $("note").querySelector("a.missing").click(); await rest();
  ok("missing link does nothing", w.location.hash === before);
  w.location.hash = "#/wiki/projects/" + encodeURIComponent("Đi Đà Lạt.md"); await rest();
  ok("Vietnamese file name opens", d.title === "Đi Đà Lạt"); save("note");
  $("change").click(); await rest(); ok("change folder returns to first screen", !$("start").hidden);
  w.close(); process.exit();
})();
