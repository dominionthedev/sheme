package sheme

// NeutralizeStage fixes problematic colour conditions that cause poor
// visibility in terminal emulators. It operates after normalization.
type NeutralizeStage struct{}

func (s *NeutralizeStage) Name() string { return "neutralize" }

func (s *NeutralizeStage) Process(ctx *Context) error {
	s.enforceTextContrast(ctx)
	s.enforceAccentVisibility(ctx)
	s.enforceAccentVibrancy(ctx)
	s.enforceAccentHueSeparation(ctx)
	ctx.Cursor = ctx.Accent
	return nil
}

func (s *NeutralizeStage) enforceTextContrast(ctx *Context) {
	if ctx.Foreground.PassesAA(ctx.Background) {
		return
	}

	// Wondertone owns the contrast algorithm and preserves the tone's hue,
	// vibrancy, energy, metadata, and other properties while adjusting lightness.
	ctx.Foreground = ctx.Foreground.EnsureContrast(ctx.Background, "AA")
}

func (s *NeutralizeStage) enforceAccentVisibility(ctx *Context) {
	const minDeltaL = 22.0
	if deltaL(ctx.Accent, ctx.Background) >= minDeltaL {
		return
	}

	bgL := ctx.Background.Light()
	if ctx.IsDark {
		ctx.Accent = withL(ctx.Accent, clamp(bgL+minDeltaL, 0, 100))
	} else {
		ctx.Accent = withL(ctx.Accent, clamp(bgL-minDeltaL, 0, 100))
	}
}

func (s *NeutralizeStage) enforceAccentVibrancy(ctx *Context) {
	switch v := ctx.Accent.Vibrancy(); {
	case v < 35:
		ctx.Accent = withV(ctx.Accent, 50)
	case v > 88:
		ctx.Accent = withV(ctx.Accent, 80)
	}
}

func (s *NeutralizeStage) enforceAccentHueSeparation(ctx *Context) {
	const minDeltaH = 30.0
	if deltaH(ctx.Accent, ctx.Foreground) >= minDeltaH {
		return
	}

	ctx.Accent = withH(ctx.Accent, ctx.Accent.Hue()+60)
}
