package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/Hatsume0202/terminal-art-gallery/internal/ai"
	"github.com/Hatsume0202/terminal-art-gallery/internal/ascii"
)

// GeneratorMsg is sent when AI generation completes.
type GeneratorMsg struct {
	Artwork *ascii.Artwork
	Error   error
}

// GeneratorModel handles the AI generation interface.
type GeneratorModel struct {
	generator ai.Generator

	// Input fields
	promptInput textinput.Model
	styleSelect int
	styles      []ai.Style

	// State
	isGenerating bool
	spinner      spinner.Model
	GeneratedArt *ascii.Artwork
	errorMsg     string
	shouldSave   bool

	// Dimensions
	width  int
	height int
}

// NewGeneratorModel creates a new generator model.
func NewGeneratorModel(gen ai.Generator) *GeneratorModel {
	pi := textinput.New()
	pi.Placeholder = "Describe your ASCII art (e.g., 'a majestic dragon')..."
	pi.CharLimit = 200
	pi.Width = 50
	pi.Prompt = "Prompt: "
	pi.Focus()

	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = SpinnerStyle

	return &GeneratorModel{
		generator:    gen,
		promptInput:  pi,
		styleSelect:  0,
		styles:       ai.AvailableStyles(),
		isGenerating: false,
		spinner:      s,
	}
}

// Init initializes the generator model.
func (m *GeneratorModel) Init() tea.Cmd {
	return textinput.Blink
}

// Update handles messages for the generator model.
func (m *GeneratorModel) Update(msg tea.Msg) (*GeneratorModel, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

	case tea.KeyMsg:
		// If generating, only allow cancel
		if m.isGenerating {
			if msg.String() == "esc" || msg.String() == "ctrl+c" {
				m.isGenerating = false
				m.errorMsg = "Generation cancelled"
			}
			return m, nil
		}

		switch msg.String() {
		case "enter":
			if m.promptInput.Value() != "" && !m.isGenerating {
				m.isGenerating = true
				m.errorMsg = ""
				m.GeneratedArt = nil
				style := m.styles[m.styleSelect]
				cmds = append(cmds, m.generateCmd(m.promptInput.Value(), style.ID))
				cmds = append(cmds, m.spinner.Tick)
			}

		case "tab":
			m.styleSelect++
			if m.styleSelect >= len(m.styles) {
				m.styleSelect = 0
			}

		case "shift+tab":
			m.styleSelect--
			if m.styleSelect < 0 {
				m.styleSelect = len(m.styles) - 1
			}

		case "ctrl+s":
			if m.GeneratedArt != nil {
				m.shouldSave = true
			}
		}

		// Update text input
		var cmd tea.Cmd
		m.promptInput, cmd = m.promptInput.Update(msg)
		cmds = append(cmds, cmd)

	case GeneratorMsg:
		m.isGenerating = false
		if msg.Error != nil {
			m.errorMsg = msg.Error.Error()
		} else {
			m.GeneratedArt = msg.Artwork
		}

	case spinner.TickMsg:
		if m.isGenerating {
			var cmd tea.Cmd
			m.spinner, cmd = m.spinner.Update(msg)
			cmds = append(cmds, cmd)
		}
	}

	return m, tea.Batch(cmds...)
}

// View renders the generator interface.
func (m *GeneratorModel) View() string {
	sections := []string{
		SubtitleStyle.Render(fmt.Sprintf("AI Generator — %s", m.generator.Name())),
		"",
	}

	// Prompt input
	sections = append(sections,
		DimTextStyle.Render("Enter your prompt:"),
		InputStyle.Render(m.promptInput.View()),
	)

	// Style selection
	sections = append(sections, "", DimTextStyle.Render("Select style (Tab to change):"))
	var styleButtons []string
	for i, s := range m.styles {
		label := fmt.Sprintf(" %s ", s.Name)
		if i == m.styleSelect {
			styleButtons = append(styleButtons, ActiveButtonStyle.Render(label))
		} else {
			styleButtons = append(styleButtons, ButtonStyle.Render(label))
		}
	}
	sections = append(sections, lipgloss.JoinHorizontal(lipgloss.Left, styleButtons...))

	// Style description
	if m.styleSelect < len(m.styles) {
		desc := m.styles[m.styleSelect].Description
		sections = append(sections, "", DimTextStyle.Render("  "+desc))
	}

	// Generate button hint
	sections = append(sections, "",
		SuccessStyle.Render("  Press Enter to generate ⟳"),
	)

	// Loading indicator
	if m.isGenerating {
		sections = append(sections, "",
			fmt.Sprintf("  %s Generating... please wait", m.spinner.View()),
		)
	}

	// Error message
	if m.errorMsg != "" {
		sections = append(sections, "",
			ErrorStyle.Render(fmt.Sprintf("  Error: %s", m.errorMsg)),
		)
	}

	// Generated result
	if m.GeneratedArt != nil {
		sections = append(sections,
			"",
			Divider(m.width-4),
			"",
			SubtitleStyle.Render("Generated Artwork:"),
			"",
		)

		// Show preview of generated art
		preview := m.GeneratedArt.Preview(20, 60)
		previewBox := lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(ColorCyan).
			Padding(1, 2).
			Render(preview)

		sections = append(sections, previewBox)

		// Stats
		sections = append(sections, "",
			DimTextStyle.Render(fmt.Sprintf(
				"Size: %dx%d | Style: %s | Ctrl+S to save to gallery",
				m.GeneratedArt.Width, m.GeneratedArt.Height,
				m.styles[m.styleSelect].Name,
			)),
		)
	}

	return lipgloss.JoinVertical(lipgloss.Left, sections...)
}

// generateCmd returns a command that performs AI generation asynchronously.
func (m *GeneratorModel) generateCmd(prompt, styleID string) tea.Cmd {
	return func() tea.Msg {
		art, err := m.generator.Generate(prompt, styleID)
		return GeneratorMsg{
			Artwork: art,
			Error:   err,
		}
	}
}

// ShouldSave returns whether the user wants to save the generated art.
func (m *GeneratorModel) ShouldSave() bool {
	return m.shouldSave
}

// ResetSaveFlag resets the save flag after processing.
func (m *GeneratorModel) ResetSaveFlag() {
	m.shouldSave = false
}

// FIX unused imports warning
var _ = strings.TrimSpace
