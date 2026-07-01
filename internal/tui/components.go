package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Tab represents a navigation tab in the UI.
type Tab struct {
	Title string
	Key   string
	Index int
}

// DefaultTabs returns the standard tab configuration.
func DefaultTabs() []Tab {
	return []Tab{
		{Title: "Gallery", Key: "1", Index: 0},
		{Title: "AI Generator", Key: "2", Index: 1},
		{Title: "Steganography", Key: "3", Index: 2},
		{Title: "Settings", Key: "4", Index: 3},
		{Title: "Help", Key: "5", Index: 4},
	}
}

// RenderTabs renders a tab bar with the active tab highlighted.
func RenderTabs(tabs []Tab, activeIndex int, width int) string {
	var rendered []string
	for _, tab := range tabs {
		label := fmt.Sprintf(" %s (%s) ", tab.Title, tab.Key)
		if tab.Index == activeIndex {
			rendered = append(rendered, ActiveTabStyle.Render(label))
		} else {
			rendered = append(rendered, TabStyle.Render(label))
		}
	}

	return lipgloss.NewStyle().
		Width(width).
		Align(lipgloss.Center).
		Render(lipgloss.JoinHorizontal(lipgloss.Top, rendered...))
}

// RenderStatusBar renders the bottom status bar with key hints.
func RenderStatusBar(hints []string) string {
	var parts []string
	for i, hint := range hints {
		if i > 0 {
			parts = append(parts, DimTextStyle.Render(" | "))
		}
		// Bold the key part
		parts = append(parts, StatusBarStyle.Render(hint))
	}
	return lipgloss.JoinHorizontal(lipgloss.Center, parts...)
}

// RenderCard renders an art preview card.
func RenderCard(title, category, preview string, width, height int, active bool) string {
	var style lipgloss.Style
	if active {
		style = ActiveCardStyle
	} else {
		style = CardStyle
	}

	style = style.Width(width).Height(height)

	content := lipgloss.JoinVertical(
		lipgloss.Center,
		CardTitleStyle.Render(title),
		CardCategoryStyle.Render(category),
		"",
		preview,
	)

	return style.Render(content)
}

// RenderHelpPanel renders the help information panel.
func RenderHelpPanel() string {
	helpContent := `
Welcome to Terminal Art Gallery! 🎨

A beautiful terminal-based ASCII art gallery
built with Bubble Tea and Charmbracelet.

  NAVIGATION
  ─────────────────────────────
  ← → / 1-5    Switch tabs
  ↑ ↓          Navigate items
  Enter        Select / View
  Esc          Go back
  q / Ctrl+C   Quit

  TABS
  ─────────────────────────────
  Gallery      Browse ASCII art
  AI Gen       Generate with AI
  Stegano...   Hide secret msgs
  Settings     Configuration
  Help         This screen

  FEATURES
  ─────────────────────────────
  • 10+ built-in ASCII artworks
  • AI-powered art generation
  • Steganography (3 methods)
  • HTTP API server
  • GitHub Pages showcase

  Enjoy exploring! ✨
`
	return ContainerStyle.Render(lipgloss.NewStyle().
		Foreground(ColorWhite).
		Render(strings.TrimSpace(helpContent)))
}

// RenderSettingsPanel renders the settings screen.
func RenderSettingsPanel(hasOpenAI bool, serverPort string) string {
	openAIStatus := "❌ Not configured"
	if hasOpenAI {
		openAIStatus = "✅ Configured"
	}

	content := fmt.Sprintf(`
Settings ⚙️

  Configuration
  ─────────────────────────────
  OpenAI API:     %s
  Server Port:    %s
  Gallery Dir:    gallery/
  Data Dir:       data/

  Environment Variables
  ─────────────────────────────
  OPENAI_API_KEY    Set for AI generation
  SERVER_PORT       Server port (default 8080)
  GALLERY_DIR       Custom gallery path

  Controls
  ─────────────────────────────
  Toggle Color:    c
  Reset Settings:  r
`, openAIStatus, serverPort)

	return ContainerStyle.Render(lipgloss.NewStyle().
		Foreground(ColorWhite).
		Render(strings.TrimSpace(content)))
}

// RenderNotification renders a temporary notification message.
func RenderNotification(message string, isError bool) string {
	if isError {
		return ErrorStyle.Render(message)
	}
	return SuccessStyle.Render(message)
}

// HorizontalJoin is a convenience wrapper for lipgloss.JoinHorizontal.
func HorizontalJoin(position lipgloss.Position, strs ...string) string {
	return lipgloss.JoinHorizontal(position, strs...)
}

// VerticalJoin is a convenience wrapper for lipgloss.JoinVertical.
func VerticalJoin(position lipgloss.Position, strs ...string) string {
	return lipgloss.JoinVertical(position, strs...)
}
