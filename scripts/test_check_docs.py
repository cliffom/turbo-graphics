"""Positive controls and mutations of disposable documentation fixtures."""
from pathlib import Path
import os
import subprocess
import sys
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
        for link in ["Next.md", "missing.md", "next.md#renamed", "#hidden", "missing.png"]:
            prefix = "!" if link.endswith(".png") else ""
            page.write_text(body + f"{prefix}[broken]({link})")
            with self.assertRaisesRegex(ValueError, "missing"):
                docs.navigation([page, target])
        page.write_text(body)
        docs.navigation([page, target])

    def test_learning_paths(self):
        pages = {p: p.read_text() for p in [docs.README, *Path("docs").rglob("*.md")]}
        docs.learning_paths(pages)
        lesson = Path("docs/extra/NEW.md")
        pages[lesson] = "[Guide](../USER_GUIDE.md)"
        guide = pages[docs.GUIDE]
        for hidden in ("", "`[new](extra/NEW.md)`", "<!-- [new](extra/NEW.md) -->",
                       "```md\n[new](extra/NEW.md)\n```"):
            pages[docs.GUIDE] = guide + "\n" + hidden
            with self.subTest(hidden=hidden), self.assertRaisesRegex(ValueError, "orphan reader"):
                docs.learning_paths(pages)
        pages[docs.GUIDE] = guide + "\n[new](extra/NEW.md)"
        docs.learning_paths(pages)
        pages[lesson] = "[Home](../../README.md)"
        with self.assertRaisesRegex(ValueError, "missing return"):
            docs.learning_paths(pages)

    def test_route_order(self):
        guide = self.pages[docs.GUIDE]
        for stop in ("DRAWING.md", "EXAMPLES.md#paint", "GAMES.md"):
            # All destinations still exist and are linked elsewhere in the guide.
            broken = guide.replace(f"]({stop})", "](TEXT.md)", 1)
            with self.subTest(stop=stop), self.assertRaisesRegex(ValueError, "missing or out-of-order"):
                docs.learning_paths({**self.pages, docs.GUIDE: broken})
        swapped = guide.replace("EXAMPLES.md#paint", "TEMP").replace(
            "EXAMPLES.md#split-screen-dashboard", "EXAMPLES.md#paint").replace(
            "TEMP", "EXAMPLES.md#split-screen-dashboard")
        with self.assertRaisesRegex(ValueError, "out-of-order"):
            docs.learning_paths({**self.pages, docs.GUIDE: swapped})

    def test_new_tutorial(self):
        page = self.root / "LESSON.md"
        page.write_text("## Try it\n```go\nscreen.MissingMethod()\n```\n")
        programs = docs.tutorials([docs.README, *Path("docs").glob("*.md"), page])
        self.assertIn("screen.MissingMethod()", programs["LESSON.md-2"])
        self.assertIn("screen.Show()", programs["LESSON.md-2"])
        self.assertIn("in.CloseRequested()", programs["confirm"])
        self.assertIn("graphicstest.NewFixed", programs["driver"])
        self.assert_build_error(programs["LESSON.md-2"], "MissingMethod")

    def test_png_exercise(self):
        paths = [docs.README, *Path("docs").glob("*.md")]
        edits = docs.tutorials(paths)
        for name in ("tile-png", "tile-blue"):
            self.assertIn("graphics.NewFromImage", edits[name])
        published = docs.tutorials(paths, published=True)
        self.assertFalse(any("graphics.NewFromImage" in code for code in published.values()))

    def test_missing_png_edit(self):
        page = Path("docs/IMAGES.md")
        broken = self.root / page.name
        broken.write_text(page.read_text().replace("tile.Clear(graphics.Blue)", ""))
        with self.assertRaisesRegex(ValueError, "missing PNG exercise"):
            docs.tutorials([docs.README, broken])

    def test_gallery(self):
        docs.gallery(self.pages, docs.STABLE)
        for old, new in [
            ("23 programs", "99 programs"), ("### Paint", "### Drawing"),
            ("assets/paint.png", "assets/house.png"), ("[Lesson]", "[Removed]"),
            ("./examples/paint`", "./examples/house`"),
            ("../examples/paint/main.go", "../examples/house/main.go"),
        ]:
            with self.subTest(change=old), self.assertRaises(ValueError):
                docs.gallery({**self.pages, docs.GALLERY:
                              self.pages[docs.GALLERY].replace(old, new)}, docs.STABLE)

    def test_hidden_entries(self):
        gallery = self.pages[docs.GALLERY]
        lesson = "[Lesson](ANIMATION.md#keyboard-and-mouse)"
        hidden = gallery.replace("### Random Lines", "```md\n### Random Lines").replace(
            "### Draw a House", "```\n### Draw a House")
        for broken in (hidden, gallery.replace(lesson, f"`{lesson}`")):
            with self.subTest(), self.assertRaises(ValueError):
                docs.gallery({**self.pages, docs.GALLERY: broken}, docs.STABLE)

    def test_swapped_preview(self):
        readme = self.pages[docs.README].replace(
            "EXAMPLES.md#brick-breaker", "EXAMPLES.md#draw-a-house")
        with self.assertRaisesRegex(ValueError, "bricks"):
            docs.gallery({**self.pages, docs.README: readme}, docs.STABLE)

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

    def test_empty_tag(self):
        result = subprocess.run([sys.executable, "scripts/check_docs.py", "--published", ""],
                                text=True, capture_output=True)
        self.assertEqual(result.returncode, 2)
        self.assertIn("nonempty release tag", result.stderr)

    def test_checkout_only(self):
        command = f"Release · `go run {docs.MODULE}/examples/paint@{docs.STABLE}`"
        page = self.pages[docs.GALLERY].replace(command, "**Checkout only**")
        released = docs.gallery({**self.pages, docs.GALLERY: page}, docs.STABLE)
        self.assertNotIn("paint", released)
        self.assertIn("bricks", released)
        with self.assertRaises(ValueError):
            docs.gallery({**self.pages, docs.GALLERY: page.replace("**Checkout only**", "")},
                         docs.STABLE)

    def test_missing_release_package(self):
        # A standalone local file can build even when its advertised import is absent.
        project = self.root / "drawing"
        project.mkdir()
        (project / "go.mod").write_text(f"module {docs.MODULE}\n")
        src = project / "examples" / "paint"
        src.mkdir(parents=True)
        (src / "main.go").write_text("package main\nfunc main() {}\n")
        docs.build_released(project, ["paint"])
        with self.assertRaises(subprocess.CalledProcessError) as error:
            docs.build_released(project, ["paint2"])
        self.assertIn("examples/paint2", error.exception.stderr)

    def test_bad_edit(self):
        readme = self.root / "README.md"
        readme.write_text(self.pages[docs.README].replace("r += 10", "r += missingStep"))
        programs = docs.tutorials([readme, *Path("docs").glob("*.md")])
        self.assert_build_error(programs["rings"], "undefined: missingStep")

    def assert_build_error(self, code, diagnostic):
        docs.go(self.root, "mod", "init", "drawing", capture=True)
        docs.go(self.root, "mod", "edit", "-replace", f"{docs.MODULE}={Path.cwd()}")
        (self.root / "main.go").write_text(code)
        docs.go(self.root, "mod", "tidy", capture=True)
        result = subprocess.run(["go", "build", "."], cwd=self.root, text=True, capture_output=True)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn(diagnostic, result.stderr)


if __name__ == "__main__":
    unittest.main()
