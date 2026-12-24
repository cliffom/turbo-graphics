"""Check the Markdown conventions used here. Run from the repository root."""
import argparse
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import tempfile
from urllib.parse import unquote, urlsplit

MODULE = "github.com/cliffom/turbo-graphics"
STABLE = "v0.21.0"
README = Path("README.md")
GUIDE = Path("docs/USER_GUIDE.md")
GALLERY = Path("docs/EXAMPLES.md")
UPGRADE = Path("docs/UPGRADING.md")
# Public fragments from before the lessons split, independent of current links.
HISTORICAL = {
    README: """turbo-graphics first-drawing try-the-examples moving-from-turbo-go
        upgrade-an-existing-project earlier-releases contributing""",
    GUIDE: """drawing-with-turbo-graphics draw-on-a-canvas shapes-and-text region-fills
        patterned-fills measure-a-label scale-and-align-text anchor-a-label make-a-bitmap-face
        fit-a-score paths-and-polygons pen-drawing line-styles custom-strokes upgrading-linepattern
        closed-outlines inward-curves arcs filled-slices rounded-rectangles animate-a-drawing
        keyboard-and-mouse confirm-before-quitting pixel-sprites handling-artwork-errors
        drawing-sprites viewports copy-between-panels mouse-input-in-a-panel drawing-layers
        flip-a-pose-and-select-a-frame fixed-rate-animation use-a-gamepad pixel-art-windows
        limit-window-work capture-a-frame test-a-fixed-rate-animation graphics-examples
        coloring-book technical-drawing arcade-title-screen gallery""",
}


def require(ok, where, reason):
    if not ok:
        raise ValueError(f"{where}: {reason}")


def slug(title):
    return re.sub(r"[^\w -]", "", title.lower()).replace(" ", "-")


def parse(path, text=None, keep_runs=False):
    """Return visible lines, heading IDs and Go blocks by section."""
    if text is None:
        text = path.read_text()
    lines, headings, blocks = [], set(), {}
    section = ""
    fence = None
    def inline(match):
        if keep_runs and re.fullmatch(r"`go run [\w./@-]+`", match[0]):
            return match[0]
        return "code"

    for number, line in enumerate(text.splitlines(), 1):
        if fence:
            if re.fullmatch(r" {0,3}" + fence[0] + "{%d,}" % len(fence) + r"\s*", line):
                if language == "go":
                    blocks.setdefault(section, []).append((start, "\n".join(body) + "\n"))
                fence = None
            else:
                body.append(line)
            continue
        match = re.match(r"^ {0,3}(`{3,}|~{3,})(.*)", line)
        if match:
            fence, language = match[1], match[2].strip()
            start, body = number, []
            continue
        # Ignore links in inline code, retaining code labels in headings.
        lines.append((number, re.sub(r"(`+).*?\1", inline, line)))
        if re.match(r"^#{1,6} ", line):
            title = re.sub(r"\[([^]]+)\]\([^)]+\)", r"\1", line.lstrip("# ").strip())
            base = slug(title)
            section, i = base, 0
            while section in headings:
                i += 1
                section = f"{base}-{i}"
            headings.add(section)
    require(not fence, path, "unclosed fence")
    return lines, headings, blocks


def navigation(paths):
    pages = {p: parse(p) for p in paths}
    images = set()
    for p, (lines, headings, _) in pages.items():
        for old in HISTORICAL.get(p, "").split():
            require(old in headings, p, f"lost historical #{old}")
        for number, line in lines:
            where = f"{p}:{number}"
            for link in re.findall(r"\]\(([^)]*)\)", line):
                url = urlsplit(link)
                if url.scheme:
                    continue
                target = Path(os.path.normpath(p.parent / unquote(url.path))) if url.path else p
                require(link and not target.is_absolute() and '..' not in target.parts
                        and target.exists()
                        and all(part.name in os.listdir(part.parent)
                                for part in (target, *target.parents) if part.name),
                        where, f"missing local path or wrong case {link}")
                if url.fragment:
                    require(target in pages and unquote(url.fragment) in pages[target][1],
                            where, f"missing anchor {link}")
            for alt, src in re.findall(r"!\[([^]]*)\]\(([^)]+)\)", line):
                require(alt.strip(), where, "empty image description")
                if src.startswith("https://") and alt == "Go checks":
                    continue
                require(src.endswith(".png") and not urlsplit(src).scheme, where, "expected local PNG")
                images.add(p.parent / src)
    return images


def pins(pages, version):
    for path, text in pages.items():
        for command in re.findall(r"go (?:run|get) [^\s`]+", text):
            if MODULE in command:
                require(command.endswith("@" + version), path, f"expected {version} in {command}")
    require(f"python3 scripts/check_docs.py --published {version}" in
            pages[Path("docs/CONTRIBUTING.md")].splitlines(), "CONTRIBUTING.md", "stale release check")
    for p in (README, UPGRADE):
        require(f"go get {MODULE}@{version}" in pages[p].split("## Earlier releases")[0].splitlines(),
                p, "missing current install command")
    for p in (GUIDE, UPGRADE):
        require(f"[Turbo Graphics {version}](https://{MODULE}/releases/tag/{version})"
                in pages[p].split("## Earlier releases")[0], p, "wrong current release link")
    require(f"go run {MODULE}/examples/arcade@{version}" in pages[README].splitlines(),
            README, "missing Arcade command")


def gallery(pages, version):
    sources = {p.parent.name: p for p in Path("examples").glob("*/main.go")}
    for folder in Path("examples").iterdir():
        if folder.is_dir():
            require(folder.name in sources, folder, "missing main.go")
    visible = {}
    for p in (README, GUIDE, GALLERY):
        lines, _, _ = parse(p, pages[p], keep_runs=True)
        visible[p] = "\n".join(line for _, line in lines)
        counts = re.findall(r"\b(\d+) (?:programs|examples)\b", visible[p])
        require(counts and set(counts) == {str(len(sources))}, p, "wrong example count")
    previews = {"house", "quilt", "technical", "arcade", "dashboard", "bricks"}
    released = []
    seen = set()
    entries = re.split(r"^### ", visible[GALLERY], flags=re.M)[1:]
    for entry in entries:
        title, _, body = entry.partition("\n")
        where = f"{GALLERY} / {title}"
        links = re.findall(r"\[Source\]\(\.\./examples/([\w-]+)/main.go\)", body)
        require(len(links) == 1 and links[0] in sources, where, "expected one source")
        name = links[0]
        require(name not in seen, where, f"duplicate {name}")
        seen.add(name)
        source = sources[name].read_text()
        actual = re.search(r'Title: "([^"]+)"', source)
        if not actual and "Title: title" in source:
            actual = re.search(r'\btitle\s*=\s*"([^"]+)"', source)
        require(actual and title == actual[1], where, "wrong window title")
        if name in previews:
            expected = f"[![{title}](docs/assets/{name}.png)](docs/EXAMPLES.md#{slug(title)})"
            require(expected in visible[README], README, f"wrong preview target for {name}")
            previews.remove(name)
        images = re.findall(r"!\[([^]]*)\]\(([^)]+)\)", body)
        require(len(images) == 1 and images[0][0].strip() and images[0][1] == f"assets/{name}.png",
                where, "wrong gallery image")
        lessons = re.findall(r"\[Lesson\]\(([A-Z_]+)\.md#[\w-]+\)", body)
        require(len(lessons) == 1 and lessons[0] in
                {"GETTING_STARTED", "DRAWING", "STYLES", "TEXT", "ANIMATION", "IMAGES", "GAMES"},
                where, "missing lesson")
        commands = [f"./examples/{name}"]
        if "**Checkout only**" not in body.splitlines():
            commands.append(f"{MODULE}/examples/{name}@{version}")
            released.append(name)
        require(re.findall(r"`go run ([^`]+)`", body) == commands, where, "wrong run commands")
    require(not previews, README, f"missing previews {previews}")
    require(seen == sources.keys(), GALLERY, f"missing entries {sources.keys() - seen}")

    require("arcade" in released, README, "Arcade is advertised as released")
    return released


def tutorials(paths):
    """Splice Markdown replacements into the same contexts used by readers."""
    programs, sections = {}, {}
    for path in paths:
        for section, blocks in parse(path)[2].items():
            sections[path.name, section] = blocks
            for line, code in blocks:
                if re.search(r"^package main\b", code, re.M):
                    programs[f"{path.stem}-{line}"] = code

    def snippets(page, section, count=1):
        blocks = sections.get((page, section), [])
        require(len(blocks) == count, f"{page}#{section}", f"expected {count} Go fences")
        return [code for _, code in blocks]

    circle, rings = snippets("README.md", "first-drawing", 2)
    stroke = "screen.Circle(320, 240, 100, graphics.Yellow)"
    require(stroke in circle and "screen.Show()" in circle, README, "first drawing changed")
    programs["rings"] = circle.replace(stroke, rings)
    for page, section in [("README.md", "first-animation"), ("ANIMATION.md", "animate-a-drawing")]:
        code, = snippets(page, section)
        programs[section] = circle[:circle.index(stroke)] + code + "}\n"
    tile, = snippets("IMAGES.md", "freeze-a-tile-and-change-the-original")
    programs["tile"] = circle.replace('"log"', '"log"\n"image"').replace(stroke, tile)
    arcade = Path("examples/arcade/main.go").read_text()
    arcade = re.sub(r"^\s*(?:titleFace|score) := .*?$", "", arcade, flags=re.M)
    call = "drawScreen(screen, titleFace, score)"
    require(arcade.count(call) == 1, "arcade", "missing drawScreen call")
    for section, count in [("anchor-a-label", 2), ("make-a-bitmap-face", 1), ("fit-a-score", 1)]:
        for i, code in enumerate(snippets("TEXT.md", section, count)):
            programs[f"{section}-{i}"] = arcade.replace(call, code)
    return programs


def go(directory, *args, capture=False):
    result = subprocess.run(["go", *args], cwd=directory, text=True, capture_output=capture)
    result.check_returncode()
    return result.stdout


def compile_programs(directory, programs):
    for name, code in programs.items():
        target = directory / name
        target.mkdir()
        (target / "main.go").write_text(code)
    go(directory, "build", "./...")
    # Replace only the final display block for a headless check of the actual edit.
    tile = programs["tile"]
    probe = tile[:tile.index("if err := screen.Show()")] + """
    if src.GetPixel(0,0) != graphics.Blue || tile.Width()!=32 || tile.Height()!=24 {
        panic("wrong source or snapshot dimensions")
    }
    for y:=11; y<35; y++ {
        for x:=67; x<147; x++ {
            want:=graphics.Green
            if y==23 && (x<=98 || x>=115) { want=graphics.Yellow }
            if screen.GetPixel(x,y)!=want { panic("wrong stamp or background") }
        }
    }
}
"""
    (directory / "probe.go").write_text(probe)
    go(directory, "run", "probe.go")
    (directory / "probe.go").unlink()


def verify_public(version):
    def fetch(url):
        return json.loads(subprocess.check_output(
            ["curl", "--max-time", "30", "-fsSL", url]))

    repo = "https://api.github.com/repos/cliffom/turbo-graphics"
    latest = fetch(f"{repo}/releases/latest")["tag_name"]
    require(latest == version == STABLE, "release", f"expected {version}, latest {latest}, docs {STABLE}")
    commit = fetch(f"{repo}/commits/refs/tags/{version}")["sha"]
    info = fetch(f"https://proxy.golang.org/{MODULE}/@v/{version}.info")
    origin = info["Origin"]
    require(info["Version"] == version and origin["Hash"] == commit
            and origin["URL"] == "https://" + MODULE, "proxy", f"unexpected origin {origin}")
    print("Verified", version, origin, flush=True)


def build_released(project, released):
    # Check the commands against the pinned dependency before copying local files.
    packages = [f"{MODULE}/examples/{name}" for name in released]
    names = go(project, "list", "-f", "{{.Name}}", *packages, capture=True).splitlines()
    require(names == ["main"] * len(packages), "gallery", "expected executable packages")
    output = project.parent / "commands"
    output.mkdir()
    go(project, "build", "-o", str(output), *packages)


def consumer(root, programs, version, released):
    project = root / "drawing"
    project.mkdir()
    go(project, "mod", "init", "drawing")
    if version is not None:
        go(project, "get", MODULE + "@" + version)
    else:
        go(project, "mod", "edit", "-replace", f"{MODULE}={Path.cwd()}")
    first = next(code for name, code in programs.items() if name.startswith("README-"))
    (project / "main.go").write_text(first)
    go(project, "mod", "tidy")
    if version is not None:
        selected = json.loads(go(project, "list", "-m", "-json", MODULE, capture=True))
        require(selected["Version"] == version and "Replace" not in selected,
                "module", f"wrong selection {selected}")
        print(selected, flush=True)
    go(project, "build", ".")
    if version is not None:
        build_released(project, released)
        for name in released:
            target = project / "examples" / name
            shutil.copytree(Path("examples") / name, target)
            go(project, "build", "-o", str(root / "single"), str(target / "main.go"))
    compile_programs(project, programs)
    if version is not None:
        go(project, "test", "-count=1", "./...")
        old = root / "old"
        old.mkdir()
        go(old, "mod", "init", "drawing")
        go(old, "get", MODULE + "@v0.20.0")
        (old / "main.go").write_text(first)
        go(old, "mod", "tidy")
        go(old, "build", ".")
        copy = shutil.copytree(old, root / "upgrade")
        go(copy, "get", MODULE + "@" + version)
        go(copy, "mod", "tidy")
        go(copy, "test", "./...")
        go(copy, "build", "./...")
        require(go(copy, "list", "-m", MODULE, capture=True).strip() == f"{MODULE} {version}",
                "upgrade", "wrong version or replacement")


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--published", metavar="TAG")
    version = parser.parse_args().published
    if version is not None and not version.strip():
        parser.error("--published needs a nonempty release tag")
    os.environ.update(GOWORK="off", GOFLAGS="", GOPROXY="off", GONOPROXY="none")
    paths = [README, Path("AGENTS.md"), *sorted(Path("docs").rglob("*.md"))]
    pages = {p: p.read_text() for p in paths}
    images = navigation(paths)
    pins(pages, STABLE)
    released = gallery(pages, STABLE)
    go(".", "run", "scripts/check_png.go", *sorted(images))
    programs = tutorials(paths)
    with tempfile.TemporaryDirectory() as tmp:
        root = Path(tmp)
        if version is not None:
            verify_public(version)
            os.environ.update(GOPROXY="https://proxy.golang.org", GOMODCACHE=str(root / "cache"))
        consumer(root, programs, version, released)
    print(f"Checked {len(paths)} pages, {len(images)} images and {len(programs)} tutorial builds")


if __name__ == "__main__":
    try:
        main()
    except subprocess.CalledProcessError as error:
        if error.stderr:
            print(error.stderr)
        raise
