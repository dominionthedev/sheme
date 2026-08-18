// Package sheme is a shell theme engine for [Wondertone](https://github.com/leraniode/wondertone) palettes.
//
// It converts a palette into a terminal-oriented Theme through a staged
// colour pipeline:
//
//	Extract → Classify → Normalize → Neutralize → Assign → Adjust → Validate
//
// The package is deliberately concerned with transformation and rendering,
// not filesystem or shell process management.
package sheme

import "github.com/leraniode/wondertone/palette"

// Generate converts a Wondertone palette to a shell-sourceable theme string
// using the default pipeline.
func Generate(p *palette.Palette) (string, error) {
	theme, err := NewPipeline().Run(p)
	if err != nil {
		return "", err
	}
	return theme.Render(), nil
}
