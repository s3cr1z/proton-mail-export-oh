package tui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/lipgloss"
)

// ExportModel represents the export options screen
type ExportModel struct {
	focused int
	
	// Export options
	exportFormat   int // 0 = EML, 1 = PDF
	exportPath     textinput.Model
	includeAttachments bool
	
	// UI state
	pathInput textinput.Model
	backend   *BackendService
	filters   *FiltersModel // Current filters from previous screen
}

// NewExportModel creates a new export options screen model
func NewExportModel() ExportModel {
	return NewExportModelWithBackend(nil)
}

// NewExportModelWithBackend creates a new export options screen model with backend service
func NewExportModelWithBackend(backend *BackendService) ExportModel {
	pathInput := textinput.New()
	pathInput.Placeholder = "/path/to/export/directory"
	pathInput.SetValue("./proton-mail-export")
	pathInput.Width = 60
	pathInput.Focus()
	
	return ExportModel{
		focused:            0,
		exportFormat:       0, // Default to EML
		pathInput:          pathInput,
		includeAttachments: true,
		backend:           backend,
		filters:           nil,
	}
}

// Update implements tea.Model
func (m ExportModel) Update(msg tea.Msg) (ExportModel, tea.Cmd) {
	var cmd tea.Cmd
	
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "tab", "shift+tab", "up", "down":
			// Cycle through options
			if msg.String() == "up" || msg.String() == "shift+tab" {
				m.focused--
				if m.focused < 0 {
					m.focused = 4 // Total items: path input, format options, attachments checkbox, start button
				}
			} else {
				m.focused++
				if m.focused > 4 {
					m.focused = 0
				}
			}
			
			// Update input focus
			if m.focused == 0 {
				m.pathInput.Focus()
			} else {
				m.pathInput.Blur()
			}
			
		case "space":
			switch m.focused {
			case 1: // EML format
				m.exportFormat = 0
			case 2: // PDF format
				m.exportFormat = 1
			case 3: // Include attachments
				m.includeAttachments = !m.includeAttachments
			}
			
		case "enter":
			if m.focused == 4 { // Start export button
				return m, ChangeScreen(ScreenProgress)
			}
			
		case "esc":
			return m, ChangeScreen(ScreenFilters)
		}
	}
	
	// Update path input
	if m.focused == 0 {
		m.pathInput, cmd = m.pathInput.Update(msg)
	}
	
	return m, cmd
}

// View implements tea.Model
func (m ExportModel) View() string {
	var b strings.Builder
	
	// Title
	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#7D56F4")).
		Padding(1, 0)
	
	b.WriteString(titleStyle.Render("Export Options"))
	b.WriteString("\n\n")
	
	// Export path
	b.WriteString(m.renderPathSection())
	b.WriteString("\n\n")
	
	// Export format
	b.WriteString(m.renderFormatSection())
	b.WriteString("\n\n")
	
	// Additional options
	b.WriteString(m.renderOptionsSection())
	b.WriteString("\n\n")
	
	// Export summary
	b.WriteString(m.renderSummary())
	b.WriteString("\n\n")
	
	// Start export button
	startButtonStyle := lipgloss.NewStyle().
		Padding(1, 3).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#51CF66"))
	
	if m.focused == 4 {
		startButtonStyle = startButtonStyle.
			Bold(true).
			Background(lipgloss.Color("#51CF66")).
			Foreground(lipgloss.Color("#FAFAFA"))
	}
	
	b.WriteString(startButtonStyle.Render("🚀 Start Export"))
	b.WriteString("\n\n")
	
	// Help text
	helpStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#626262")).
		Italic(true)
	
	b.WriteString(helpStyle.Render("Tab to navigate • Space to select • Enter to start • Esc to go back"))
	
	return b.String()
}

// renderPathSection renders the export path section
func (m ExportModel) renderPathSection() string {
	var b strings.Builder
	
	labelStyle := lipgloss.NewStyle().Bold(true)
	if m.focused == 0 {
		labelStyle = labelStyle.Foreground(lipgloss.Color("#7D56F4"))
	}
	
	b.WriteString(labelStyle.Render("Export Directory:"))
	b.WriteString("\n")
	b.WriteString(m.pathInput.View())
	
	return b.String()
}

// renderFormatSection renders the export format selection
func (m ExportModel) renderFormatSection() string {
	var b strings.Builder
	
	labelStyle := lipgloss.NewStyle().Bold(true)
	b.WriteString(labelStyle.Render("Export Format:"))
	b.WriteString("\n\n")
	
	// EML option
	emlStyle := lipgloss.NewStyle().Padding(0, 2)
	if m.focused == 1 {
		emlStyle = emlStyle.Foreground(lipgloss.Color("#7D56F4"))
	}
	
	emlRadio := "○"
	if m.exportFormat == 0 {
		emlRadio = "●"
	}
	
	b.WriteString(emlStyle.Render(emlRadio + " EML Format"))
	b.WriteString("\n")
	
	emlDescStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#626262")).
		Italic(true).
		Padding(0, 4)
	
	b.WriteString(emlDescStyle.Render("Standard email format, compatible with most email clients"))
	b.WriteString("\n\n")
	
	// PDF option
	pdfStyle := lipgloss.NewStyle().Padding(0, 2)
	if m.focused == 2 {
		pdfStyle = pdfStyle.Foreground(lipgloss.Color("#7D56F4"))
	}
	
	pdfRadio := "○"
	if m.exportFormat == 1 {
		pdfRadio = "●"
	}
	
	b.WriteString(pdfStyle.Render(pdfRadio + " PDF Format"))
	b.WriteString("\n")
	
	pdfDescStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#626262")).
		Italic(true).
		Padding(0, 4)
	
	b.WriteString(pdfDescStyle.Render("Portable document format, ideal for archiving and sharing"))
	
	return b.String()
}

// renderOptionsSection renders additional export options
func (m ExportModel) renderOptionsSection() string {
	var b strings.Builder
	
	labelStyle := lipgloss.NewStyle().Bold(true)
	b.WriteString(labelStyle.Render("Additional Options:"))
	b.WriteString("\n\n")
	
	// Include attachments option
	attachStyle := lipgloss.NewStyle().Padding(0, 2)
	if m.focused == 3 {
		attachStyle = attachStyle.Foreground(lipgloss.Color("#7D56F4"))
	}
	
	attachCheckbox := "☐"
	if m.includeAttachments {
		attachCheckbox = "☑"
	}
	
	b.WriteString(attachStyle.Render(attachCheckbox + " Include Attachments"))
	b.WriteString("\n")
	
	attachDescStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#626262")).
		Italic(true).
		Padding(0, 4)
	
	b.WriteString(attachDescStyle.Render("Export email attachments along with messages"))
	
	return b.String()
}

// renderSummary renders a summary of the export configuration
func (m ExportModel) renderSummary() string {
	var b strings.Builder
	
	summaryStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#626262")).
		Padding(1, 2).
		Foreground(lipgloss.Color("#626262"))
	
	format := "EML"
	if m.exportFormat == 1 {
		format = "PDF"
	}
	
	attachments := "No"
	if m.includeAttachments {
		attachments = "Yes"
	}
	
	summaryParts := []string{
		"📁 Export Path: " + m.pathInput.Value(),
		"📄 Format: " + format,
		"📎 Include Attachments: " + attachments,
	}
	
	// Add filter information if available
	if m.filters != nil {
		filterSummary := m.getFilterSummary()
		if filterSummary != "" {
			summaryParts = append(summaryParts, "🔍 Filters: " + filterSummary)
		} else {
			summaryParts = append(summaryParts, "🔍 Filters: None (export all emails)")
		}
	}
	
	summary := strings.Join(summaryParts, "\n")
	
	b.WriteString(summaryStyle.Render("Export Summary:\n\n" + summary))
	
	return b.String()
}

// SetFilters sets the current filters for display in the summary
func (m *ExportModel) SetFilters(filters *FiltersModel) {
	m.filters = filters
}

// getFilterSummary returns a summary of active filters
func (m ExportModel) getFilterSummary() string {
	if m.filters == nil {
		return ""
	}
	
	var parts []string
	
	// Address/Domain filter
	if m.filters.filterByAddress && strings.TrimSpace(m.filters.addressInput.Value()) != "" {
		addressValue := strings.TrimSpace(m.filters.addressInput.Value())
		if strings.HasPrefix(addressValue, "@") {
			parts = append(parts, "Domain: "+addressValue)
		} else if strings.Contains(addressValue, "@") {
			parts = append(parts, "Address: "+addressValue)
		} else {
			parts = append(parts, "Domain: "+addressValue)
		}
	}
	
	// Folder/Label filter
	if m.filters.filterByFolder && strings.TrimSpace(m.filters.folderInput.Value()) != "" {
		parts = append(parts, "Folder: "+strings.TrimSpace(m.filters.folderInput.Value()))
	}
	
	// Date filter
	if m.filters.filterByDate {
		dateFrom := strings.TrimSpace(m.filters.dateFromInput.Value())
		dateTo := strings.TrimSpace(m.filters.dateToInput.Value())
		
		if dateFrom != "" || dateTo != "" {
			dateRange := ""
			if dateFrom != "" {
				dateRange += dateFrom
			} else {
				dateRange += "beginning"
			}
			dateRange += " to "
			if dateTo != "" {
				dateRange += dateTo
			} else {
				dateRange += "end"
			}
			parts = append(parts, "Date: "+dateRange)
		}
	}
	
	if len(parts) == 0 {
		return ""
	}
	
	return strings.Join(parts, ", ")
}