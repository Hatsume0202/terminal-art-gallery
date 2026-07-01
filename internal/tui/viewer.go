package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/Hatsume0202/terminal-art-gallery/internal/ascii"
)

// ViewerModel handles the full-screen ASCII art viewer.
type ViewerModel struct {
	artwork  *ascii.Artwork
	renderer *ascii.Renderer

	// View state
	showInfo   bool
	colorMode  bool
	zoomLevel  int // 0=normal, 1=2x, 2=3x
	scrollY    int

	// Dimensions
	width  int
	height int
}

// NewViewerModel creates a new viewer model.
func NewViewerModel() *ViewerModel {
	return &ViewerModel{
		showInfo:  true,
		colorMode: true,
		zoomLevel: 0,
		scrollY:   0,
	}
}

// SetArtwork sets the artwork to display.
func (m *ViewerModel) SetArtwork(art *ascii.Artwork, renderer *ascii.Renderer) {
	m.artwork = art
	m.renderer = renderer
	m.scrollY = 0
}

// Init initializes the viewer model.
func (m *ViewerModel) Init() tea.Cmd {
	return nil
}

// Update handles messages for the viewer model.
func (m *ViewerModel) Update(msg tea.Msg) (*ViewerModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

	case tea.KeyMsg:
		switch msg.String() {
		case "i":
			m.showInfo = !m.showInfo
		case "c":
			m.colorMode = !m.colorMode
		case "+", "=":
			if m.zoomLevel < 2 {
				m.zoomLevel++
			}
		case "-":
			if m.zoomLevel > 0 {
				m.zoomLevel--
			}
		case "up", "k":
			if m.scrollY > 0 {
				m.scrollY--
			}
		case "down", "j":
			if m.artwork != nil {
				maxScroll := m.artwork.Height * (m.zoomLevel + 1)
				if m.scrollY < maxScroll-m.height+10 {
					m.scrollY++
				}
			}
		case "home":
			m.scrollY = 0
		}
	}

	return m, nil
}

// View renders the artwork viewer.
func (m *ViewerModel) View() string {
	if m.artwork == nil {
		return ContainerStyle.Render("No artwork selected.")
	}

	// Build render options
	opts := ascii.DefaultRenderOptions()
	if !m.colorMode {
		opts.ColorMode = ascii.ColorNone
	}

	// Apply zoom
	zoomFactors := []float64{1.0, 2.0, 3.0}
	if m.zoomLevel < len(zoomFactors) {
		opts.Scale = zoomFactors[m.zoomLevel]
	}

	opts.MaxWidth = m.width - 8
	m.renderer = ascii.NewRenderer(opts)

	// Render the art
	artRendered := m.renderer.Render(m.artwork)

	// Handle scrolling
	if m.scrollY > 0 {
		lines := strings.Split(artRendered, "\n")
		if m.scrollY < len(lines) {
			artRendered = strings.Join(lines[m.scrollY:], "\n")
		}
	}

	// Info panel
	var leftColumn string
	if m.showInfo {
		leftColumn = m.renderer.RenderInfo(m.artwork)
	}

	// Controls hint
	zoomLabel := fmt.Sprintf("Zoom: %.0fx", zoomFactors[m.zoomLevel])
	colorLabel := "Color: on"
	if !m.colorMode {
		colorLabel = "Color: off"
	}
	controls := DimTextStyle.Render(fmt.Sprintf(
		"[i] info  [c] %s  [+/-] %s  [↑↓] scroll  [Esc] back",
		colorLabel, zoomLabel))

	// Layout: info panel on left, artwork on right
	var content string
	if m.showInfo && leftColumn != "" {
		content = lipgloss.JoinHorizontal(
			lipgloss.Top,
			leftColumn,
			"  ",
			artRendered,
		)
	} else {
		content = artRendered
	}

	return lipgloss.JoinVertical(
		lipgloss.Left,
		controls,
		"",
		content,
	)
}

// Artwork returns the current artwork.
func (m *ViewerModel) Artwork() *ascii.Artwork {
	return m.artwork
}
