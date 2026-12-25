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

## Batches 2 and 3 of 5: done, 25 December 2026

- Link map of all notes or around one note, and a "Linked from" list under each note
- Check page: outdated notes and broken links

Checked:
- `go test ./...` passes. It includes 300 generated notes with known links, 400 with
  known dates, and the sample notes worked out by hand.
- 997 searches still agree with the separate implementation (Linux build)
- 34 steps through the page with a DOM library (jsdom)
- System calls recorded while the page was used: no file opened for writing
- The map of 17 and of 300 notes and the check page were drawn and looked at.
  A layout of 1,000 notes takes about 0.2 seconds.

Not checked:
- Still never started on Windows, and never seen in a real browser. Zooming and
  dragging with a real mouse are untested.
- The owner's own notes. How they write dates decides how good the outdated list is.

## Batch 4 of 5: starts with

1. Fix whatever the owner reports from Windows.
2. Search without Vietnamese accents, speed on a large folder (every request looks
   at all files again), and Windows packaging (icon, no console window).

Batch 5: fresh review, fixes, guide.
