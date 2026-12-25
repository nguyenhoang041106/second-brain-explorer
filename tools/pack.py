"""Build for Windows and make the zip: python tools/pack.py OUTPUT.zip (needs Go).

Python marks file names as UTF-8. Some zip programs do not, and then Windows
shows Vietnamese names wrongly and links to those notes break.
"""
import os, pathlib, subprocess, sys, zipfile

root = pathlib.Path(__file__).resolve().parent.parent
top = "SecondBrainExplorer/"
# The second program is the same one with a window that shows messages.
programs = {"SecondBrainExplorer.exe": "-s -w -H windowsgui", "SecondBrainExplorer-messages.exe": "-s -w"}
for name, flags in programs.items():
    subprocess.run(["go", "build", "-trimpath", "-ldflags", flags, "-o", root / "dist" / name, "."], cwd=root,
                   env={**os.environ, "GOOS": "windows", "GOARCH": "amd64", "CGO_ENABLED": "0"}, check=True)
with zipfile.ZipFile(sys.argv[1], "w", zipfile.ZIP_DEFLATED) as z:
    for name in programs:
        z.write(root / "dist" / name, top + name)
    for name in ("THIRD-PARTY-LICENSES.txt", "LICENSE"):
        z.write(root / name, top + name.removesuffix(".txt") + ".txt")
    z.writestr(top + "README.txt", (root / "README.md").read_text(encoding="utf-8").replace("\n", "\r\n"))
    for p in sorted((root / "sample-notes").rglob("*.md")):
        z.write(p, top + p.relative_to(root).as_posix())
