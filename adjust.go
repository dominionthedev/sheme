package sheme

// AdjustStage performs the final quality pass over the assigned ANSI colours.
type AdjustStage struct{}

func (s *AdjustStage) Name() string { return "adjust" }

func (s *AdjustStage) Process(ctx *Context) error {
	s.semanticContrast(ctx)
	s.brightSeparation(ctx)
	return nil
}

func (s *AdjustStage) semanticContrast(ctx *Context) {
	const minDeltaBG = 18.0
	const minDeltaFG = 12.0

	bgL := ctx.Background.Light()
	fgL := ctx.Foreground.Light()

	for i := 1; i <= 6; i++ {
		t := ctx.Colors[i]
		if deltaL(t, ctx.Background) < minDeltaBG {
			if ctx.IsDark {
				t = withL(t, clamp(bgL+22, 0, 100))
			} else {
				t = withL(t, clamp(bgL-22, 0, 100))
			}
		}

		if deltaL(t, ctx.Foreground) < minDeltaFG {
			t = withL(t, (bgL+fgL)/2)
		}

		ctx.Colors[i] = t
	}
}

func (s *AdjustStage) brightSeparation(ctx *Context) {
	const minDelta = 9.0

	for i := 1; i <= 6; i++ {
		base := ctx.Colors[i]
		bright := ctx.Colors[i+8]
		diff := bright.Light() - base.Light()
		if diff < minDelta {
			ctx.Colors[i+8] = withL(bright, clamp(base.Light()+minDelta, 0, 100))
		}
	}
}
