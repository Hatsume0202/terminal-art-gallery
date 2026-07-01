package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/Hatsume0202/terminal-art-gallery/internal/ascii"
)

// GalleryModel handles the gallery browsing interface.
type GalleryModel struct {
	catalog *ascii.Catalog

	// Filter state
	categories     []string
	selectedCat    int
	filterCategory string

	// Artwork list
	artworks   []*ascii.Artwork
	cursor     int
	viewStart  int
	viewHeight int

	// Layout
	width  int
	height int
}

// NewGalleryModel creates a new gallery model.
func NewGalleryModel(catalog *ascii.Catalog) *GalleryModel {
	categories := catalog.Categories()
	allCategories := append([]string{"all"}, categories...)

	return &GalleryModel{
		catalog:        catalog,
		categories:     allCategories,
		selectedCat:    0,
		filterCategory: "all",
		artworks:       catalog.Filter("all", "", ""),
		cursor:         0,
		viewStart:      0,
		viewHeight:     10,
	}
}

// Init initializes the gallery model.
func (m *GalleryModel) Init() tea.Cmd {
	return nil
}

// Update handles messages for the gallery model.
func (m *GalleryModel) Update(msg tea.Msg) (*GalleryModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.viewHeight = msg.Height - 15
		if m.viewHeight < 5 {
			m.viewHeight = 5
		}

	case tea.KeyMsg:
		switch msg.String() {
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
				if m.cursor < m.viewStart {
					m.viewStart = m.cursor
				}
			}

		case "down", "j":
			if m.cursor < len(m.artworks)-1 {
				m.cursor++
				if m.cursor >= m.viewStart+m.viewHeight {
					m.viewStart = m.cursor - m.viewHeight + 1
				}
			}

		case "left", "h":
			if m.selectedCat > 0 {
				m.selectedCat--
				m.applyFilter()
			}

		case "right", "l":
			if m.selectedCat < len(m.categories)-1 {
				m.selectedCat++
				m.applyFilter()
			}

		case "home":
			m.cursor = 0
			m.viewStart = 0

		case "end":
			m.cursor = len(m.artworks) - 1
			if m.cursor < 0 {
				m.cursor = 0
			}
			m.viewStart = m.cursor - m.viewHeight + 1
			if m.viewStart < 0 {
				m.viewStart = 0
			}
		}
	}

	return m, nil
}

// View renders the gallery browsing interface.
func (m *GalleryModel) View() string {
	if m.width == 0 {
		return "Loading gallery..."
	}

	// Category filter bar
	categoryBar := m.renderCategoryBar()

	// Stats line
	statsLine := DimTextStyle.Render(
		fmt.Sprintf("%d artworks in %d categories",
			m.catalog.Count(), len(m.catalog.Categories())))

	// Artwork list
	artList := m.renderArtworkList()

	return lipgloss.JoinVertical(
		lipgloss.Left,
		categoryBar,
		"",
		statsLine,
		Divider(m.width-4),
		artList,
	)
}

// renderCategoryBar renders the horizontal category filter.
func (m *GalleryModel) renderCategoryBar() string {
	var items []string
	for i, cat := range m.categories {
		label := cat
		if i == m.selectedCat {
			label = ActiveTabStyle.Render(cat)
		} else {
			label = TabStyle.Render(cat)
		}
		items = append(items, label)
	}

	return lipgloss.NewStyle().
		Width(m.width - 4).
		Render(lipgloss.JoinHorizontal(lipgloss.Left, items...))
}

// renderArtworkList renders the scrollable list of artworks.
func (m *GalleryModel) renderArtworkList() string {
	if len(m.artworks) == 0 {
		return ContainerStyle.Render(
			lipgloss.NewStyle().
				Foreground(ColorGray).
				Align(lipgloss.Center).
				Render("No artworks found in this category.\n\nTry selecting 'all' or another category."),
		)
	}

	// Calculate visible range
	end := m.viewStart + m.viewHeight
	if end > len(m.artworks) {
		end = len(m.artworks)
	}

	var lines []string
	for i := m.viewStart; i < end; i++ {
		art := m.artworks[i]
		line := m.renderArtworkRow(art, i == m.cursor)
		lines = append(lines, line)
	}

	// Show scroll indicators
	if m.viewStart > 0 {
		lines = append([]string{DimTextStyle.Render("  ↑ more above...")}, lines...)
	}
	if end < len(m.artworks) {
		lines = append(lines, DimTextStyle.Render("  ↓ more below..."))
	}

	return lipgloss.JoinVertical(lipgloss.Left, lines...)
}

// renderArtworkRow renders a single artwork row.
func (m *GalleryModel) renderArtworkRow(art *ascii.Artwork, selected bool) string {
	preview := art.Preview(3, 50)
	previewLines := strings.Split(preview, "\n")

	// Left column: info
	info := fmt.Sprintf("%s\n%s  %dx%d  %s",
		SubtitleStyle.Render(art.Title),
		DimTextStyle.Render(art.Category),
		art.Width, art.Height,
		DimTextStyle.Render(strings.Join(art.Tags, ", ")),
	)

	// Right column: preview snippet
	previewBox := lipgloss.NewStyle().
		Width(52).
		Height(5).
		Render(lipgloss.JoinVertical(lipgloss.Left, previewLines...))

	row := lipgloss.JoinHorizontal(
		lipgloss.Top,
		lipgloss.NewStyle().Width(30).Render(info),
		"  ",
		previewBox,
	)

	if selected {
		row = SelectedStyle.Render(row)
	}

	// Add padding
	return lipgloss.NewStyle().Padding(0, 1).Render(row)
}

// applyFilter updates the artwork list based on selected category.
func (m *GalleryModel) applyFilter() {
	if m.selectedCat >= 0 && m.selectedCat < len(m.categories) {
		m.filterCategory = m.categories[m.selectedCat]
		m.artworks = m.catalog.Filter(m.filterCategory, "", "")
		m.cursor = 0
		m.viewStart = 0
	}
}

// SelectedArtwork returns the currently highlighted artwork.
func (m *GalleryModel) SelectedArtwork() *ascii.Artwork {
	if m.cursor < 0 || m.cursor >= len(m.artworks) {
		return nil
	}
	return m.artworks[m.cursor]
}

// Refresh reloads artworks from the catalog.
func (m *GalleryModel) Refresh() {
	m.artworks = m.catalog.Filter(m.filterCategory, "", "")
	if m.cursor >= len(m.artworks) {
		m.cursor = len(m.artworks) - 1
	}
	if m.cursor < 0 {
		m.cursor = 0
	}
}
