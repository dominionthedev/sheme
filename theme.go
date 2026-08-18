package sheme

import (
	"fmt"
	"strings"

	"github.com/leraniode/wondertone/tone"
)

// Theme is the fully resolved terminal theme produced by the pipeline.
type Theme struct {
	Name        string
	Description string
	Mood        string
	Author      string
	Version     string

	Background tone.Tone
	Foreground tone.Tone
	Cursor     tone.Tone
	Colors     [16]tone.Tone
}

// Validate checks the invariants expected by a rendered terminal theme.
func (t *Theme) Validate() error {
	if t.Name == "" {
		return fmt.Errorf("theme name cannot be empty")
	}
	if !t.Foreground.PassesAA(t.Background) {
		return fmt.Errorf("foreground does not meet WCAG AA contrast against background")
	}
	if t.Cursor == (tone.Tone{}) {
		return fmt.Errorf("cursor tone is unset")
	}
	for i, c := range t.Colors {
		if c == (tone.Tone{}) {
			return fmt.Errorf("ANSI color %d is unset", i)
		}
	}
	return nil
}

// Render serializes the theme to a shell-sourceable string.
func (t *Theme) Render() string {
	var sb strings.Builder
	osc := &OSCHandler{}
	sh := &ShellHandler{}

	fmt.Fprintf(&sb, "# Theme: %s\n", commentText(t.Name))
	if t.Author != "" {
		fmt.Fprintf(&sb, "# Author: %s\n", commentText(t.Author))
	}
	if t.Version != "" {
		fmt.Fprintf(&sb, "# Version: %s\n", commentText(t.Version))
	}
	if t.Description != "" {
		fmt.Fprintf(&sb, "# Description: %s\n", commentText(t.Description))
	}
	if t.Mood != "" {
		fmt.Fprintf(&sb, "# Mood: %s\n", commentText(t.Mood))
	}
	sb.WriteString("\n")

	sb.WriteString("# ── Color tokens ────────────────────────────────────────\n")
	sb.WriteString(sh.Export("COLOR_FG", t.Foreground.Hex()) + "\n")
	sb.WriteString(sh.Export("COLOR_BG", t.Background.Hex()) + "\n")
	sb.WriteString(sh.Export("COLOR_CURSOR", t.Cursor.Hex()) + "\n")
	for i, c := range t.Colors {
		sb.WriteString(sh.Export(fmt.Sprintf("COLOR_%d", i), c.Hex()) + "\n")
	}
	sb.WriteString("\n")

	sb.WriteString("# ── Terminal sequences ──────────────────────────────────\n")
	sb.WriteString(sh.Print(osc.Foreground("$COLOR_FG")) + "\n")
	sb.WriteString(sh.Print(osc.Background("$COLOR_BG")) + "\n")
	sb.WriteString(sh.Print(osc.Cursor("$COLOR_CURSOR")) + "\n")
	for i := range t.Colors {
		sb.WriteString(sh.Print(osc.ANSI(i, fmt.Sprintf("$COLOR_%d", i))) + "\n")
	}

	return sb.String()
}

// Reset renders shell commands that restore terminal colours to their defaults.
func (t *Theme) Reset() string {
	sh := &ShellHandler{}
	osc := &OSCHandler{}
	return sh.Print(osc.ResetForeground()) + "\n" +
		sh.Print(osc.ResetBackground()) + "\n" +
		sh.Print(osc.ResetCursor()) + "\n" +
		sh.Print(osc.ResetANSI(-1)) + "\n"
}

func commentText(s string) string {
	return strings.NewReplacer("\r", " ", "\n", " ").Replace(s)
}
