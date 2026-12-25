"""Make the zip for Windows: python tools/pack.py OUTPUT.zip (after building dist/SecondBrainExplorer.exe).

Python marks file names as UTF-8. Some zip programs do not, and then Windows
shows Vietnamese names wrongly and links to those notes break.
"""
import pathlib, sys, zipfile

root = pathlib.Path(__file__).resolve().parent.parent
top = "SecondBrainExplorer/"
with zipfile.ZipFile(sys.argv[1], "w", zipfile.ZIP_DEFLATED) as z:
    z.write(root / "dist/SecondBrainExplorer.exe", top + "SecondBrainExplorer.exe")
    z.write(root / "THIRD-PARTY-LICENSES.txt", top + "THIRD-PARTY-LICENSES.txt")
    z.writestr(top + "README.txt", (root / "README.md").read_text(encoding="utf-8").replace("\n", "\r\n"))
    for p in sorted((root / "sample-notes").rglob("*.md")):
        z.write(p, top + p.relative_to(root).as_posix())
