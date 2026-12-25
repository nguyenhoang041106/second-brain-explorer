# Decisions

**Go, as one .exe with the page inside.** Nothing to install, and it can be built
for Windows from another system. Python would need Python on the PC. Electron
would be over 100 MB. Cost: the program is unsigned, so Windows warns about it.

**The window is a web page served to this computer only.** Edge is part of
Windows, so the app opens it in app mode, or the default browser if Edge is
missing. The server listens on 127.0.0.1, answers only to its own address and
needs a header that other websites cannot send. The page's content policy allows
nothing from the internet.

**Read-only by construction.** Notes are read through Go's `fs.FS`, which has no
way to write. A test allows only a short list of `os` functions, none of which
can change a file. Another compares names, contents, times and modes before and
after use. So the app also cannot remember the last folder; it offers
`Documents\Second Brain` when that exists.

**goldmark for markdown.** A well-known library with no dependencies of its own.
Wiki links are a small addition in `render.go`. HTML inside a note is shown as
text, so nothing in a note can run and no words go missing. Only web and mail
addresses can be clicked, because other kinds can start programs.

**No console window, and the app stops with its window.** Each page keeps one
connection open. When the last one ends, the app waits 15 seconds, for a reload,
and stops. If no page ever connects, it stops after 5 minutes. A second build with
a console window exists for finding problems.

**Search is a plain scan of notes in memory.** Exact, simple and fast enough: 0.15
seconds for 5,000 notes. Text is put into one Unicode form first, because
Vietnamese letters can be stored in two ways that look the same. Each letter is
kept with and without its accent. A plain letter matches both, a typed accent has
to be there, and only Latin letters lose their marks.

**Every request looks at the folder again**, but reads only files whose size or time
changed. So edits made in another program show up without a refresh button.

**The map and the page read links with the same parser.** So a link in a code block
is not a link in either. The layout is about 40 lines in `web/map.js`: linked notes
pull together, all notes push apart, and the start is fixed, so the same notes give
the same picture. Names that would cover each other are left out until you zoom in
or point at a dot.

**A note's own date comes before the file's date.** Syncing and copying change file
dates. The newest date up to today counts, so a planned date does not make a note
look fresh. The app does not judge whether the text is still true.
