package tui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// WelcomeModel represents the welcome screen
type WelcomeModel struct {
	selected int
	options  []string
}

// NewWelcomeModel creates a new welcome screen model
func NewWelcomeModel() WelcomeModel {
	return WelcomeModel{
		selected: 0,
		options: []string{
			"Start Export",
			"Help",
			"Exit",
		},
	}
}

// Update implements tea.Model
func (m WelcomeModel) Update(msg tea.Msg) (WelcomeModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "up", "k":
			if m.selected > 0 {
				m.selected--
			}
		case "down", "j":
			if m.selected < len(m.options)-1 {
				m.selected++
			}
		case "enter", " ":
			switch m.selected {
			case 0: // Start Export
				return m, ChangeScreen(ScreenLogin)
			case 1: // Help
				// TODO: Show help screen
				return m, nil
			case 2: // Exit
				return m, tea.Quit
			}
		}
	}
	return m, nil
}

// View implements tea.Model
func (m WelcomeModel) View() string {
	var b strings.Builder
	
	// Welcome message
	welcomeStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#7D56F4")).
		Padding(2, 0)
	
	b.WriteString(welcomeStyle.Render("Welcome to Proton Mail Export Tool"))
	b.WriteString("\n\n")
	
	// Description
	descStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#626262")).
		Padding(0, 2)
	
	desc := `Export your Proton Mail messages with advanced filtering options.
Choose from multiple export formats including EML and PDF.
Navigate with arrow keys and press Enter to select.`
	
	b.WriteString(descStyle.Render(desc))
	b.WriteString("\n\n")
	
	// Menu options
	for i, option := range m.options {
		cursor := " "
		if i == m.selected {
			cursor = ">"
		}
		
		optionStyle := lipgloss.NewStyle().Padding(0, 1)
		if i == m.selected {
			optionStyle = optionStyle.
				Bold(true).
				Foreground(lipgloss.Color("#7D56F4"))
		}
		
		b.WriteString(optionStyle.Render(cursor + " " + option))
		b.WriteString("\n")
	}
	
	return b.String()
}