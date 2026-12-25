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
    beforeParse(w) { w.fetch = (u, o) => fetch(new URL(u, base), o);
      for (const [k, v] of [["clientWidth", 940], ["clientHeight", 700]]) Object.defineProperty(w.HTMLElement.prototype, k, { get: () => v }); } });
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
  $("search").value = "do am dat"; $("search").dispatchEvent(new w.Event("input")); await rest();
  ok("search works without accents", [...$("list").querySelectorAll("a")].some((a) => /Độ ẩm đất/.test(a.textContent)));
  $("search").value = ""; $("search").dispatchEvent(new w.Event("input")); await rest();
  // link map
  w.location.hash = "#/wiki/projects/Rooftop%20garden.md"; await rest();
  ok("linked from 7 notes", $("note").querySelectorAll(".from li").length === 7);
  const mapLink = [...$("note").querySelectorAll("a")].find((a) => a.textContent === "Show on map");
  mapLink.click(); await rest();
  const dots = () => [...$("map-box").querySelectorAll("a.dot")];
  ok("map around a note", !$("map").hidden && $("note").hidden && dots().length === 8 && $("map-box").querySelectorAll(".center").length === 1, dots().length); save("around");
  d.querySelector("#views a").click(); await rest();
  ok("map shows every note", dots().length === 17 && d.title === "Link map");
  ok("map tab is marked", d.querySelector("#views a.on")?.textContent === "Link map");
  ok("three folder colours and the rest", d.querySelectorAll(".legend span").length === 4, d.querySelector(".legend").textContent); save("map");
  const nums = [...$("map-box").querySelectorAll("circle, line, text")].flatMap((e) => ["cx", "cy", "x1", "y1", "x2", "y2", "x", "y"].map((k) => e.getAttribute(k)).filter((x) => x !== null).map(Number));
  ok("every position is a number", nums.length > 100 && nums.every(Number.isFinite));
  const lonely = dots().find((x) => /Sleep and memory/.test(x.getAttribute("aria-label")));
  ok("unlinked note is on the map", /: 0 linked notes/.test(lonely?.getAttribute("aria-label")));
  const garden = dots().find((x) => /Rooftop/.test(x.getAttribute("aria-label")));
  garden.dispatchEvent(new w.Event("focus"));
  ok("pointing brings out neighbours", $("map-box").querySelectorAll("a.near").length === 8 && $("map-box").querySelectorAll("line.near").length === 7);
  garden.dispatchEvent(new w.Event("blur"));
  const box0 = $("map-box").firstChild.getAttribute("viewBox");
  d.querySelector(".tools button").click();
  ok("zoom changes the view", $("map-box").firstChild.getAttribute("viewBox") !== box0);
  // jsdom does not follow links inside a picture, so take the dot's address
  ok("a click on a dot is let through", garden.dispatchEvent(new w.MouseEvent("click", { bubbles: true, cancelable: true })));
  const mouse = (type, x) => garden.dispatchEvent(new w.MouseEvent(type, { bubbles: true, cancelable: true, clientX: x, buttons: 1 }));
  mouse("pointerdown", 0); mouse("pointermove", 80); mouse("pointerup", 80);
  ok("letting go after a drag opens nothing", !mouse("click", 80) && mouse("click", 80));
  w.location.hash = garden.getAttribute("href"); await rest();
  ok("a dot leads to its note", d.title === "Rooftop garden" && $("map").hidden && !$("note").hidden, d.title);
  // notes to check
  $("views").querySelector('a[href="#check"]')?.click(); await rest();
  const rows = () => [...d.querySelectorAll("#old tr")].map((r) => r.textContent);
  ok("check page opens", $("check") && !$("check").hidden && $("note").hidden && $("map").hidden && d.title === "Notes to check");
  ok("check tab is marked", d.querySelectorAll("#views a.on").length === 1 && d.querySelector("#views a.on").textContent === "Check");
  ok("oldest note comes first", /^Sleep and memory.*2024.*754|^Sleep and memory.*2024/.test(rows()[1]), rows().slice(0, 3).join(" / "));
  ok("notes with an old date are listed", ["Bike repair", "Độ ẩm đất", "Rooftop garden", "Cà phê pha tay"].every((t) => rows().some((r) => r.startsWith(t))), rows().length - 1); save("check");
  $("days").value = "365"; $("days").dispatchEvent(new w.Event("change")); await rest();
  ok("a longer time gives fewer notes", rows().length >= 3 && !rows().some((r) => r.startsWith("Cà phê")), rows().length - 1);
  ok("broken link is listed with its note", d.querySelectorAll("#broken li").length === 1 && /Weather station.*Noise filtering/s.test($("broken").textContent), $("broken").textContent);
  $("old-about").textContent = ""; w.dispatchEvent(new w.Event("focus")); await rest();
  ok("coming back to the window checks again", $("old-about").textContent !== "");
  $("broken").querySelector("a").click(); await rest();
  ok("a listed note opens", d.title === "Weather station" && $("check").hidden, d.title);
  $("change").click(); await rest(); ok("change folder returns to first screen", !$("start").hidden);
  w.close(); process.exit();
})();
