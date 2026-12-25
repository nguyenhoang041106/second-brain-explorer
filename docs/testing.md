# Testing

State of version 0.9.0, 25 December 2026.

## Checked

- `go test ./...`: about 40 tests. They include 300 generated notes with known links,
  400 with known dates, and the sample notes worked out by hand.
- GitHub runs the tests, builds the program and compares the searches on Windows and
  Ubuntu after every push (`.github/workflows/check.yml`).
- Read-only: a test compares names, contents, times and modes of all files before
  and after use, and another allows only `os` functions that cannot change a file.
  On Linux the system calls were recorded while the page was used: no note was
  opened for writing.
- Search: 1,142 searches agree with a separate Python implementation.
- Random notes: over 500,000 variations of odd markdown. None crashed the app or
  produced a page with a script. This found one fault, now fixed: links such as
  `<ms-settings:about>` could be clicked.
- The page: 35 steps with a DOM library (jsdom), `tools/check_page.js`.
- Speed on Linux with 5,000 generated notes (16 MB): opening 0.5 s, a search 0.15 s.
  Laying out a map of 1,000 notes: 0.2 s.

## Not checked

- On Windows the program has only been started without its window. Opening the window
  and the zip on a normal PC are untested.
- The page has not been seen in a real browser. Its layout was drawn with
  WeasyPrint, a document renderer. Zooming and dragging with a mouse, and Edge
  closing the connection when its window closes, are untested.
- OneDrive folders with files that are not downloaded yet. Reading such a file
  makes Windows download it.
