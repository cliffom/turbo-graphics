"""Positive controls and mutations of disposable documentation fixtures."""
from pathlib import Path
import os
import subprocess
import tempfile
import unittest
from unittest.mock import patch

import check_docs as docs


class DocumentationTests(unittest.TestCase):
    def setUp(self):
        temp = tempfile.TemporaryDirectory()
        self.addCleanup(temp.cleanup)
        self.root = Path(temp.name)
        self.pages = {p: p.read_text() for p in
                      (docs.README, docs.GUIDE, docs.GALLERY, docs.UPGRADE, Path("docs/CONTRIBUTING.md"))}

    def test_links(self):
        page = self.root / "page.md"
        target = self.root / "next.md"
        target.write_text("# A title!\n## A title!\n")
        body = """```go
[ignored](missing)
## Hidden
```
[go](next.md#a-title-1)
"""
        # Exercise the same relative path handling as a checkout.
        self.addCleanup(os.chdir, Path.cwd())
        os.chdir(self.root)
        page, target = Path(page.name), Path(target.name)
        for link in ["missing.md", "next.md#renamed", "#hidden", "missing.png"]:
            page.write_text(body + f"![broken]({link})")
            with self.assertRaisesRegex(ValueError, "missing"):
                docs.navigation([page, target])
        page.write_text(body)
        docs.navigation([page, target])

    def test_gallery(self):
        docs.gallery(self.pages, docs.STABLE)
        for old, new in [
            ("22 programs", "99 programs"), ("### Paint", "### Drawing"),
            ("assets/paint.png", "assets/house.png"), ("[Lesson]", "[Removed]"),
            ("./examples/paint`", "./examples/house`"),
            ("../examples/paint/main.go", "../examples/house/main.go"),
        ]:
            with self.subTest(change=old), self.assertRaises(ValueError):
                docs.gallery({**self.pages, docs.GALLERY:
                              self.pages[docs.GALLERY].replace(old, new)}, docs.STABLE)

    def test_png(self):
        path = self.root / "broken.png"
        path.write_bytes(Path("docs/assets/paint.png").read_bytes()[:40])
        result = subprocess.run(["go", "run", "scripts/check_png.go", path],
                                text=True, capture_output=True)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("broken.png", result.stderr)

    def test_release(self):
        docs.pins(self.pages, docs.STABLE)  # includes real migration history
        for page in self.pages:
            with self.subTest(page=page), self.assertRaises(ValueError):
                docs.pins({**self.pages, page: self.pages[page].replace(docs.STABLE, "v0.1.0")},
                          docs.STABLE)
        stale = {p: s.replace(docs.STABLE, "v0.1.0") for p, s in self.pages.items()}
        docs.pins(stale, "v0.1.0")
        with patch("subprocess.check_output", return_value=b'{"tag_name":"v0.2.0"}'), \
                patch.object(docs, "STABLE", "v0.1.0"), self.assertRaisesRegex(ValueError, "latest"):
            docs.verify_public("v0.1.0")

    def test_bad_edit(self):
        readme = self.root / "README.md"
        readme.write_text(self.pages[docs.README].replace("r += 10", "r += missingStep"))
        programs = docs.tutorials([readme, *Path("docs").glob("*.md")])
        docs.go(self.root, "mod", "init", "drawing")
        docs.go(self.root, "mod", "edit", "-replace", f"{docs.MODULE}={Path.cwd()}")
        (self.root / "main.go").write_text(programs["rings"])
        docs.go(self.root, "mod", "tidy")
        result = subprocess.run(["go", "build", "."], cwd=self.root, text=True, capture_output=True)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("undefined: missingStep", result.stderr)


if __name__ == "__main__":
    unittest.main()
