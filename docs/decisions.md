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
text, so nothing in a note can run and no words go missing.

**A black console window for now.** It shows errors and is the way to stop the
app. Batch 4 (packaging) can replace it.

**Search is a plain scan of notes in memory.** Exact and simple. Speed on large
folders is for batch 4. Text is put into one Unicode form first, because
Vietnamese letters can be stored in two ways that look the same.
