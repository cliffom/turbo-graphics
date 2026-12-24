# Animation and input

[Guide](USER_GUIDE.md) · [Examples](EXAMPLES.md) · [Task reference](REFERENCE.md)

Start with the static [first drawing](../README.md#first-drawing). You only need one callback.
Run `go run .` in your project after each edit. Press **Esc** to close a normal window.

## Animate a drawing

In the [first drawing](../README.md#first-drawing), keep the call to
`graphics.New(640, 480)` and its error check. Replace the circle and the
entire `if` block that calls `Show` with this code.
Hold an arrow to move the ball. Press Space to change its color.

```go
x, y := 320, 240
ink := graphics.Yellow
err = screen.Animate(func(in graphics.Input) bool {
    if in.KeyDown(graphics.KeyLeft) {
        x = max(16, x-3)
    }
    if in.KeyDown(graphics.KeyRight) {
        x = min(623, x+3)
    }
    if in.KeyDown(graphics.KeyUp) {
        y = max(16, y-3)
    }
    if in.KeyDown(graphics.KeyDown) {
        y = min(463, y+3)
    }
    if in.KeyPressed(graphics.KeySpace) {
        if ink == graphics.Yellow {
            ink = graphics.LightCyan
        } else {
            ink = graphics.Yellow
        }
    }
    screen.Clear(graphics.Black)
    screen.FillCircle(x, y, 16, ink)
    return true
})
if err != nil {
    log.Fatal(err)
}
```

Each focused display frame calls your function once. The rate depends on
the display and the time you spend drawing. Keep the function short and
draw only there. Returning `true` shows the complete frame. If nothing
changed, you can return `true` without drawing. The previous picture stays
visible and you keep receiving input. Remove `Clear` to leave a trail.
Return `false` to close without showing another frame.
For example, replace `return true` with `return !in.KeyPressed(graphics.KeyEnter)`.
Run again to start over. Call one display method per program.

## Keyboard and mouse

In the ball example, `KeyDown` moves the ball as long as you hold an
arrow. `KeyPressed` changes the color only once each time you press Space.

`KeyDown` includes the first frame of a press. `KeyPressed` and `KeyReleased`
are true for one frame each. Keys include the arrows, A–Z, 0–9, Space,
Enter, left and right Shift, Tab and Backspace. Several changes in one
frame are combined. Releasing and immediately pressing again can set both
`KeyReleased` and `KeyPressed` in the same frame.

For a paintbrush, replace the callback body with these lines.

```go
mx, my, inside := in.MousePosition()
if inside && in.MouseDown(graphics.MouseLeft) {
    screen.FillCircle(mx, my, 3, graphics.LightCyan)
}
return true
```

Remove the now unused `x, y` and `ink` declarations too. The mouse uses
canvas pixels even on Retina displays. The four corner pixels count as
inside. Outside the drawing, including any margins, `MousePosition` returns
`0, 0, false`. A drag can continue outside until release. A press starting
outside is ignored. Use `MousePressed` and `MouseReleased` for transitions
with `MouseLeft`, `MouseMiddle` or `MouseRight`.

Switching to the terminal pauses animation. Returning resumes without
catching up. Held controls report a release on return. Release and press
again to use them. By default, **Esc** closes the focused graphics window.

## Confirm before quitting

From the repository root run [Confirm Quit](../examples/confirm/main.go) with `go run ./examples/confirm`.
Press **Esc** or click the close button. The ball stops while you decide.
Press **N** to resume, then try closing again and press **Y** to quit.

In v0.18.0 or later, set `HandleClose: true` in the `graphics.WindowOptions`
you pass to `AnimateWithOptions` or `AnimateFixed`. Keep the decision in
your program. For example, declare `confirm := false` before the update
function and start the function with these lines.

```go
if in.CloseRequested() {
    confirm = true
    return true
}
if confirm {
    if in.KeyPressed(graphics.KeyN) {
        confirm = false
    }
    return !in.KeyPressed(graphics.KeyY)
}
```

Draw the question whenever `confirm` is true. Returning `true` keeps the
window open, even if you ignore the request. Returning `false` exits.
`Show` and `ShowWithOptions` always close normally.

**Esc**, the desktop close button and system quit commands all request a
close. On macOS, try **⌘Q** or **⌘W**. The shortcut consumes **W** until
you release it. Plain **W** still works. Holding **Esc** sends one request.
Release and press again for another.

Requests wait for the next focused update, even across a focus change.
Multiple requests before that update count as one. With fixed animation,
only the first tick in a batch sees the request. At one tick per second
the prompt can take up to a second to appear.

Next → [Try Paint](EXAMPLES.md#gallery), then [draw two Dashboard panels](IMAGES.md#viewports) · [Guide](USER_GUIDE.md)
