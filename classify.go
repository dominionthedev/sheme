package sheme

// ClassifyStage analyses the extracted base tones and sets palette-wide
// classification flags used by later stages.
type ClassifyStage struct{}

func (s *ClassifyStage) Name() string { return "classify" }

func (s *ClassifyStage) Process(ctx *Context) error {
	// Use Wondertone's semantic classification instead of duplicating its
	// lightness threshold here.
	ctx.IsDark = ctx.Background.IsDark()
	ctx.IsHighContrast = ctx.Background.ContrastWith(ctx.Foreground) > 7

	// Keep the rest of the pipeline orientation-independent: dark palettes
	// always have the darker tone as Background, light palettes the lighter.
	if ctx.IsDark && ctx.Foreground.Light() < ctx.Background.Light() {
		ctx.Background, ctx.Foreground = ctx.Foreground, ctx.Background
	}
	if !ctx.IsDark && ctx.Foreground.Light() > ctx.Background.Light() {
		ctx.Background, ctx.Foreground = ctx.Foreground, ctx.Background
	}

	return nil
}
