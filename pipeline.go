package sheme

import (
	"fmt"

	"github.com/leraniode/wondertone/palette"
	"github.com/leraniode/wondertone/tone"
)

// Stage is one step in palette → theme conversion.
type Stage interface {
	Name() string
	Process(ctx *Context) error
}

// Context carries all palette state through the pipeline.
type Context struct {
	Palette *palette.Palette

	Background tone.Tone
	Foreground tone.Tone
	Cursor     tone.Tone
	Accent     tone.Tone

	IsDark         bool
	IsHighContrast bool
	Colors         [16]tone.Tone
}

func (c *Context) Theme() *Theme {
	return &Theme{
		Name:        c.Palette.Name(),
		Description: c.Palette.Description(),
		Mood:        c.Palette.Mood(),
		Author:      c.Palette.Author(),
		Version:     c.Palette.Version(),
		Background:  c.Background,
		Foreground:  c.Foreground,
		Cursor:      c.Cursor,
		Colors:      c.Colors,
	}
}

// Pipeline runs a sequence of stages converting a palette into a Theme.
type Pipeline struct {
	stages []Stage
}

// NewPipeline returns the default pipeline:
// Extract → Classify → Normalize → Neutralize → Assign → Adjust.
func NewPipeline() *Pipeline {
	return &Pipeline{stages: []Stage{
		&ExtractStage{},
		&ClassifyStage{},
		&NormalizeStage{},
		&NeutralizeStage{},
		&AssignStage{},
		&AdjustStage{},
	}}
}

// WithStages replaces the pipeline stages. It is useful for applications that
// need to insert a project-specific transformation while keeping Pipeline.Run.
func (p *Pipeline) WithStages(stages ...Stage) *Pipeline {
	p.stages = append([]Stage(nil), stages...)
	return p
}

func (p *Pipeline) Run(pal *palette.Palette) (*Theme, error) {
	if pal == nil {
		return nil, fmt.Errorf("palette cannot be nil")
	}

	ctx := &Context{Palette: pal}
	for _, stage := range p.stages {
		if stage == nil {
			return nil, fmt.Errorf("pipeline contains a nil stage")
		}
		if err := stage.Process(ctx); err != nil {
			return nil, fmt.Errorf("[%s] %w", stage.Name(), err)
		}
	}

	theme := ctx.Theme()
	if err := theme.Validate(); err != nil {
		return nil, fmt.Errorf("[validate] %w", err)
	}
	return theme, nil
}
