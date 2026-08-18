# Sheme

Sheme is a small Go library that turns a [Wondertone](https://github.com/leraniode/wondertone) palette into a sourceable shell theme.

It maps Wondertone's perceptual `Tone` model into terminal foreground/background/cursor colours, ANSI 0–15 colours, and OSC escape sequences.

## Usage

```go
package main

import (
    "fmt"

    "github.com/dominionthedev/exp/sheme"
    "github.com/leraniode/wondertone/palette"
    "github.com/leraniode/wondertone/tone"
)

func main() {
    base := tone.New(
        tone.Light(10),
        tone.Vibrancy(5),
        tone.Hue(250),
        tone.Named("My Theme Base"),
    )
    text := tone.New(
        tone.Light(92),
        tone.Vibrancy(5),
        tone.Hue(250),
        tone.Named("My Theme Text"),
    )
    accent := tone.New(
        tone.Light(60),
        tone.Vibrancy(72),
        tone.Hue(145),
        tone.Named("My Theme Accent"),
    )

    p, err := palette.New("My Theme").
        Author("me").
        Mood("focused").
        Add(base).
        Add(text).
        Add(accent).
        Build()
    if err != nil {
        panic(err)
    }

    content, err := sheme.Generate(p)
    if err != nil {
        panic(err)
    }
    fmt.Print(content)
}
```

## Pipeline

The default pipeline is:

```text
Extract → Classify → Normalize → Neutralize → Assign → Adjust → Validate
```

`Extract` resolves `"<Palette> Base"`, `"<Palette> Text"`, and `"<Palette> Accent"`, with bare-name and safe defaults as fallbacks.

`Classify` uses Wondertone's semantic `Tone.IsDark()` and native WCAG contrast calculation.

`Normalize` clamps the terminal base tones to practical ranges.

`Neutralize` enforces foreground/background AA contrast and keeps the accent visible and distinct.

`Assign` creates ANSI 0–15 semantic colours.

`Adjust` performs the final ANSI separation pass.

`Validate` rejects an incomplete theme or a foreground/background pair that does not meet AA contrast.

## API

The main entry point is:

```go
content, err := sheme.Generate(palette)
```

For control over the generated `Theme`:

```go
theme, err := sheme.NewPipeline().Run(palette)
```

`Theme` carries the palette metadata (`Name`, `Description`, `Mood`, `Author`, and `Version`) and provides:

```go
theme.Validate()
theme.Render()
theme.Reset()
```

`Reset` emits OSC commands that restore foreground, background, cursor, and the ANSI palette to terminal defaults.

## Design notes

Sheme now uses Wondertone's immutable tone operations (`WithLight`, `WithVibrancy`, `WithHue`, `EnsureContrast`, `PassesAA`, and `ContrastWith`) rather than rebuilding tones from raw coordinates.
This is important because transformations preserve Wondertone metadata and `Energy` instead of silently discarding it.

Sheme does not write files, modify shell state, or detect a terminal. It returns text and leaves I/O and execution to the caller.

## License

MIT
