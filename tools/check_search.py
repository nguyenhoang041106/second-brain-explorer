"""Compare the running app's search with a separate implementation.

Usage: python check_search.py PROGRAM NOTES_FOLDER [prefix such as wine]

Every word in the notes, some two-word searches and some phrases are looked up
in the app. The expected notes come from this file, which reads the notes itself.
"""
import json, pathlib, random, re, subprocess, sys, time, unicodedata, urllib.parse, urllib.request

program, folder, prefix = sys.argv[1], pathlib.Path(sys.argv[2]).resolve(), sys.argv[3:]
PORT = 47000 + random.randrange(900)
shown = "Z:" + str(folder).replace("/", "\\") if prefix else str(folder)


def low(s):
    return unicodedata.normalize("NFC", s).lower()


def pattern(word):
    """A letter without an accent also matches the ones with an accent."""
    return re.compile("".join(PLAIN.get(c) or re.escape(c) for c in word))


PLAIN = {}
for c in map(chr, range(0x250)), map(chr, range(0x1E00, 0x1F00)):
    for letter in c:
        base = "d" if letter == "đ" else unicodedata.normalize("NFD", letter)[0]
        if letter == letter.lower() and base.isascii() and base.isalpha() and "LATIN" in unicodedata.name(letter, ""):
            PLAIN[base] = PLAIN.get(base, "") + letter
PLAIN = {base: f"[{letters}]" for base, letters in PLAIN.items()}


def bare(s):
    return "".join(c for c in unicodedata.normalize("NFD", s.replace("đ", "d")) if not unicodedata.combining(c))


opener = urllib.request.build_opener(urllib.request.ProxyHandler({}))


def call(path, body=None):
    req = urllib.request.Request(f"http://127.0.0.1:{PORT}{path}", headers={"X-Explorer": "1"},
                                 data=json.dumps(body).encode() if body else None)
    with opener.open(req, timeout=20) as r:
        return json.load(r)


notes = {}
for p in folder.rglob("*.md"):
    rel = p.relative_to(folder).as_posix()
    text = p.read_text(encoding="utf-8-sig")
    text = re.sub(r"\*\*|\[\[|\]\]", "", text)
    notes[rel] = low(text) + "\n\n" + low(rel)
words = sorted({w for t in notes.values() for w in re.findall(r"\w+", t)})
rnd = random.Random(1)
queries = [(w, [w]) for w in words]
queries += [(bare(w), [bare(w)]) for w in words if bare(w) != w and w.isascii() is False and "LATIN" in unicodedata.name(w[0], "")]
queries += [(f"{a} {b}", [a, b]) for a, b in (rnd.sample(words, 2) for _ in range(300))]
for t in notes.values():
    lines = [l for l in t.split("\n") if len(l.split()) > 4 and '"' not in l]
    for l in lines[:6]:
        w = l.split()[1:4]
        queries.append((f'"{" ".join(w)}"', [" ".join(w)]))
        queries.append((" ".join(w).upper(), w))

app = subprocess.Popen([*prefix, program, f"-port={PORT}", "-no-window"], stdout=subprocess.PIPE, stderr=subprocess.DEVNULL)
try:
    for line in app.stdout:
        if b"http://" in line:
            break
    state = call("/api/open", {"path": shown})
    assert state["Count"] == len(notes), state
    listed = {n["Path"] for n in call("/api/notes")}
    assert listed == set(notes), listed ^ set(notes)
    for n in listed:
        assert call("/api/note?path=" + urllib.parse.quote(n))["HTML"]
    wrong, waited = 0, []
    for q, need in queries:
        start = time.perf_counter()
        got = {h["Path"] for h in call("/api/search?q=" + urllib.parse.quote(q))}
        waited.append(time.perf_counter() - start)
        want = {p for p, t in notes.items() if all(pattern(w).search(t) for w in need)}
        if got != want:
            wrong += 1
            print("DIFFERENT", repr(q), "app only:", got - want, "expected only:", want - got)
    print(f"{len(queries)} searches over {len(notes)} notes, {wrong} different, {1000 * sorted(waited)[len(waited) // 2]:.0f} ms each")
finally:
    app.kill()
sys.exit(bool(wrong))
