package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/Hatsume0202/terminal-art-gallery/internal/ai"
	"github.com/Hatsume0202/terminal-art-gallery/internal/ascii"
)

// Page represents a screen in the application.
type Page int

const (
	PageGallery Page = iota
	PageViewer
	PageGenerator
	PageSteganography
	PageSettings
	PageHelp
)

// AppModel is the main Bubble Tea model for the application.
type AppModel struct {
	// Dimensions
	width  int
	height int
	ready  bool

	// Navigation
	tabs        []Tab
	activeTab   int
	currentPage Page

	// Data
	catalog   *ascii.Catalog
	generator ai.Generator
	renderer  *ascii.Renderer

	// Sub-models
	galleryModel       *GalleryModel
	viewerModel        *ViewerModel
	generatorModel     *GeneratorModel
	steganographyModel *SteganographyModel

	// UI components
	spinner spinner.Model

	// Configuration
	showColor    bool
	serverPort   string
	hasOpenAI    bool
	notification string
	notifError   bool
	notifTimer   int
}

// NewAppModel creates a new application model.
func NewAppModel(catalog *ascii.Catalog, gen ai.Generator, serverPort string, hasOpenAI bool) *AppModel {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = SpinnerStyle

	renderer := ascii.NewRenderer(ascii.DefaultRenderOptions())

	return &AppModel{
		tabs:        DefaultTabs(),
		activeTab:   0,
		currentPage: PageGallery,

		catalog:   catalog,
		generator: gen,
		renderer:  renderer,

		galleryModel:       NewGalleryModel(catalog),
		viewerModel:        NewViewerModel(),
		generatorModel:     NewGeneratorModel(gen),
		steganographyModel: NewSteganographyModel(),

		spinner:    s,
		showColor:  true,
		serverPort: serverPort,
		hasOpenAI:  hasOpenAI,
	}
}

// Init initializes the model and returns the initial command.
func (m *AppModel) Init() tea.Cmd {
	return tea.Batch(
		m.spinner.Tick,
		m.galleryModel.Init(),
	)
}

// Update handles messages and updates the model state.
func (m *AppModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.ready = true
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			// Quit the application
			return m, tea.Quit

		case "left", "shift+tab":
			if m.currentPage == PageGallery || m.currentPage == PageGenerator ||
				m.currentPage == PageSteganography || m.currentPage == PageSettings ||
				m.currentPage == PageHelp {
				m.activeTab--
				if m.activeTab < 0 {
					m.activeTab = len(m.tabs) - 1
				}
				m.switchToTab(m.activeTab)
			}

		case "right", "tab":
			if m.currentPage == PageGallery || m.currentPage == PageGenerator ||
				m.currentPage == PageSteganography || m.currentPage == PageSettings ||
				m.currentPage == PageHelp {
				m.activeTab++
				if m.activeTab >= len(m.tabs) {
					m.activeTab = 0
				}
				m.switchToTab(m.activeTab)
			}

		case "1":
			m.activeTab = 0
			m.switchToTab(0)
		case "2":
			m.activeTab = 1
			m.switchToTab(1)
		case "3":
			m.activeTab = 2
			m.switchToTab(2)
		case "4":
			m.activeTab = 3
			m.switchToTab(3)
		case "5":
			m.activeTab = 4
			m.switchToTab(4)

		case "esc":
			// Go back to gallery if in viewer
			if m.currentPage == PageViewer {
				m.switchToTab(0)
			}

		case "c":
			if m.currentPage == PageSettings {
				m.showColor = !m.showColor
				m.setNotification(
					fmt.Sprintf("Color mode: %v", m.showColor), false)
			}
		}

		// Handle Enter key for gallery → viewer transition
		if msg.String() == "enter" && m.currentPage == PageGallery {
			selected := m.galleryModel.SelectedArtwork()
			if selected != nil {
				m.viewerModel.SetArtwork(selected, m.renderer)
				m.currentPage = PageViewer
				return m, nil
			}
		}

	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		cmds = append(cmds, cmd)
	}

	// Decrease notification timer
	if m.notifTimer > 0 {
		m.notifTimer--
		if m.notifTimer == 0 {
			m.notification = ""
		}
	}

	// Update sub-models based on current page
	var cmd tea.Cmd
	switch m.currentPage {
	case PageGallery:
		m.galleryModel, cmd = m.galleryModel.Update(msg)
		cmds = append(cmds, cmd)
	case PageViewer:
		m.viewerModel, cmd = m.viewerModel.Update(msg)
		cmds = append(cmds, cmd)
	case PageGenerator:
		genModel, genCmd := m.generatorModel.Update(msg)
		m.generatorModel = genModel
		cmds = append(cmds, genCmd)

		// Handle artwork saving from generator
		if m.generatorModel.ShouldSave() && m.generatorModel.GeneratedArt != nil {
			art := m.generatorModel.GeneratedArt
			if err := m.catalog.Add(art); err != nil {
				m.setNotification("Failed to save: "+err.Error(), true)
			} else {
				m.setNotification("Artwork saved to gallery!", false)
			}
			m.generatorModel.ResetSaveFlag()
		}
	case PageSteganography:
		m.steganographyModel, cmd = m.steganographyModel.Update(msg)
		cmds = append(cmds, cmd)
	}

	return m, tea.Batch(cmds...)
}

// View renders the current application state.
func (m *AppModel) View() string {
	if !m.ready {
		return "Initializing..."
	}

	// Header with title
	header := m.renderHeader()

	// Tab bar
	tabBar := RenderTabs(m.tabs, m.activeTab, m.width)

	// Main content based on current page
	var content string
	switch m.currentPage {
	case PageGallery:
		content = m.galleryModel.View()
	case PageViewer:
		content = m.viewerModel.View()
	case PageGenerator:
		content = m.generatorModel.View()
	case PageSteganography:
		content = m.steganographyModel.View()
	case PageSettings:
		content = RenderSettingsPanel(m.hasOpenAI, m.serverPort)
	case PageHelp:
		content = RenderHelpPanel()
	}

	// Notification
	var notification string
	if m.notification != "" {
		notification = RenderNotification(m.notification, m.notifError)
	}

	// Status bar
	statusBar := m.renderStatusBar()

	// Assemble all sections
	sections := []string{
		header,
		tabBar,
		"",
		content,
	}

	if notification != "" {
		sections = append(sections, notification)
	}

	sections = append(sections, "", statusBar)

	return lipgloss.JoinVertical(lipgloss.Left, sections...)
}

// renderHeader renders the application header.
func (m *AppModel) renderHeader() string {
	title := "🎨 Terminal Art Gallery"
	if m.showColor {
		title = GradientText(title, ColorPink, ColorCyan)
	}

	return lipgloss.NewStyle().
		Width(m.width).
		Align(lipgloss.Center).
		Bold(true).
		Padding(1, 0).
		Background(ColorBlack).
		Render(title)
}

// renderStatusBar renders the context-sensitive status bar.
func (m *AppModel) renderStatusBar() string {
	var hints []string

	switch m.currentPage {
	case PageGallery:
		hints = []string{
			"←→ switch tabs",
			"↑↓ navigate",
			"Enter view",
			"q quit",
		}
	case PageViewer:
		hints = []string{
			"Esc back",
			"+/- zoom",
			"c toggle color",
			"q quit",
		}
	case PageGenerator:
		hints = []string{
			"Tab next field",
			"Enter generate",
			"Ctrl+S save",
			"q quit",
		}
	case PageSteganography:
		hints = []string{
			"Tab switch panel",
			"Enter process",
			"m change method",
			"q quit",
		}
	case PageSettings:
		hints = []string{
			"c toggle color",
			"r reset",
			"q quit",
		}
	case PageHelp:
		hints = []string{
			"Esc back",
			"q quit",
		}
	}

	var parts []string
	for _, hint := range hints {
		parts = append(parts, StatusBarStyle.Render(hint))
	}

	return lipgloss.NewStyle().
		Width(m.width).
		Background(ColorPurple).
		Render(lipgloss.JoinHorizontal(lipgloss.Center, parts...))
}

// switchToTab changes the active tab and page.
func (m *AppModel) switchToTab(index int) {
	m.activeTab = index
	switch index {
	case 0:
		m.currentPage = PageGallery
	case 1:
		m.currentPage = PageGenerator
	case 2:
		m.currentPage = PageSteganography
	case 3:
		m.currentPage = PageSettings
	case 4:
		m.currentPage = PageHelp
	}
}

// setNotification displays a temporary notification.
func (m *AppModel) setNotification(msg string, isError bool) {
	m.notification = msg
	m.notifError = isError
	m.notifTimer = 60 // ~1 second at 60fps
}

// Helper to truncate strings.
func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}

// Ensure AppModel implements tea.Model.
var _ tea.Model = (*AppModel)(nil)

// imported strings for view rendering.
var _ = strings.TrimSpace
