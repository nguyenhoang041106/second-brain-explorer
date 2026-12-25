# Progress

Batches are run one at a time, and only when the owner says "continue".

## Batch 1 of 5: done, 25 December 2026

- 17 made-up notes in English and Vietnamese (`sample-notes`)
- Open a folder, list notes, show a note, follow links between notes, search

Checked:
- `go test ./...` passes, including the read-only checks
- 997 searches agree with a separate Python implementation (Linux build)
- 14 steps through the page with a DOM library (jsdom)
- System calls recorded while the page was used: no file opened for writing

Not checked:
- The Windows program was built but never started. Wine crashed before running it.
- The page was not seen in a real browser. Its layout was drawn once with
  WeasyPrint, a document renderer, which draws text boxes and buttons differently.
- Edge app mode, OneDrive folders and large folders

## Batch 2 of 5: starts with

1. Fix whatever the owner reports from Windows.
2. Link map: collect links while reading notes (`findNote` and `findPath` in
   `render.go` already resolve them), add `/api/links`, then draw the map and the
   "linked from" list. `Noise filtering` in the samples is a link to a missing note,
   and `Sleep and memory` has no links.

Batch 3: outdated notes and broken links. Batch 4: speed, search without accents,
Windows packaging. Batch 5: fresh review, fixes, guide.
