# Working on Turbo Graphics

Read [README.md](README.md), the [user guide](docs/USER_GUIDE.md) and the
[contribution guide](docs/CONTRIBUTING.md). Check `git status -sb` and both
staged and unstaged changes before editing. Preserve unrelated work.

- At the start of each task, compare the Ebitengine version in [go.mod](go.mod)
  with [upstream releases](https://github.com/hajimehoshi/ebiten/releases)
  and check [upstream main](https://github.com/hajimehoshi/ebiten/commits/main/)
  for relevant changes since the last review. Distinguish released fixes
  from unreleased work. Record the version or revision reviewed and any
  impact in the PR or task summary, even if no action is needed.
- For Ebitengine upgrades or changes to rendering, window pacing or input,
  follow the [native redraw checks](docs/CONTRIBUTING.md#periodic-redraw).
  Reassess whether the three-draw skip limit is still needed.
- This repository owns the graphics module, tests, benchmarks and examples.
  Turbo Go owns IDE integration, starter pins and offline packaging.
- Preserve the public package name `graphics`. Keep canvas operations
  independent of the window backend and draw on one goroutine.
- Add regression tests for fixes and cover errors and edge cases. Keep
  example programs usable from a separate consumer module.
- Run `make fmt`, review the diff, then run `make check`, `make integration`
  and `git diff --check`. Follow the guide for native and physical checks.
  Report automated and physical observations separately.
- Keep local paths, replacements, vendor trees and build products out of
  commits. Only push, tag or publish when authorized.
