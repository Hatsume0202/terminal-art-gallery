package ascii

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// ColorMode represents different color rendering options.
type ColorMode int

const (
	// ColorNone renders without color.
	ColorNone ColorMode = iota
	// ColorAnsi renders with ANSI 16-color support.
	ColorAnsi
	// ColorTrueColor renders with 24-bit true color.
	ColorTrueColor
)

// RenderOptions controls how ASCII art is displayed.
type RenderOptions struct {
	// ColorMode determines the color rendering approach.
	ColorMode ColorMode
	// MaxWidth constrains the rendered width (0 = no constraint).
	MaxWidth int
	// MaxHeight constrains the rendered height (0 = no constraint).
	MaxHeight int
	// Scale is the zoom level (1.0 = normal, 2.0 = double).
	Scale float64
	// Border adds a decorative border around the art.
	Border bool
	// BorderStyle is the lipgloss style for the border.
	BorderStyle lipgloss.Style
}

// DefaultRenderOptions returns sensible default rendering options.
func DefaultRenderOptions() RenderOptions {
	return RenderOptions{
		ColorMode: ColorTrueColor,
		MaxWidth:  0,
		MaxHeight: 0,
		Scale:     1.0,
		Border:    true,
		BorderStyle: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("63")).
			Padding(1, 2),
	}
}

// Renderer handles the display of ASCII art with various options.
type Renderer struct {
	opts RenderOptions
}

// NewRenderer creates a new Renderer with the given options.
func NewRenderer(opts RenderOptions) *Renderer {
	return &Renderer{opts: opts}
}

// Render produces the styled string for an artwork.
func (r *Renderer) Render(art *Artwork) string {
	content := art.Content

	// Apply scaling (simple approach: repeat characters)
	if r.opts.Scale > 1.0 && r.opts.Scale <= 3.0 {
		content = r.scaleContent(content, int(r.opts.Scale))
	}

	// Apply width constraint
	if r.opts.MaxWidth > 0 {
		content = r.constrainWidth(content, r.opts.MaxWidth)
	}

	// Apply height constraint
	if r.opts.MaxHeight > 0 {
		lines := strings.Split(content, "\n")
		if len(lines) > r.opts.MaxHeight {
			content = strings.Join(lines[:r.opts.MaxHeight], "\n")
		}
	}

	styled := content

	// Apply lipgloss styling
	artStyle := lipgloss.NewStyle().
		Foreground(r.categoryColor(art.Category))

	if r.opts.Border {
		styled = r.opts.BorderStyle.Render(styled)
	} else {
		styled = artStyle.Render(styled)
	}

	return styled
}

// RenderInfo returns a formatted information panel for the artwork.
func (r *Renderer) RenderInfo(art *Artwork) string {
	infoStyle := lipgloss.NewStyle().
		Border(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color("63")).
		Padding(1, 2).
		Width(40)

	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("213")).
		Render

	labelStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("244")).
		Render

	info := fmt.Sprintf("%s\n\n", titleStyle(art.Title))
	info += fmt.Sprintf("%s %s\n", labelStyle("Author:"), art.Author)
	info += fmt.Sprintf("%s %s\n", labelStyle("Category:"), art.Category)
	info += fmt.Sprintf("%s %dx%d\n", labelStyle("Size:"), art.Width, art.Height)
	info += fmt.Sprintf("%s %s\n", labelStyle("Tags:"), strings.Join(art.Tags, ", "))
	info += fmt.Sprintf("%s %s\n", labelStyle("Source:"), art.Source)
	if art.Description != "" {
		info += fmt.Sprintf("\n%s\n%s", labelStyle("Description:"), art.Description)
	}

	return infoStyle.Render(info)
}

// categoryColor returns a lipgloss color for the given category.
func (r *Renderer) categoryColor(category string) lipgloss.Color {
	switch strings.ToLower(category) {
	case "animals":
		return lipgloss.Color("120") // green
	case "nature":
		return lipgloss.Color("82") // bright green
	case "abstract":
		return lipgloss.Color("213") // pink
	case "ai-generated":
		return lipgloss.Color("39") // blue
	default:
		return lipgloss.Color("252") // light gray
	}
}

// scaleContent scales ASCII art by repeating characters horizontally and vertically.
func (r *Renderer) scaleContent(content string, factor int) string {
	lines := strings.Split(content, "\n")
	var scaled []string

	for _, line := range lines {
		clean := stripANSI(line)
		var scaledLine strings.Builder
		for _, ch := range clean {
			scaledLine.WriteString(strings.Repeat(string(ch), factor))
		}
		// Repeat the line vertically
		for i := 0; i < factor; i++ {
			scaled = append(scaled, scaledLine.String())
		}
	}

	return strings.Join(scaled, "\n")
}

// constrainWidth truncates lines to the given maximum width.
func (r *Renderer) constrainWidth(content string, maxWidth int) string {
	lines := strings.Split(content, "\n")
	var constrained []string
	for _, line := range lines {
		clean := stripANSI(line)
		if len(clean) > maxWidth {
			constrained = append(constrained, clean[:maxWidth])
		} else {
			constrained = append(constrained, clean)
		}
	}
	return strings.Join(constrained, "\n")
}
