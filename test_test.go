package sheme

import (
	"strings"
	"testing"

	"github.com/leraniode/wondertone/palette"
	"github.com/leraniode/wondertone/tone"
)

func testPalette(t *testing.T) *palette.Palette {
	t.Helper()

	base := tone.New(tone.Light(10), tone.Vibrancy(6), tone.Hue(250), tone.Named("Aurora Base"))
	text := tone.New(tone.Light(92), tone.Vibrancy(5), tone.Hue(250), tone.Named("Aurora Text"))
	accent := tone.New(tone.Light(60), tone.Vibrancy(72), tone.Hue(145), tone.Named("Aurora Accent"))

	p, err := palette.New("Aurora").
		Description("A dark terminal palette").
		Mood("focused").
		Author("leraniode").
		Version("1.0.0").
		Add(base).
		Add(text).
		Add(accent).
		Build()
	if err != nil {
		t.Fatalf("build test palette: %v", err)
	}
	return p
}

func TestGenerate(t *testing.T) {
	content, err := Generate(testPalette(t))
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}

	h := &TestHelper{}
	if !h.IsValidTheme(content) {
		t.Errorf("theme failed structural validation:\n%s", content)
	}
	if !h.HasAllANSI(content) {
		t.Errorf("theme missing ANSI slots:\n%s", content)
	}
	if !h.HasAllOSC(content) {
		t.Errorf("theme missing OSC sequences:\n%s", content)
	}
}

func TestPipeline_NilPalette(t *testing.T) {
	_, err := NewPipeline().Run(nil)
	if err == nil {
		t.Error("expected error for nil palette, got nil")
	}
}

func TestTheme_Metadata(t *testing.T) {
	theme, err := NewPipeline().Run(testPalette(t))
	if err != nil {
		t.Fatalf("pipeline failed: %v", err)
	}

	if theme.Name != "Aurora" || theme.Author != "leraniode" || theme.Mood != "focused" || theme.Version != "1.0.0" {
		t.Fatalf("metadata not propagated: %+v", theme)
	}
	if !strings.Contains(theme.Render(), "# Description: A dark terminal palette") {
		t.Error("render output missing palette description")
	}
}

func TestTheme_Validate(t *testing.T) {
	theme, err := NewPipeline().Run(testPalette(t))
	if err != nil {
		t.Fatalf("pipeline failed: %v", err)
	}
	if err := theme.Validate(); err != nil {
		t.Fatalf("generated theme should validate: %v", err)
	}
}

func TestTheme_Reset(t *testing.T) {
	reset := (&Theme{}).Reset()
	for _, want := range []string{`\033]110`, `\033]111`, `\033]112`, `\033]104`} {
		if !strings.Contains(reset, want) {
			t.Errorf("Reset() missing sequence %q", want)
		}
	}
}

func TestToneAdjustmentsPreserveEnergy(t *testing.T) {
	p := tone.New(
		tone.Light(50),
		tone.Vibrancy(70),
		tone.Hue(120),
		tone.Energy(0.35),
		tone.Named("accent"),
	)

	adjusted := withL(p, 60)
	if adjusted.Energy() != p.Energy() {
		t.Fatalf("lightness adjustment changed energy: before=%v after=%v", p.Energy(), adjusted.Energy())
	}
	if adjusted.Name() != p.Name() {
		t.Fatalf("lightness adjustment changed name: before=%q after=%q", p.Name(), adjusted.Name())
	}
}
