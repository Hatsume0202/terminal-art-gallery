// Package tui provides the Bubble Tea terminal user interface for the art gallery.
package tui

import (
	"github.com/charmbracelet/lipgloss"
)

// Color palette — Charmbracelet-inspired pink/purple/cyan gradient.
var (
	ColorPink       = lipgloss.Color("213")
	ColorPurple     = lipgloss.Color("99")
	ColorCyan       = lipgloss.Color("39")
	ColorTeal       = lipgloss.Color("86")
	ColorGreen      = lipgloss.Color("120")
	ColorYellow     = lipgloss.Color("227")
	ColorOrange     = lipgloss.Color("214")
	ColorRed        = lipgloss.Color("203")
	ColorWhite      = lipgloss.Color("255")
	ColorLightGray  = lipgloss.Color("250")
	ColorGray       = lipgloss.Color("244")
	ColorDarkGray   = lipgloss.Color("238")
	ColorDarkerGray = lipgloss.Color("236")
	ColorBlack      = lipgloss.Color("232")
)

// Base styles
var (
	// AppStyle is the base application style with default colors.
	AppStyle = lipgloss.NewStyle().
			Padding(0).
			Margin(0)

	// ContainerStyle provides a styled container with border.
	ContainerStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(ColorPurple).
			Padding(1, 2)

	// FocusedContainerStyle highlights a focused container.
	FocusedContainerStyle = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(ColorPink).
				Padding(1, 2)

	// TitleStyle is used for main titles.
	TitleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(ColorPink).
			Background(ColorBlack).
			Padding(0, 1).
			MarginBottom(1)

	// SubtitleStyle is used for section headers.
	SubtitleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(ColorCyan).
			Padding(0, 1)

	// NormalTextStyle is the default text style.
	NormalTextStyle = lipgloss.NewStyle().
			Foreground(ColorWhite)

	// DimTextStyle is for secondary/helper text.
	DimTextStyle = lipgloss.NewStyle().
			Foreground(ColorGray)

	// HighlightStyle is used for selected items.
	HighlightStyle = lipgloss.NewStyle().
			Foreground(ColorBlack).
			Background(ColorPink).
			Bold(true).
			Padding(0, 1)

	// SelectedStyle is for selected but not active items.
	SelectedStyle = lipgloss.NewStyle().
			Foreground(ColorPink).
			Border(lipgloss.NormalBorder(), false, false, false, true).
			BorderForeground(ColorPink).
			Padding(0, 1)

	// ErrorStyle is used for error messages.
	ErrorStyle = lipgloss.NewStyle().
			Foreground(ColorRed).
			Bold(true)

	// SuccessStyle is used for success messages.
	SuccessStyle = lipgloss.NewStyle().
			Foreground(ColorGreen).
			Bold(true)

	// InfoStyle is used for informational messages.
	InfoStyle = lipgloss.NewStyle().
			Foreground(ColorCyan)
)

// Navigation/Tab styles
var (
	// TabStyle is the default style for inactive tabs.
	TabStyle = lipgloss.NewStyle().
			Foreground(ColorGray).
			Padding(0, 2).
			MarginRight(1)

	// ActiveTabStyle highlights the active tab.
	ActiveTabStyle = lipgloss.NewStyle().
			Foreground(ColorBlack).
			Background(ColorPink).
			Bold(true).
			Padding(0, 2).
			MarginRight(1)

	// TabSeparatorStyle is the separator between tabs.
	TabSeparatorStyle = lipgloss.NewStyle().
				Foreground(ColorDarkGray)
)

// Status bar styles
var (
	// StatusBarStyle is the style for the bottom status bar.
	StatusBarStyle = lipgloss.NewStyle().
			Foreground(ColorBlack).
			Background(ColorPurple).
			Padding(0, 1).
			Width(80).
			MaxWidth(80)

	// StatusKeyStyle highlights keyboard shortcuts in the status bar.
	StatusKeyStyle = lipgloss.NewStyle().
			Foreground(ColorYellow).
			Background(ColorPurple).
			Bold(true)
)

// Card styles for gallery items
var (
	// CardStyle is the default card style for art previews.
	CardStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(ColorDarkGray).
			Padding(0, 1).
			Margin(0, 1)

	// ActiveCardStyle highlights a selected card.
	ActiveCardStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(ColorPink).
			Padding(0, 1).
			Margin(0, 1)

	// CardTitleStyle is the title text within a card.
	CardTitleStyle = lipgloss.NewStyle().
			Foreground(ColorCyan).
			Bold(true).
			Align(lipgloss.Center)

	// CardCategoryStyle is the category label within a card.
	CardCategoryStyle = lipgloss.NewStyle().
				Foreground(ColorGray).
				Align(lipgloss.Center)
)

// Input styles
var (
	// InputStyle is the style for text input fields.
	InputStyle = lipgloss.NewStyle().
			Foreground(ColorCyan).
			Border(lipgloss.NormalBorder()).
			BorderForeground(ColorPurple).
			Padding(0, 1)

	// FocusedInputStyle highlights a focused input.
	FocusedInputStyle = lipgloss.NewStyle().
				Foreground(ColorCyan).
				Border(lipgloss.NormalBorder()).
				BorderForeground(ColorPink).
				Padding(0, 1)

	// PlaceholderStyle is for placeholder text.
	PlaceholderStyle = lipgloss.NewStyle().
				Foreground(ColorDarkGray)
)

// Button styles
var (
	// ButtonStyle is the default button style.
	ButtonStyle = lipgloss.NewStyle().
			Foreground(ColorWhite).
			Background(ColorPurple).
			Padding(0, 3).
			Margin(1, 0)

	// ActiveButtonStyle highlights a focused/active button.
	ActiveButtonStyle = lipgloss.NewStyle().
				Foreground(ColorBlack).
				Background(ColorPink).
				Bold(true).
				Padding(0, 3).
				Margin(1, 0)
)

// Spinner and progress styles
var (
	// SpinnerStyle is for loading spinners.
	SpinnerStyle = lipgloss.NewStyle().
			Foreground(ColorPink)

	// ProgressBarStyle is foead a progress bar.
	ProgressBarStyle = lipgloss.NewStyle().
				Foreground(ColorCyan)
)

// Helper functions

// GradientText returns a string with a gradient color applied across characters.
// This creates a simple two-color gradient effect.
func GradientText(text string, start, end lipgloss.Color) string {
	runes := []rune(text)
	if len(runes) == 0 {
		return ""
	}

	var result string
	for i, r := range runes {
		t := float64(i) / float64(len(runes)-1)
		color := interpolateColor(start, end, t)
		result += lipgloss.NewStyle().Foreground(lipgloss.Color(color)).Render(string(r))
	}
	return result
}

// interpolateColor creates a simple midpoint between two color names.
// Since lipgloss uses named colors, we pick the closer one based on t.
func interpolateColor(a, b lipgloss.Color, t float64) lipgloss.Color {
	if t < 0.5 {
		return a
	}
	return b
}

// Box creates a bordered box with the given content and style.
func Box(content string, style lipgloss.Style) string {
	return style.Render(content)
}

// Divider returns a horizontal divider line.
func Divider(width int) string {
	return lipgloss.NewStyle().
		Foreground(ColorDarkGray).
		Render(repeatChar("─", width))
}

// Repeat char helper.
func repeatChar(ch string, n int) string {
	result := ""
	for i := 0; i < n; i++ {
		result += ch
	}
	return result
}
