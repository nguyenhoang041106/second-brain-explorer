# Second Brain Explorer

Opens a folder of markdown notes, shows them and searches them. It only reads
the notes, it works offline, and it saves nothing on the computer.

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

## What it does not do yet

- Link map, list of outdated notes, list of broken links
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
