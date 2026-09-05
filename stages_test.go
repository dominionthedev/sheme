package sheme

import (
	"testing"

	"github.com/leraniode/wondertone/palette"
	"github.com/leraniode/wondertone/tone"
)

// --- ExtractStage ---

func TestExtractStage_QualifiedNameWinsOverBareName(t *testing.T) {
	qualified := tone.New(tone.Light(15), tone.Vibrancy(10), tone.Hue(200), tone.Named("Nightfall Base"))
	bare := tone.New(tone.Light(40), tone.Vibrancy(10), tone.Hue(200), tone.Named("Base"))
	text := tone.New(tone.Light(90), tone.Vibrancy(5), tone.Hue(200), tone.Named("Text"))

	p, err := palette.New("Nightfall").Add(qualified).Add(bare).Add(text).Build()
	if err != nil {
		t.Fatalf("build palette: %v", err)
	}

	ctx := &Context{Palette: p}
	if err := (&ExtractStage{}).Process(ctx); err != nil {
		t.Fatalf("extract failed: %v", err)
	}

	if ctx.Background.Light() != 15 {
		t.Errorf("expected qualified name %q to win, got Light=%v", "Nightfall Base", ctx.Background.Light())
	}
}

func TestExtractStage_FallsBackToDefaultsWhenPaletteIsSparse(t *testing.T) {
	// Palette only defines a bare "Base" — Text and Accent are absent, so
	// Extract must synthesize both without leaving zero-value tones behind.
	base := tone.New(tone.Light(12), tone.Vibrancy(8), tone.Hue(250), tone.Named("Base"))
	p, err := palette.New("Sparse").Add(base).Build()
	if err != nil {
		t.Fatalf("build palette: %v", err)
	}

	ctx := &Context{Palette: p}
	if err := (&ExtractStage{}).Process(ctx); err != nil {
		t.Fatalf("extract failed: %v", err)
	}

	if ctx.Foreground == (tone.Tone{}) {
		t.Error("Foreground should have a synthesized default, got zero value")
	}
	if ctx.Accent == (tone.Tone{}) {
		t.Error("Accent should have a synthesized default, got zero value")
	}
	if ctx.Cursor != ctx.Accent {
		t.Error("Cursor should default to Accent immediately after extract")
	}
}

func TestExtractStage_AccentDefaultIsComplementOfBackground(t *testing.T) {
	base := tone.New(tone.Light(10), tone.Vibrancy(5), tone.Hue(80), tone.Named("Base"))
	text := tone.New(tone.Light(90), tone.Vibrancy(5), tone.Hue(80), tone.Named("Text"))
	p, err := palette.New("NoAccent").Add(base).Add(text).Build()
	if err != nil {
		t.Fatalf("build palette: %v", err)
	}

	ctx := &Context{Palette: p}
	if err := (&ExtractStage{}).Process(ctx); err != nil {
		t.Fatalf("extract failed: %v", err)
	}

	want := 260.0 // 80 + 180
	if got := ctx.Accent.Hue(); got != want {
		t.Errorf("expected complementary accent hue %v, got %v", want, got)
	}
}

// --- ClassifyStage ---

func TestClassifyStage_DetectsDarkBackground(t *testing.T) {
	ctx := &Context{
		Background: tone.New(tone.Light(10), tone.Named("bg")),
		Foreground: tone.New(tone.Light(90), tone.Named("fg")),
	}
	if err := (&ClassifyStage{}).Process(ctx); err != nil {
		t.Fatalf("classify failed: %v", err)
	}
	if !ctx.IsDark {
		t.Error("expected IsDark=true for a Light(10) background")
	}
}

func TestClassifyStage_SwapsWhenForegroundIsDarkerThanDarkBackground(t *testing.T) {
	// ClassifyStage derives IsDark from Background.Light() itself (<=50),
	// it isn't a flag the caller sets. Background=45 reads as dark, and
	// Foreground=10 is darker still — the wrong way round for a dark
	// theme — so Classify must swap them.
	ctx := &Context{
		Background: tone.New(tone.Light(45), tone.Named("mislabeled-bg")),
		Foreground: tone.New(tone.Light(10), tone.Named("mislabeled-fg")),
	}
	if err := (&ClassifyStage{}).Process(ctx); err != nil {
		t.Fatalf("classify failed: %v", err)
	}
	if ctx.Background.Light() >= ctx.Foreground.Light() {
		t.Errorf("expected Background to end up darker after swap: bg=%v fg=%v",
			ctx.Background.Light(), ctx.Foreground.Light())
	}
}

func TestClassifyStage_SwapsWhenForegroundIsLighterThanLightBackground(t *testing.T) {
	// Background=55 reads as light (>50), and Foreground=95 is even
	// lighter — wrong way round for a light theme — so Classify must swap.
	ctx := &Context{
		Background: tone.New(tone.Light(55), tone.Named("mislabeled-bg")),
		Foreground: tone.New(tone.Light(95), tone.Named("mislabeled-fg")),
	}
	if err := (&ClassifyStage{}).Process(ctx); err != nil {
		t.Fatalf("classify failed: %v", err)
	}
	if ctx.Background.Light() <= ctx.Foreground.Light() {
		t.Errorf("expected Background to end up lighter after swap: bg=%v fg=%v",
			ctx.Background.Light(), ctx.Foreground.Light())
	}
}

// --- NormalizeStage ---

func TestNormalizeStage_ClampsDarkRanges(t *testing.T) {
	ctx := &Context{
		IsDark:     true,
		Background: tone.New(tone.Light(80), tone.Vibrancy(90), tone.Named("bg")), // way above dark bg range
		Foreground: tone.New(tone.Light(10), tone.Vibrancy(90), tone.Named("fg")), // way below dark fg range
		Accent:     tone.New(tone.Light(5), tone.Vibrancy(5), tone.Named("ac")),   // below dark accent range
	}
	if err := (&NormalizeStage{}).Process(ctx); err != nil {
		t.Fatalf("normalize failed: %v", err)
	}

	if l := ctx.Background.Light(); l < 0 || l > 22 {
		t.Errorf("dark background Light=%v out of documented range [0,22]", l)
	}
	if l := ctx.Foreground.Light(); l < 78 || l > 96 {
		t.Errorf("dark foreground Light=%v out of documented range [78,96]", l)
	}
	if l := ctx.Accent.Light(); l < 45 || l > 72 {
		t.Errorf("dark accent Light=%v out of documented range [45,72]", l)
	}
	if ctx.Cursor != ctx.Accent {
		t.Error("Cursor should track Accent after normalize")
	}
}

func TestNormalizeStage_ClampsLightRanges(t *testing.T) {
	ctx := &Context{
		IsDark:     false,
		Background: tone.New(tone.Light(20), tone.Vibrancy(90), tone.Named("bg")),
		Foreground: tone.New(tone.Light(90), tone.Vibrancy(90), tone.Named("fg")),
		Accent:     tone.New(tone.Light(95), tone.Vibrancy(5), tone.Named("ac")),
	}
	if err := (&NormalizeStage{}).Process(ctx); err != nil {
		t.Fatalf("normalize failed: %v", err)
	}

	if l := ctx.Background.Light(); l < 88 || l > 98 {
		t.Errorf("light background Light=%v out of documented range [88,98]", l)
	}
	if l := ctx.Foreground.Light(); l < 8 || l > 35 {
		t.Errorf("light foreground Light=%v out of documented range [8,35]", l)
	}
	if l := ctx.Accent.Light(); l < 28 || l > 55 {
		t.Errorf("light accent Light=%v out of documented range [28,55]", l)
	}
}

// --- NeutralizeStage ---

func TestNeutralizeStage_FixesLowTextContrast(t *testing.T) {
	// Both dark-ish and close together — poor contrast against each other.
	ctx := &Context{
		Background: tone.New(tone.Light(15), tone.Named("bg")),
		Foreground: tone.New(tone.Light(20), tone.Named("fg")),
		Accent:     tone.New(tone.Light(60), tone.Vibrancy(60), tone.Hue(140), tone.Named("ac")),
	}
	if err := (&NeutralizeStage{}).Process(ctx); err != nil {
		t.Fatalf("neutralize failed: %v", err)
	}
	if !ctx.Foreground.PassesAA(ctx.Background) {
		t.Error("expected NeutralizeStage to fix foreground/background AA contrast")
	}
}

func TestNeutralizeStage_EnforcesAccentVisibility(t *testing.T) {
	ctx := &Context{
		IsDark:     true,
		Background: tone.New(tone.Light(10), tone.Named("bg")),
		Foreground: tone.New(tone.Light(90), tone.Named("fg")),
		Accent:     tone.New(tone.Light(15), tone.Vibrancy(60), tone.Hue(30), tone.Named("ac")), // too close to bg
	}
	if err := (&NeutralizeStage{}).Process(ctx); err != nil {
		t.Fatalf("neutralize failed: %v", err)
	}
	if deltaL(ctx.Accent, ctx.Background) < 22.0 {
		t.Errorf("expected accent to be pushed at least 22 Light units from background, got delta=%v",
			deltaL(ctx.Accent, ctx.Background))
	}
}

func TestNeutralizeStage_ClampsAccentVibrancy(t *testing.T) {
	tooDull := &Context{
		Background: tone.New(tone.Light(10), tone.Named("bg")),
		Foreground: tone.New(tone.Light(90), tone.Named("fg")),
		Accent:     tone.New(tone.Light(60), tone.Vibrancy(10), tone.Hue(30), tone.Named("ac")),
	}
	if err := (&NeutralizeStage{}).Process(tooDull); err != nil {
		t.Fatalf("neutralize failed: %v", err)
	}
	if tooDull.Accent.Vibrancy() != 50 {
		t.Errorf("expected dull accent raised to Vibrancy=50, got %v", tooDull.Accent.Vibrancy())
	}

	tooVivid := &Context{
		Background: tone.New(tone.Light(10), tone.Named("bg")),
		Foreground: tone.New(tone.Light(90), tone.Named("fg")),
		Accent:     tone.New(tone.Light(60), tone.Vibrancy(99), tone.Hue(30), tone.Named("ac")),
	}
	if err := (&NeutralizeStage{}).Process(tooVivid); err != nil {
		t.Fatalf("neutralize failed: %v", err)
	}
	if tooVivid.Accent.Vibrancy() != 80 {
		t.Errorf("expected oversaturated accent capped to Vibrancy=80, got %v", tooVivid.Accent.Vibrancy())
	}
}

func TestNeutralizeStage_EnforcesAccentHueSeparationFromForeground(t *testing.T) {
	ctx := &Context{
		Background: tone.New(tone.Light(10), tone.Hue(250), tone.Named("bg")),
		Foreground: tone.New(tone.Light(90), tone.Hue(250), tone.Named("fg")),
		Accent:     tone.New(tone.Light(60), tone.Vibrancy(60), tone.Hue(255), tone.Named("ac")), // only 5° from fg hue
	}
	if err := (&NeutralizeStage{}).Process(ctx); err != nil {
		t.Fatalf("neutralize failed: %v", err)
	}
	if deltaH(ctx.Accent, ctx.Foreground) < 30.0 {
		t.Errorf("expected accent hue separated at least 30° from foreground, got delta=%v",
			deltaH(ctx.Accent, ctx.Foreground))
	}
}

// --- AssignStage ---

func setupAssignContext(isDark bool) *Context {
	return &Context{
		IsDark:     isDark,
		Background: tone.New(tone.Light(10), tone.Named("bg")),
		Foreground: tone.New(tone.Light(90), tone.Named("fg")),
		Accent:     tone.New(tone.Light(60), tone.Vibrancy(70), tone.Hue(145), tone.Named("ac")),
	}
}

func TestAssignStage_DarkFillsAllSixteenSlots(t *testing.T) {
	ctx := setupAssignContext(true)
	if err := (&AssignStage{}).Process(ctx); err != nil {
		t.Fatalf("assign failed: %v", err)
	}
	// Match Theme.Validate()'s own "is this slot populated" check
	// (struct equality against the zero value) rather than isZero(),
	// which tests name-presence and is scoped to ExtractStage's lookup —
	// AssignStage's light() intentionally emits unnamed black/white tones.
	for i, c := range ctx.Colors {
		if c == (tone.Tone{}) {
			t.Errorf("dark ANSI slot %d left unset", i)
		}
	}
	if ctx.Colors[0] != ctx.Background {
		t.Error("dark ANSI 0 should equal Background")
	}
	if ctx.Colors[7] != ctx.Foreground {
		t.Error("dark ANSI 7 should equal Foreground")
	}
}

func TestAssignStage_LightFillsAllSixteenSlots(t *testing.T) {
	ctx := setupAssignContext(false)
	if err := (&AssignStage{}).Process(ctx); err != nil {
		t.Fatalf("assign failed: %v", err)
	}
	for i, c := range ctx.Colors {
		if c == (tone.Tone{}) {
			t.Errorf("light ANSI slot %d left unset", i)
		}
	}
	if ctx.Colors[7] != ctx.Background {
		t.Error("light ANSI 7 should equal Background")
	}
}

// --- AdjustStage ---

func TestAdjustStage_PullsBrightVariantsApartFromBase(t *testing.T) {
	ctx := setupAssignContext(true)
	if err := (&AssignStage{}).Process(ctx); err != nil {
		t.Fatalf("assign failed: %v", err)
	}
	// Force a bright/base collision the way a hostile palette could.
	ctx.Colors[9] = withL(ctx.Colors[1], ctx.Colors[1].Light())

	if err := (&AdjustStage{}).Process(ctx); err != nil {
		t.Fatalf("adjust failed: %v", err)
	}
	if diff := ctx.Colors[9].Light() - ctx.Colors[1].Light(); diff < 9.0 {
		t.Errorf("expected bright ANSI 9 separated from base ANSI 1 by >= 9 Light units, got %v", diff)
	}
}

func TestAdjustStage_PullsSemanticColorsAwayFromBackground(t *testing.T) {
	ctx := setupAssignContext(true)
	if err := (&AssignStage{}).Process(ctx); err != nil {
		t.Fatalf("assign failed: %v", err)
	}
	// Force a semantic slot to collide with the background.
	ctx.Colors[2] = withL(ctx.Colors[2], ctx.Background.Light()+2)

	if err := (&AdjustStage{}).Process(ctx); err != nil {
		t.Fatalf("adjust failed: %v", err)
	}
	if deltaL(ctx.Colors[2], ctx.Background) < 18.0 {
		t.Errorf("expected semantic color pulled >= 18 Light units from background, got delta=%v",
			deltaL(ctx.Colors[2], ctx.Background))
	}
}
