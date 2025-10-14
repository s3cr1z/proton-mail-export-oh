package tui

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// CompleteModel represents the export completion screen
type CompleteModel struct {
	focused int
	
	// Export results
	totalEmails     int
	exportedEmails  int
	skippedEmails   int
	exportPath      string
	exportFormat    string
	duration        time.Duration
	fileSize        string
	
	// UI options
	options []string
}

// NewCompleteModel creates a new completion screen model
func NewCompleteModel() CompleteModel {
	return CompleteModel{
		focused: 0,
		options: []string{
			"Open Export Directory",
			"Start New Export",
			"Exit",
		},
		// Default values (will be updated with actual results)
		totalEmails:    100,
		exportedEmails: 95,
		skippedEmails:  5,
		exportPath:     "./proton-mail-export",
		exportFormat:   "EML",
		duration:       2 * time.Minute + 30 * time.Second,
		fileSize:       "45.2 MB",
	}
}

// Update implements tea.Model
func (m CompleteModel) Update(msg tea.Msg) (CompleteModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "up", "k":
			if m.focused > 0 {
				m.focused--
			}
		case "down", "j":
			if m.focused < len(m.options)-1 {
				m.focused++
			}
		case "enter", " ":
			switch m.focused {
			case 0: // Open Export Directory
				return m, m.openDirectory()
			case 1: // Start New Export
				return m, ChangeScreen(ScreenWelcome)
			case 2: // Exit
				return m, tea.Quit
			}
		case "esc":
			return m, ChangeScreen(ScreenProgress)
		}
	}
	
	return m, nil
}

// View implements tea.Model
func (m CompleteModel) View() string {
	var b strings.Builder
	
	// Success header
	headerStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#51CF66")).
		Padding(1, 0)
	
	b.WriteString(headerStyle.Render("✅ Export Completed Successfully!"))
	b.WriteString("\n\n")
	
	// Export summary
	b.WriteString(m.renderSummary())
	b.WriteString("\n\n")
	
	// Export statistics
	b.WriteString(m.renderStatistics())
	b.WriteString("\n\n")
	
	// Action options
	b.WriteString(m.renderOptions())
	b.WriteString("\n\n")
	
	// Help text
	helpStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#626262")).
		Italic(true)
	
	b.WriteString(helpStyle.Render("Use arrow keys to navigate • Enter to select • Esc to go back"))
	
	return b.String()
}

// renderSummary renders the export summary
func (m CompleteModel) renderSummary() string {
	summaryStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#51CF66")).
		Padding(1, 2).
		Width(60)
	
	summary := strings.Join([]string{
		fmt.Sprintf("📁 Export Location: %s", m.exportPath),
		fmt.Sprintf("📄 Format: %s", m.exportFormat),
		fmt.Sprintf("📧 Emails Exported: %d", m.exportedEmails),
		fmt.Sprintf("📊 File Size: %s", m.fileSize),
		fmt.Sprintf("⏱️  Duration: %s", m.duration.Round(time.Second)),
	}, "\n")
	
	return summaryStyle.Render("Export Summary:\n\n" + summary)
}

// renderStatistics renders detailed statistics
func (m CompleteModel) renderStatistics() string {
	var b strings.Builder
	
	statsStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#626262")).
		Padding(1, 2).
		Width(60)
	
	// Calculate success rate
	successRate := float64(m.exportedEmails) / float64(m.totalEmails) * 100
	
	stats := []string{
		fmt.Sprintf("Total Emails Found: %d", m.totalEmails),
		fmt.Sprintf("Successfully Exported: %d", m.exportedEmails),
		fmt.Sprintf("Skipped/Failed: %d", m.skippedEmails),
		fmt.Sprintf("Success Rate: %.1f%%", successRate),
	}
	
	// Add performance metrics
	if m.duration.Seconds() > 0 {
		rate := float64(m.exportedEmails) / m.duration.Seconds()
		stats = append(stats, fmt.Sprintf("Export Rate: %.1f emails/sec", rate))
	}
	
	b.WriteString(statsStyle.Render("Statistics:\n\n" + strings.Join(stats, "\n")))
	
	return b.String()
}

// renderOptions renders the action options
func (m CompleteModel) renderOptions() string {
	var b strings.Builder
	
	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#7D56F4"))
	
	b.WriteString(titleStyle.Render("What would you like to do next?"))
	b.WriteString("\n\n")
	
	for i, option := range m.options {
		cursor := " "
		if i == m.focused {
			cursor = ">"
		}
		
		optionStyle := lipgloss.NewStyle().Padding(0, 1)
		if i == m.focused {
			optionStyle = optionStyle.
				Bold(true).
				Foreground(lipgloss.Color("#7D56F4"))
		}
		
		// Add icons to options
		icon := ""
		switch i {
		case 0:
			icon = "📂 "
		case 1:
			icon = "🔄 "
		case 2:
			icon = "🚪 "
		}
		
		b.WriteString(optionStyle.Render(cursor + " " + icon + option))
		b.WriteString("\n")
	}
	
	return b.String()
}

// openDirectory simulates opening the export directory
func (m CompleteModel) openDirectory() tea.Cmd {
	return func() tea.Msg {
		// TODO: Implement actual directory opening logic
		// This would typically use the system's default file manager
		return nil
	}
}