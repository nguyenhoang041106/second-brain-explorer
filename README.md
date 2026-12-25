# Second Brain Explorer

A small Windows app for a folder of markdown notes, such as an Obsidian vault.

- **Search** every note, with or without Vietnamese accents
- **Link map** of the notes and the links between them
- **Check** for outdated notes and broken links

It only reads. It never changes a note, never uses the internet and saves nothing
on the computer. It is one program with nothing to install.

## Run it on Windows

1. Right-click the zip and choose **Extract All**.
2. Open the new folder and double-click **SecondBrainExplorer.exe**.
3. If Windows says it protected your PC, choose **More info**, then **Run anyway**.
   The message appears because the program is not signed.
4. Click **Made-up sample notes** to try it, or **My Second Brain** if it is offered.
   For any other folder, paste its path.

Close the window to stop the app. It ends by itself about 15 seconds later.

If nothing opens, run **SecondBrainExplorer-messages.exe** in the same folder. It is
the same app with a black window that shows an address to open in a browser, and
any error.

## Search

- Every word must be in the note: `pump soil`
- Quotes keep words together: `"drip line"`
- Upper and lower case are the same.
- `do am` finds "độ ẩm", "do am" and "đo âm". `độ ẩm` finds only "độ ẩm". Notes that
  match your accents exactly come first.
- `/` jumps to the search box, Enter opens the first result.

## Link map

- Every note is a dot and every link a line. A larger dot has more links. The three
  folders with the most notes have a colour each.
- Point at a dot to see its links and name, click it to open the note.
- **Show on map**, at the top of a note, shows only that note and its neighbours.
- The end of a note lists the notes that link to it.
- With more than 1,000 notes, the map shows the 1,000 with the most links.

## Check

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

## What it does not do

- Edit notes
- Show pictures: it shows `[picture: name]`
- Jump to a heading: such a link opens the note at the top
- Remember the last folder, because it saves nothing. `Documents\Second Brain` is
  offered every time when it exists.
- Follow shortcuts and links to other folders, or open folders whose name starts
  with a dot

## For developers

Written in Go, with the page as plain HTML, CSS and JavaScript. Needs Go 1.27.

```
go test ./...                             the tests
go run . -no-window                       run it and open the address yourself
python tools/pack.py out.zip              build for Windows and make the zip
python tools/check_search.py PROGRAM sample-notes
                                          compare search with a separate implementation
```

[docs/decisions.md](docs/decisions.md) explains the choices, and
[docs/testing.md](docs/testing.md) says what was tested and what was not.

MIT license. The notes in `sample-notes` are made up.
