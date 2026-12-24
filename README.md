# Turbo Graphics

[![Go checks](https://github.com/cliffom/turbo-graphics/actions/workflows/check.yml/badge.svg?branch=main)](https://github.com/cliffom/turbo-graphics/actions/workflows/check.yml)

Draw pictures and build small interactive programs in ordinary Go.
Turbo Graphics opens its own window and works independently of
[Turbo Go](https://github.com/cliffom/turbo-go).
Start with [a yellow circle](#first-drawing) or [run an example](#try-the-examples).

![Overlapping cyan and magenta rings on a black canvas](docs/assets/turbo-graphics.png)

## First drawing

Use Go 1.27.5 or later (tested on macOS with Apple Silicon).
In a writable folder outside any module, create your project.
The first build may download dependencies.

```sh
mkdir first-drawing && cd first-drawing
go mod init drawing
go get github.com/cliffom/turbo-graphics@v0.21.1
```

Save this as `main.go` inside `first-drawing`. Import the module by its
GitHub path and call its functions using the package name `graphics`.

```go
package main

import (
	"log"

	graphics "github.com/cliffom/turbo-graphics"
)

func main() {
	screen, err := graphics.New(640, 480)
	if err != nil {
		log.Fatal(err)
	}
	screen.Circle(320, 240, 100, graphics.Yellow)
	if err := screen.Show(); err != nil {
		log.Fatal(err)
	}
}
```

From that directory run `go mod tidy` and `go run .`. Close the yellow circle with **Esc**.
To draw the picture above, replace the `screen.Circle` line with this loop.

```go
for r := 10; r <= 200; r += 10 {
	screen.Circle(220, 240, r, graphics.LightCyan)
	screen.Circle(420, 240, r, graphics.LightMagenta)
}
```

Run `go run .` again. Each pass adds a larger ring to both sets.
Restore the original circle before continuing.

## First animation

Keep the canvas and its error check. Replace the circle **and** the whole
`if` block that calls `Show` with this code.

```go
x := 16
err = screen.Animate(func(in graphics.Input) bool {
    screen.Clear(graphics.Black)
    screen.FillCircle(x, 240, 16, graphics.Yellow)
    x++
    if x > 623 {
        x = 16
    }
    return true
})
if err != nil {
    log.Fatal(err)
}
```

Run `go run .`. The yellow ball travels right and starts over at the left.
Each frame calls your function once while focused. `Clear` erases the last
frame. Remove it to leave a stripe, then put it back. Press **Esc** to quit.
Use one display call per process. Next, [steer with the arrow keys](docs/ANIMATION.md#animate-a-drawing).

## Try the examples

Run the published Arcade Title Screen from any directory without a clone.

```sh
go run github.com/cliffom/turbo-graphics/examples/arcade@v0.21.1
```

Press **Esc** to exit. To experiment, replace your project's `main.go` with
[a copy](examples/arcade/main.go) and run `go run .` there. In a checkout,
edit the source and run `go run ./examples/arcade` from the repository root.

- **Draw pictures** with [shapes and colors](docs/GETTING_STARTED.md#draw-on-a-canvas).
- **Make interactive programs** with [keyboard and mouse input](docs/ANIMATION.md).
- **Build small games** with [motion](#first-animation), [sprites](docs/IMAGES.md#pixel-sprites) and [fixed updates](docs/GAMES.md#fixed-rate-animation).

Browse the [task reference](docs/REFERENCE.md), [user guide](docs/USER_GUIDE.md), [22 examples](docs/EXAMPLES.md#graphics-examples)
or [Go documentation](https://pkg.go.dev/github.com/cliffom/turbo-graphics).
In your module run `go doc -all github.com/cliffom/turbo-graphics` for the API.

| [![Draw a House](docs/assets/house.png)](docs/EXAMPLES.md#draw-a-house) | [![Patchwork Quilt](docs/assets/quilt.png)](docs/EXAMPLES.md#patchwork-quilt) | [![Technical Drawing](docs/assets/technical.png)](docs/EXAMPLES.md#technical-drawing) |
| --- | --- | --- |
| [![Arcade Title Screen](docs/assets/arcade.png)](docs/EXAMPLES.md#arcade-title-screen) | [![Split-Screen Dashboard](docs/assets/dashboard.png)](docs/EXAMPLES.md#split-screen-dashboard) | [![Brick Breaker](docs/assets/bricks.png)](docs/EXAMPLES.md#brick-breaker) |

## Moving from Turbo Go

[Keep your existing project or switch import paths](docs/UPGRADING.md#moving-from-turbo-go).

## Upgrade an existing project

[Check compatibility and update a copy](docs/UPGRADING.md#upgrade-an-existing-project).

### Earlier releases

[See changes by version](docs/UPGRADING.md#earlier-releases).

## Contributing

See the [contribution guide](docs/CONTRIBUTING.md) for checks, benchmarks
and native window tests.

Turbo Graphics uses the [MIT License](LICENSE). The default bitmap face comes from
[Go's basicfont.Face7x13](https://pkg.go.dev/golang.org/x/image/font/basicfont),
derived from the public domain X11 misc-fixed font.
Turbo Graphics includes Arcade5x7, original printable ASCII lettering
designed by Codex for Turbo Graphics under the same MIT license.
