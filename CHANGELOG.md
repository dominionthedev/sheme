# Changelog

All notable changes to Sheme are documented here.

---

## [Unreleased]

### Fixed

- Module path corrected to `github.com/dominionthedev/sheme` — left over from
  the repo's earlier life under `dominionthedev/exp`, this broke `go get`
  for anyone consuming the module at its real import path
- `TestHelper` moved out of production code and into `testhelper_test.go`,
  unexported — it was previously shipping as permanent public API on every
  binary that imports the package
- `firstTone()` no longer does a redundant `isZero` check on values that
  `Palette.Get` has already confirmed exist — wondertone's `Palette.Add`
  guarantees every stored tone has a name, so the extra check was dead code

### Added

- Stage-level unit tests for `ExtractStage`, `ClassifyStage`,
  `NormalizeStage`, `NeutralizeStage`, `AssignStage`, and `AdjustStage` —
  previously only integration-level tests existed

### Documentation

- `isZero()` now documents its narrow scope: it only distinguishes
  `firstTone`'s literal "nothing found" sentinel, immediately after a
  lookup. It cannot detect whether a field was later populated, since
  `fromHLV()` never assigns a name — use `t == tone.Tone{}` for that instead.

### Known upstream issue

- `wondertone.Tone.EnsureContrast` picks its search direction (lighter vs
  darker) from the *foreground's own* current lightness (`t.light < 50`)
  rather than from what the background actually needs. For most inputs this
  coincides with the right answer, but for some pairs — e.g. background
  Light=45, foreground Light=55 — it searches the only direction that can
  never reach AA contrast and silently returns the tone unchanged, with no
  error. Sheme's own `NormalizeStage` clamps values into ranges that avoid
  this in the default pipeline, so `Generate()` is not affected today, but
  any custom `WithStages()` pipeline that skips `NormalizeStage` — or any
  other direct caller of `wondertone.EnsureContrast` — can hit it. This
  needs a fix in `wondertone`, not `sheme`; tracked separately.
