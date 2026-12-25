# Second Brain Explorer

Opens a folder of markdown notes, shows and searches them, draws a map of the
links between them, and lists outdated notes and broken links. It only reads the
notes, it works offline, and it saves nothing on the computer.

## Run it on Windows

1. Right-click the downloaded zip and choose **Extract All**.
2. Open the new folder and double-click **SecondBrainExplorer.exe**.
3. If Windows says it protected your PC, choose **More info**, then **Run anyway**.
   The message appears because the program is not signed.
4. Click **Made-up sample notes** to try it, or **My Second Brain** if it is offered.
   For any other folder, paste its path.

A black window opens beside the app. Close it to stop the app. If no app window
opens, the black window shows an address to open in a browser.

## Search

- Every word must be in the note: `pump soil`
- Quotes keep words together: `"drip line"`
- Upper and lower case are the same. Vietnamese accents must match for now.
- `/` jumps to the search box, Enter opens the first result.

## Link map

- **Link map** shows every note as a dot and every link as a line. A larger dot has
  more links. The three folders with the most notes have a colour each.
- Point at a dot to see its links and name, click it to open the note.
- **Show on map**, at the top of a note, shows only that note and its neighbours.
- The end of a note lists the notes that link to it.

## Check

**Check** lists two things: outdated notes and broken links.

- A note is outdated when its latest date is more than 90 days ago. You can change
  this to 30 or 180 days, or a year.
- The latest date is the newest one, up to today, that the note gives for itself:
  - in its properties, such as `updated:` or `date:` (`created:` does not count)
  - in a line that starts with `Updated:`, `Last updated:`, `Date:`, `Ngày:` or `Cập nhật:`
  - under a heading such as `Current status` or `Trạng thái hiện tại`
- In `4/3/2026` the day comes first, so this is 4 March.
- A note without such a date gets the day its file last changed. Copying or syncing
  a folder can make that day newer than the last real edit.
- Notes named after a date, such as `2026-12-20.md`, are never called outdated.
- A broken link points to a note that is not in the folder. Links to headings, web
  pages and other files, such as PDFs, are not checked.

## What it does not do yet

- Search without Vietnamese accents
- Pictures: it shows `[picture: name]`
- Links to a heading open the note at the top
- Remembering the last folder

## For developers

Go 1.27 or newer. `go test ./...` runs the tests, and
`GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-s -w" -o dist/SecondBrainExplorer.exe .`
builds the program. `tools/check_search.py` compares search with a separate
implementation, and `tools/check_page.js` clicks through the page.
See `docs/decisions.md` for the choices made and `PROGRESS.md` for the state.
