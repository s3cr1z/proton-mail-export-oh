package tui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/lipgloss"
)

// FiltersModel represents the filters configuration screen
type FiltersModel struct {
	focused int
	
	// Filter inputs
	addressInput   textinput.Model
	folderInput    textinput.Model
	dateFromInput  textinput.Model
	dateToInput    textinput.Model
	
	// Filter options
	filterByAddress bool
	filterByFolder  bool
	filterByDate    bool
	
	inputs []textinput.Model
}

// NewFiltersModel creates a new filters screen model
func NewFiltersModel() FiltersModel {
	addressInput := textinput.New()
	addressInput.Placeholder = "e.g., user@domain.com or @domain.com"
	addressInput.Width = 50
	
	folderInput := textinput.New()
	folderInput.Placeholder = "e.g., Inbox, Sent, Custom Label"
	folderInput.Width = 50
	
	dateFromInput := textinput.New()
	dateFromInput.Placeholder = "YYYY-MM-DD (e.g., 2023-01-01)"
	dateFromInput.Width = 50
	
	dateToInput := textinput.New()
	dateToInput.Placeholder = "YYYY-MM-DD (e.g., 2023-12-31)"
	dateToInput.Width = 50
	
	inputs := []textinput.Model{addressInput, folderInput, dateFromInput, dateToInput}
	inputs[0].Focus()
	
	return FiltersModel{
		focused:        0,
		addressInput:   addressInput,
		folderInput:    folderInput,
		dateFromInput:  dateFromInput,
		dateToInput:    dateToInput,
		inputs:         inputs,
		filterByAddress: false,
		filterByFolder:  false,
		filterByDate:    false,
	}
}

// Update implements tea.Model
func (m FiltersModel) Update(msg tea.Msg) (FiltersModel, tea.Cmd) {
	var cmd tea.Cmd
	
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "tab", "shift+tab", "up", "down":
			// Cycle through inputs and checkboxes
			if msg.String() == "up" || msg.String() == "shift+tab" {
				m.focused--
				if m.focused < 0 {
					m.focused = 7 // Total items: 4 inputs + 3 checkboxes + continue button
				}
			} else {
				m.focused++
				if m.focused > 7 {
					m.focused = 0
				}
			}
			
			// Update input focus
			for i := range m.inputs {
				if i == m.focused {
					m.inputs[i].Focus()
				} else {
					m.inputs[i].Blur()
				}
			}
			
		case "space":
			// Toggle checkboxes
			switch m.focused {
			case 4: // Address filter checkbox
				m.filterByAddress = !m.filterByAddress
			case 5: // Folder filter checkbox
				m.filterByFolder = !m.filterByFolder
			case 6: // Date filter checkbox
				m.filterByDate = !m.filterByDate
			}
			
		case "enter":
			if m.focused == 7 { // Continue button
				return m, ChangeScreen(ScreenExport)
			}
			
		case "esc":
			return m, ChangeScreen(ScreenLogin)
		}
	}
	
	// Update the focused input
	if m.focused < 4 {
		m.inputs[m.focused], cmd = m.inputs[m.focused].Update(msg)
		
		// Update the individual input models
		m.addressInput = m.inputs[0]
		m.folderInput = m.inputs[1]
		m.dateFromInput = m.inputs[2]
		m.dateToInput = m.inputs[3]
	}
	
	return m, cmd
}

// View implements tea.Model
func (m FiltersModel) View() string {
	var b strings.Builder
	
	// Title
	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#7D56F4")).
		Padding(1, 0)
	
	b.WriteString(titleStyle.Render("Configure Export Filters"))
	b.WriteString("\n\n")
	
	// Description
	descStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#626262")).
		Italic(true)
	
	b.WriteString(descStyle.Render("Configure filters to export specific emails. Leave unchecked to export all emails."))
	b.WriteString("\n\n")
	
	// Address filter
	b.WriteString(m.renderFilterSection(
		"Filter by Address/Domain",
		"Export emails from/to specific addresses or domains",
		m.addressInput.View(),
		m.filterByAddress,
		m.focused == 0 || m.focused == 4,
	))
	b.WriteString("\n")
	
	// Folder filter
	b.WriteString(m.renderFilterSection(
		"Filter by Folder/Label",
		"Export emails from specific folders or labels",
		m.folderInput.View(),
		m.filterByFolder,
		m.focused == 1 || m.focused == 5,
	))
	b.WriteString("\n")
	
	// Date filter
	b.WriteString(m.renderDateFilterSection())
	b.WriteString("\n")
	
	// Continue button
	continueButtonStyle := lipgloss.NewStyle().
		Padding(0, 2).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#7D56F4"))
	
	if m.focused == 7 {
		continueButtonStyle = continueButtonStyle.
			Bold(true).
			Background(lipgloss.Color("#7D56F4")).
			Foreground(lipgloss.Color("#FAFAFA"))
	}
	
	b.WriteString(continueButtonStyle.Render("Continue to Export Options"))
	b.WriteString("\n\n")
	
	// Help text
	helpStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#626262")).
		Italic(true)
	
	b.WriteString(helpStyle.Render("Tab to navigate • Space to toggle filters • Enter to continue • Esc to go back"))
	
	return b.String()
}

// renderFilterSection renders a filter section with checkbox and input
func (m FiltersModel) renderFilterSection(title, description, input string, enabled, focused bool) string {
	var b strings.Builder
	
	// Section title
	titleStyle := lipgloss.NewStyle().Bold(true)
	if focused {
		titleStyle = titleStyle.Foreground(lipgloss.Color("#7D56F4"))
	}
	
	// Checkbox
	checkbox := "☐"
	if enabled {
		checkbox = "☑"
	}
	
	b.WriteString(titleStyle.Render(checkbox + " " + title))
	b.WriteString("\n")
	
	// Description
	descStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#626262")).
		Italic(true).
		Padding(0, 2)
	
	b.WriteString(descStyle.Render(description))
	b.WriteString("\n")
	
	// Input (only show if enabled)
	if enabled {
		inputStyle := lipgloss.NewStyle().Padding(0, 2)
		b.WriteString(inputStyle.Render(input))
	}
	
	return b.String()
}

// renderDateFilterSection renders the date filter section
func (m FiltersModel) renderDateFilterSection() string {
	var b strings.Builder
	
	// Section title
	titleStyle := lipgloss.NewStyle().Bold(true)
	if m.focused == 2 || m.focused == 3 || m.focused == 6 {
		titleStyle = titleStyle.Foreground(lipgloss.Color("#7D56F4"))
	}
	
	// Checkbox
	checkbox := "☐"
	if m.filterByDate {
		checkbox = "☑"
	}
	
	b.WriteString(titleStyle.Render(checkbox + " Filter by Date Range"))
	b.WriteString("\n")
	
	// Description
	descStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#626262")).
		Italic(true).
		Padding(0, 2)
	
	b.WriteString(descStyle.Render("Export emails within a specific date range"))
	b.WriteString("\n")
	
	// Date inputs (only show if enabled)
	if m.filterByDate {
		inputStyle := lipgloss.NewStyle().Padding(0, 2)
		
		b.WriteString(inputStyle.Render("From: " + m.dateFromInput.View()))
		b.WriteString("\n")
		b.WriteString(inputStyle.Render("To:   " + m.dateToInput.View()))
	}
	
	return b.String()
}