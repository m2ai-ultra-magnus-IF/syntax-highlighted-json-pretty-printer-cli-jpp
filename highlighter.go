package main

import (
	"os"

	"github.com/fatih/color"
)

// Highlighter applies ANSI color codes to JSON elements
type Highlighter struct {
	enabled     bool
	keyColor    *color.Color
	strColor    *color.Color
	numColor    *color.Color
	boolColor   *color.Color
	structColor *color.Color
}

// NewHighlighter creates a Highlighter that respects terminal capability
func NewHighlighter(noColor bool) *Highlighter {
	h := &Highlighter{}

	if noColor {
		color.NoColor = true
	} else {
		// Check if stdout is a terminal (handle error explicitly)
		isTTY := false
		if fi, err := os.Stdout.Stat(); err == nil {
			isTTY = (fi.Mode() & os.ModeCharDevice) != 0
		}
		if !isTTY {
			color.NoColor = true
		}
	}

	h.enabled = !color.NoColor
	h.keyColor = color.New(color.FgBlue, color.Bold)
	h.strColor = color.New(color.FgGreen)
	h.numColor = color.New(color.FgYellow)
	h.boolColor = color.New(color.FgRed)
	h.structColor = color.New(color.FgWhite)

	return h
}

func (h *Highlighter) Key(s string) string        { return h.keyColor.Sprint(s) }
func (h *Highlighter) String(s string) string     { return h.strColor.Sprint(s) }
func (h *Highlighter) Number(s string) string     { return h.numColor.Sprint(s) }
func (h *Highlighter) BoolNull(s string) string   { return h.boolColor.Sprint(s) }
func (h *Highlighter) Structural(s string) string { return h.structColor.Sprint(s) }
