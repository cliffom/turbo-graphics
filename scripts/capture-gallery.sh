#!/bin/sh
# From the module root, redirect display calls in disposable single-file copies.
set -eu
export GOWORK=off
out=${1:?supply an output directory}
mkdir -p "$out"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
cat >"$work/capture.go" <<'GO'
package main

import (
    "image"
    "image/png"
    "os"
    "time"

    graphics "github.com/cliffom/turbo-graphics"
    "github.com/cliffom/turbo-graphics/graphicstest"
)

func save(c *graphics.Canvas, _ graphics.WindowOptions) error {
    img := image.NewRGBA(image.Rectangle{Max: c.Size()})
    c.ReadPixels(img.Pix)
    return png.Encode(os.Stdout, img)
}

func animate(c *graphics.Canvas, next func(graphics.Input) bool, opts graphics.WindowOptions) error {
    return fixed(c, 60, next, func(){}, opts)
}

func fixed(c *graphics.Canvas, hz int, update func(graphics.Input) bool, draw func(), opts graphics.WindowOptions) error {
    driver, err := graphicstest.NewFixed(c, hz, update, draw)
    if err != nil {
        return err
    }
    start := time.Unix(1, 0)
    driver.Frame(start, graphicstest.Sample{})
    frames := map[string]int{"Drawing Layers": 221, "Bouncing Ball": 41, "Starfield": 60,
        "Tile Editor": 31, "Paint": 161, "Coloring Book": 1, "Confirm Quit": 73, "Brick Breaker": 0}
    n, ok := frames[opts.Title]
    if !ok {
        panic(opts.Title)
    }
    for i := 1; i <= n; i++ {
        var sample graphicstest.Sample
        switch opts.Title {
        case "Tile Editor":
            // Alternate presses with neutral samples. Select the flower
            // last, edit it after capture and use the old stamp twice.
            switch i {
            case 3, 11, 17, 25:
                sample.Keys = []graphics.Key{graphics.KeyC}
            case 27:
                sample.Keys = []graphics.Key{graphics.KeyE}
            case 1, 5, 7, 9, 13, 15, 19, 21, 23, 29, 31:
                positions := map[int]image.Point{
                    1: {36, 148}, 5: {284, 108}, 7: {412, 140}, 9: {100, 76},
                    13: {348, 108}, 15: {100, 148}, 19: {348, 140},
                    21: {412, 76}, 23: {36, 76}, 29: {316, 108}, 31: {380, 140},
                }
                sample.MouseX, sample.MouseY = float64(positions[i].X), float64(positions[i].Y)
                sample.MouseButtons = []graphics.MouseButton{graphics.MouseLeft}
            }
        case "Paint":
            sample.Keys = []graphics.Key{graphics.KeyRight, graphics.KeyUp}
            if i > 80 {
                sample.Keys[1] = graphics.KeyDown
            }
            if i == 81 {
                sample.Keys = append(sample.Keys, graphics.KeySpace)
            }
        case "Coloring Book":
            sample.MouseX, sample.MouseY = 97, 88
            sample.MouseButtons = []graphics.MouseButton{graphics.MouseLeft}
        case "Confirm Quit":
            sample.CloseRequested = i == n
        }
        if !driver.Frame(start.Add((time.Duration(i)*time.Second+59)/60), sample) {
            panic("unexpected exit")
        }
    }
    return save(c, opts)
}
GO
for src in examples/*/main.go; do
    name=$(basename "$(dirname "$src")")
    sed -e 's/screen.ShowWithOptions(/save(screen, /' \
        -e 's/screen.AnimateWithOptions(/animate(screen, /' \
        -e 's/screen.AnimateFixed(/fixed(screen, /' "$src" >"$work/main.go"
    go run "$work/main.go" "$work/capture.go" >"$work/frame.png"
    test -s "$work/frame.png"
    cp "$work/frame.png" "$out/$name.png"
done
