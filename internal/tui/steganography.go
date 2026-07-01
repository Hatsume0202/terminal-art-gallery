package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textarea"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/Hatsume0202/terminal-art-gallery/internal/ascii"
	"github.com/Hatsume0202/terminal-art-gallery/internal/steganography"
)

// StegoPanel represents the active panel in the steganography interface.
type StegoPanel int

const (
	StegoPanelEncode StegoPanel = iota
	StegoPanelDecode
)

// SteganographyModel handles the steganography interface.
type SteganographyModel struct {
	// Panel state
	activePanel StegoPanel

	// Method selection
	methods      []steganography.Method
	selectedMethod int

	// Encode inputs
	carrierInput  textarea.Model
	secretInput   textarea.Model

	// Decode inputs
	encodedInput  textarea.Model

	// Results
	encodeResult  string
	decodeResult  string
	errorMsg      string

	// Catalog reference for selecting carrier art
	selectedArtID string
	catalog       *ascii.Catalog

	// Dimensions
	width  int
	height int
}

// NewSteganographyModel creates a new steganography model.
func NewSteganographyModel() *SteganographyModel {
	carrier := textarea.New()
	carrier.Placeholder = "Paste carrier ASCII art here or select from gallery..."
	carrier.CharLimit = 10000
	carrier.SetHeight(8)
	carrier.SetWidth(60)

	secret := textarea.New()
	secret.Placeholder = "Enter your secret message..."
	secret.CharLimit = 1000
	secret.SetHeight(4)
	secret.SetWidth(60)

	encoded := textarea.New()
	encoded.Placeholder = "Paste encoded ASCII art here to decode..."
	encoded.CharLimit = 10000
	encoded.SetHeight(8)
	encoded.SetWidth(60)

	return &SteganographyModel{
		activePanel:    StegoPanelEncode,
		methods:        steganography.AllMethods(),
		selectedMethod: 0,
		carrierInput:   carrier,
		secretInput:    secret,
		encodedInput:   encoded,
	}
}

// SetCatalog sets the catalog reference for carrier art selection.
func (m *SteganographyModel) SetCatalog(catalog *ascii.Catalog) {
	m.catalog = catalog
}

// Init initializes the steganography model.
func (m *SteganographyModel) Init() tea.Cmd {
	return nil
}

// Update handles messages for the steganography model.
func (m *SteganographyModel) Update(msg tea.Msg) (*SteganographyModel, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

	case tea.KeyMsg:
		switch msg.String() {
		case "tab":
			// Switch between encode/decode panels
			if m.activePanel == StegoPanelEncode {
				m.activePanel = StegoPanelDecode
			} else {
				m.activePanel = StegoPanelEncode
			}

		case "m":
			// Cycle through methods
			m.selectedMethod++
			if m.selectedMethod >= len(m.methods) {
				m.selectedMethod = 0
			}
			m.errorMsg = ""

		case "enter":
			if m.activePanel == StegoPanelEncode {
				m.doEncode()
			} else {
				m.doDecode()
			}
		}
	}

	// Update textareas
	var cmd tea.Cmd
	m.carrierInput, cmd = m.carrierInput.Update(msg)
	cmds = append(cmds, cmd)

	m.secretInput, cmd = m.secretInput.Update(msg)
	cmds = append(cmds, cmd)

	m.encodedInput, cmd = m.encodedInput.Update(msg)
	cmds = append(cmds, cmd)

	return m, tea.Batch(cmds...)
}

// View renders the steganography interface.
func (m *SteganographyModel) View() string {
	header := SubtitleStyle.Render("Steganography — Hide Secret Messages in ASCII Art")
	header += "\n" + DimTextStyle.Render(
		fmt.Sprintf("Method: %s (press 'm' to change) | %s",
			m.methods[m.selectedMethod].Name(),
			m.methods[m.selectedMethod].Description(),
		))

	// Method selector
	var methodBtns []string
	for i, method := range m.methods {
		label := fmt.Sprintf(" %s ", method.Name())
		if i == m.selectedMethod {
			methodBtns = append(methodBtns, ActiveButtonStyle.Render(label))
		} else {
			methodBtns = append(methodBtns, ButtonStyle.Render(label))
		}
	}
	methodBar := lipgloss.JoinHorizontal(lipgloss.Left, methodBtns...)

	// Panel tabs
	encodeTab := TabStyle.Render(" Encode ")
	decodeTab := TabStyle.Render(" Decode ")
	if m.activePanel == StegoPanelEncode {
		encodeTab = ActiveTabStyle.Render(" Encode ")
	} else {
		decodeTab = ActiveTabStyle.Render(" Decode ")
	}
	panelTabs := lipgloss.JoinHorizontal(lipgloss.Center, encodeTab, " ", decodeTab)

	// Panel content
	var panelContent string
	if m.activePanel == StegoPanelEncode {
		panelContent = m.renderEncodePanel()
	} else {
		panelContent = m.renderDecodePanel()
	}

	// Error message
	var errSection string
	if m.errorMsg != "" {
		errSection = "\n" + ErrorStyle.Render("  "+m.errorMsg)
	}

	return lipgloss.JoinVertical(
		lipgloss.Left,
		header,
		"",
		methodBar,
		"",
		panelTabs,
		"",
		panelContent,
		errSection,
	)
}

// renderEncodePanel renders the encoding interface.
func (m *SteganographyModel) renderEncodePanel() string {
	title := SuccessStyle.Render("🔐 Encode — Hide a message")

	carrierLabel := DimTextStyle.Render("Carrier ASCII Art (the art that will contain the hidden message):")
	secretLabel := DimTextStyle.Render("Secret Message:")

	resultSection := ""
	if m.encodeResult != "" {
		resultSection = lipgloss.JoinVertical(lipgloss.Left,
			"",
			Divider(60),
			"",
			SuccessStyle.Render("✅ Encoded Art (copy this):"),
			lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(ColorGreen).
				Padding(1, 2).
				Width(62).
				Render(m.encodeResult),
		)
	}

	return lipgloss.JoinVertical(lipgloss.Left,
		title,
		"",
		carrierLabel,
		m.carrierInput.View(),
		"",
		secretLabel,
		m.secretInput.View(),
		"",
		DimTextStyle.Render("Press Enter to encode →"),
		resultSection,
	)
}

// renderDecodePanel renders the decoding interface.
func (m *SteganographyModel) renderDecodePanel() string {
	title := InfoStyle.Render("🔓 Decode — Extract a hidden message")

	encodedLabel := DimTextStyle.Render("Encoded ASCII Art (paste the art containing a hidden message):")

	resultSection := ""
	if m.decodeResult != "" {
		resultSection = lipgloss.JoinVertical(lipgloss.Left,
			"",
			Divider(60),
			"",
			SuccessStyle.Render("✅ Extracted Message:"),
			lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(ColorCyan).
				Padding(1, 2).
				Width(40).
				Render(m.decodeResult),
		)
	}

	return lipgloss.JoinVertical(lipgloss.Left,
		title,
		"",
		encodedLabel,
		m.encodedInput.View(),
		"",
		DimTextStyle.Render("Press Enter to decode →"),
		resultSection,
	)
}

// doEncode performs the encoding operation.
func (m *SteganographyModel) doEncode() {
	carrier := m.carrierInput.Value()
	secret := m.secretInput.Value()

	if carrier == "" || secret == "" {
		m.errorMsg = "Both carrier art and secret message are required"
		return
	}

	method := m.methods[m.selectedMethod]
	encoder := steganography.NewEncoder(method)

	result, err := encoder.Encode(carrier, secret)
	if err != nil {
		m.errorMsg = fmt.Sprintf("Encoding failed: %v", err)
		m.encodeResult = ""
		return
	}

	m.encodeResult = result
	m.errorMsg = ""
}

// doDecode performs the decoding operation.
func (m *SteganographyModel) doDecode() {
	encoded := m.encodedInput.Value()

	if encoded == "" {
		m.errorMsg = "Encoded ASCII art is required"
		return
	}

	method := m.methods[m.selectedMethod]
	decoder := steganography.NewDecoder(method)

	result, err := decoder.Decode(encoded)
	if err != nil {
		m.errorMsg = fmt.Sprintf("Decoding failed: %v", err)
		m.decodeResult = ""
		return
	}

	m.decodeResult = result
	m.errorMsg = ""
}

// Ensure views import
var _ = strings.TrimSpace
