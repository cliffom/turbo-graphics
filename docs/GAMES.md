# Small games

[Guide](USER_GUIDE.md) · [Examples](EXAMPLES.md) · [Task reference](REFERENCE.md)

Start after [moving a ball](ANIMATION.md). Keep rules like scoring and collision response in your Go code.
Run `go run .` in your project after each edit. Press **Esc** to close a normal window.

## Fixed-rate animation

Use `Animate` or `AnimateWithOptions` for one callback per focused
display frame. Use `AnimateFixed` when a game should advance at the same
speed on different displays. For example, [Brick Breaker](../examples/bricks/main.go)
updates the paddle and ball 60 times per second and draws once after
each batch of updates.

Replace the body of `main` in the [standalone program](../README.md#first-drawing)
with this code. The ball moves 60 canvas pixels per second. Tap Space to
reverse direction.

```go
screen, err := graphics.New(320, 180)
if err != nil {
    log.Fatal(err)
}
x, dx := 160, 1
update := func(in graphics.Input) bool {
    if in.KeyPressed(graphics.KeySpace) {
        dx = -dx
    }
    if x+dx < 8 || x+dx > 311 {
        dx = -dx
    }
    x += dx
    return true
}
draw := func() {
    screen.Clear(graphics.Blue)
    screen.FillCircle(x, 90, 8, graphics.Yellow)
}
draw()
options := graphics.WindowOptions{InitialScale: 3, IntegerScale: true}
if err := screen.AnimateFixed(60, update, draw, options); err != nil {
    log.Fatal(err)
}
```

- **Update** game state, input and sounds once per tick. Both callbacks
  are required. Choose 1 through 240 ticks per second. Other rates return
  an error. Return `false` from `update` to skip the rest of the batch and
  close immediately. By default **Esc** and the close button also work between
  ticks. [HandleClose](ANIMATION.md#confirm-before-quitting) waits for an update.
- **Draw** the initial picture before starting. The first focused frame
  starts the clock. At 60 ticks per second a steady 30 Hz display runs
  two updates per frame and draws once. At 120 Hz, every other frame
  needs no update or draw. Fractional time carries forward. If the scene
  looks the same, leave the canvas untouched in `draw` to reuse its pixels
  without another upload.
- **Read input** on each tick. The first tick of a batch gets presses and
  releases observed since the last tick. A short tap can set both while
  `Down` is false. Use `pad.Pressed(graphics.ButtonSouth)` to jump once
  and `pad.Down(graphics.ButtonSouth)` to keep rising. For both quick
  taps and continuous fire, use `Pressed` **or** `Down`. Later ticks in
  that batch keep the latest held controls, mouse position and axes.
  Repeated transitions coalesce. A tap entirely between display samples
  can go unseen.
- **Handle interruptions** in the game. A slow frame catches up at most
  250 ms of simulation (15 ticks at 60 Hz). After a longer gap or a
  return to focus, the clock discards the backlog and pending gameplay actions.
  One immediate update reports `in.Interrupted()`. Previously held
  controls report a release. Release buttons and recenter sticks before
  using them again. The requested rate cannot guarantee evenly spaced
  callbacks or make up lost time after an interruption.
- **Check for disconnects** with `in.Gamepad().Disconnected()`. It reports
  an observed loss once, even if `Connected()` is already true again.
  For example, pause only if a battle is active and either signal is true.
  Leave a paused game paused and let a demo continue.

## Use a gamepad

Both animation modes support one standard gamepad.
Try these changes in [Animate a drawing](ANIMATION.md#animate-a-drawing).
Replace the two horizontal movement checks with

```go
pad := in.Gamepad()
axis, _ := pad.LeftStick()
if in.KeyDown(graphics.KeyLeft) || pad.Down(graphics.ButtonDPadLeft) || axis < -0.35 {
    x = max(16, x-3)
}
if in.KeyDown(graphics.KeyRight) || pad.Down(graphics.ButtonDPadRight) || axis > 0.35 {
    x = min(623, x+3)
}
```

Change the color test to
`if in.KeyPressed(graphics.KeySpace) || pad.Pressed(graphics.ButtonSouth) {`.
Hold a direction to move continuously. Tap the bottom face button to change
color once. The keyboard and mouse still work in the same frame.

- `Down` reports the latest held state. `Pressed` and `Released` each last one
  callback. For a variable-height jump, start on `Pressed` and use `Down`
  to keep rising. [Fixed-rate animation](#fixed-rate-animation) saves a
  press for the first tick that can use it.
- Face buttons use positions (`ButtonSouth`, `ButtonEast`, `ButtonWest`,
  `ButtonNorth`). The D-pad, shoulders, stick clicks, triggers, Back, Start
  and Guide depend on the controller and OS. On macOS, Turbo Graphics asks
  for immediate Back/Select (`ButtonBack`) input on connected controllers.
  This can disable system shortcuts tied to that button during play.
  Start and other buttons keep their normal system gestures.
- `LeftStick()` and `RightStick()` return X and Y from −1 to 1. Right and
  down are positive. Center is (0, 0). The example ignores horizontal drift
  within ±0.35. Choose your own dead zone. `Triggers()` returns left and
  right pressure from 0 (released) to 1 (fully pressed). Digital triggers
  can give just 0 and 1.

`pad.Connected()` reports whether a standard controller is selected.
The first mapped controller found at launch or during play keeps control
until it disconnects or loses its mapping. On loss, held buttons report
one release and axes and triggers return to zero. There is at least one
disconnected display sample before another controller takes over. With
no controller, all readings stay neutral after the release.

On connection or return to the window, the first sample has neutral gamepad
input and reports any releases from losing focus. Release held buttons
and recenter each deflected stick before using it again. To allow for
drift, a stick within 0.15 of center counts as centered and a released
trigger at or below 0.05 counts as at rest. These thresholds apply only
when resuming input.

## Pixel art windows

In the [first drawing](../README.md#first-drawing), use
`graphics.New(384, 216)` and center the circle at (192, 108).
Replace the entire `if` block that calls `Show` with this code.

```go
options := graphics.WindowOptions{
    Title:        "Emberfall — Mosswood Pass",
    InitialScale: 3,
    IntegerScale: true,
}
if err := screen.ShowWithOptions(options); err != nil {
    log.Fatal(err)
}
```

For animation, call `screen.AnimateWithOptions(next, options)` instead,
where `next` is your usual frame callback. An empty title keeps
**Turbo Graphics**. The options apply only to this window. Leave
`IntegerScale` off for the usual smooth fit as the window changes size.
Set [`MaxFPS`](#limit-window-work) to limit window frames and input
samples per second. Leave it at zero for the default pacing.

*`InitialScale` selects the opening size.* Here 3 requests a 1152×648
window in points, including on Retina displays. Zero and 1 both request
384×216. A negative value returns an error. Large requests shrink to fit
within 80% of the display. With `IntegerScale` on, a 1280×800 display
allows 2× (768×432). With it off, the window can use 1024×576.

*`IntegerScale` controls how the canvas fits the window.* You can use
either option alone. Resize to 1280×720 with integer fitting on. The
largest whole scale is 3×, leaving black margins of 64 points on each
side and 36 above and below. Enlarge the window further and the picture
can grow past 3×. Below 1× both settings shrink the picture proportionally
to keep it all visible. Drawing, snapshots and mouse positions stay in
384×216 canvas pixels. The pointer counts as outside in the margins.

## Limit window work

In v0.11.2 and later, `Show`, `Animate` and `AnimateFixed` automatically
reuse the previous picture between periodic redraws when you leave the
canvas untouched. The window keeps sampling input. For example,
[Paint](../examples/paint/main.go) leaves the canvas untouched while
the brush stays still, unless you change color or clear the drawing.
Writing a pixel counts as a change even if you use
the same color, so skip both clearing and drawing when nothing has changed.

On a fast display or with VSync off, the window can still process many
frames per tick. To target 60 window frames per second, add this line
just before the `AnimateFixed` call in the [fixed-rate example](#fixed-rate-animation).

```go
options.MaxFPS = 60
```

The window waits only until the next deadline. It skips missed window
frames and leaves VSync alone. The simulation still runs at the rate you
pass to `AnimateFixed`. With 60 ticks per second, try these settings.

| MaxFPS | What to expect if the window keeps up |
| --- | --- |
| 30 | Two ticks per window frame, then one draw. |
| 60 | About one window frame per tick. |
| 120 | Two input samples per tick, useful for short taps. |
| 0 (default) | The backend sets the pace, which can be very fast with VSync off. |

The backend samples controls before the wait. A limit can delay a response
and a tap between samples can go unseen. Try a higher limit or zero for
latency-sensitive controls. Rendering, VSync and timer precision can all
reduce the actual frame rate.

`MaxFPS` also limits `ShowWithOptions` and `AnimateWithOptions`. The latter
runs your callback once per focused window frame, so limiting it can slow
the animation. Use zero or 5 through 1000. Lower positive rates would put
frames at or beyond the 250 ms interruption threshold. Invalid settings
return an error before the display attempt.

## Test a fixed-rate animation

Import `time` and `github.com/cliffom/turbo-graphics/graphicstest` in a Go test.
Pass the same canvas and callbacks you use with
[`AnimateFixed`](#fixed-rate-animation). Each call
to `Frame` supplies one display sample. In this test, Space goes down and
back up before the first tick. The first update still sees the press.

```go
driver, err := graphicstest.NewFixed(screen, 60, update, draw)
if err != nil {
    t.Fatal(err)
}
start := time.Unix(1, 0)
driver.Frame(start, graphicstest.Sample{})
driver.Frame(start.Add(5*time.Millisecond), graphicstest.Sample{
    Keys: []graphics.Key{graphics.KeySpace},
})
driver.Frame(start.Add(8*time.Millisecond), graphicstest.Sample{})
driver.Frame(start.Add(17*time.Millisecond), graphicstest.Sample{})
```

See the [complete example](../graphicstest/example_test.go) for a check
that the tap moves a pixel just once across two updates. The
[Brick Breaker test](../examples/bricks/main_test.go) checks that a serve
moves the ball the same distance at 30, 60 and 120 display frames per second.

- Draw the initial picture yourself. Supply timestamps in order. The first
  focused sample starts the clock and buffers input. Set `Unfocused` to
  pause. The next focused sample follows the usual interruption rules.
- Describe everything currently held in each sample. Omit a key or button
  to release it. Mouse coordinates use canvas pixels, with (0, 0) inside.
  Use a negative coordinate for outside. Keep `Connected` true on every
  frame with a gamepad, including the initial neutral sample. Supply
  trigger pressures separately from digital buttons.
- Supply `graphicstest.Sample{CloseRequested: true}` for one frame to test
  a close request without a window.
- `Frame` runs callbacks before returning. If `update` returns false,
  `Frame` skips the remaining updates and draw and returns false. Later
  frames return false until you reset.
- `driver.Reset(start)` clears the clock, pending and held input, focus
  history and stop state, then primes a focused, neutral frame at `start`.
  Begin with the next timestamp. Reset your own game state and pixels
  separately. Reuse the driver and input slices for benchmarks.

Each driver runs independently on its calling goroutine. It leaves the
program's one window attempt available. Use a native window to check
display pacing, resizing, focus delivery and closing. Check hardware
mapping and input latency with real devices. A sample cannot describe a
release and re-press that both happened between two samples.

Next → [Play Brick Breaker](EXAMPLES.md#brick-breaker) · [Guide](USER_GUIDE.md)
