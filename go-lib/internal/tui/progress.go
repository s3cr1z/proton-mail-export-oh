package tui

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/lipgloss"
)

// ProgressModel represents the export progress screen
type ProgressModel struct {
	progress     progress.Model
	currentStep  string
	totalEmails  int
	processedEmails int
	startTime    time.Time
	isComplete   bool
	hasError     bool
	errorMessage string
}

// NewProgressModel creates a new progress screen model
func NewProgressModel() ProgressModel {
	prog := progress.New(progress.WithDefaultGradient())
	prog.Width = 60
	
	return ProgressModel{
		progress:        prog,
		currentStep:     "Initializing...",
		totalEmails:     0,
		processedEmails: 0,
		startTime:       time.Now(),
		isComplete:      false,
		hasError:        false,
	}
}

// Update implements tea.Model
func (m ProgressModel) Update(msg tea.Msg) (ProgressModel, tea.Cmd) {
	var cmd tea.Cmd
	
	switch msg := msg.(type) {
	case ProgressUpdateMsg:
		m.currentStep = msg.Step
		m.totalEmails = msg.Total
		m.processedEmails = msg.Processed
		
		// Update progress
		if msg.Total > 0 {
			percent := float64(msg.Processed) / float64(msg.Total)
			cmd = m.progress.SetPercent(percent)
		}
		
		// Check if export is complete
		if msg.Processed >= msg.Total && msg.Total > 0 {
			return m, ChangeScreen(ScreenComplete)
		}
		
		return m, cmd
		
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		case "enter":
			if m.isComplete {
				return m, ChangeScreen(ScreenComplete)
			}
		case "esc":
			if !m.isComplete && !m.hasError {
				// TODO: Implement cancellation
				return m, nil
			}
			return m, ChangeScreen(ScreenExport)
		}

		
	case ProgressCompleteMsg:
		m.isComplete = true
		m.currentStep = "Export completed successfully!"
		return m, m.progress.SetPercent(1.0)
		
	case ProgressErrorMsg:
		m.hasError = true
		m.errorMessage = string(msg)
		m.currentStep = "Export failed"
		
	case progress.FrameMsg:
		progressModel, cmd := m.progress.Update(msg)
		m.progress = progressModel.(progress.Model)
		return m, cmd
	}
	
	// Start the export simulation if we just entered this screen
	if m.currentStep == "Initializing..." && m.totalEmails == 0 {
		return m, m.startExport()
	}
	
	return m, nil
}

// View implements tea.Model
func (m ProgressModel) View() string {
	var b strings.Builder
	
	// Title
	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#7D56F4")).
		Padding(1, 0)
	
	b.WriteString(titleStyle.Render("Exporting Emails"))
	b.WriteString("\n\n")
	
	// Current step
	stepStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#51CF66"))
	
	if m.hasError {
		stepStyle = stepStyle.Foreground(lipgloss.Color("#FF6B6B"))
	}
	
	b.WriteString(stepStyle.Render(m.currentStep))
	b.WriteString("\n\n")
	
	// Progress bar
	if !m.hasError {
		b.WriteString(m.progress.View())
		b.WriteString("\n\n")
	}
	
	// Statistics
	b.WriteString(m.renderStats())
	b.WriteString("\n\n")
	
	// Error message
	if m.hasError {
		errorStyle := lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FF6B6B")).
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#FF6B6B")).
			Padding(1, 2)
		
		b.WriteString(errorStyle.Render("Error: " + m.errorMessage))
		b.WriteString("\n\n")
	}
	
	// Action buttons
	if m.isComplete {
		continueStyle := lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#51CF66")).
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#51CF66")).
			Padding(0, 2)
		
		b.WriteString(continueStyle.Render("Press Enter to view results"))
	} else if m.hasError {
		retryStyle := lipgloss.NewStyle().
			Foreground(lipgloss.Color("#626262")).
			Italic(true)
		
		b.WriteString(retryStyle.Render("Press Esc to go back and try again"))
	} else {
		cancelStyle := lipgloss.NewStyle().
			Foreground(lipgloss.Color("#626262")).
			Italic(true)
		
		b.WriteString(cancelStyle.Render("Press Ctrl+C to cancel"))
	}
	
	return b.String()
}

// renderStats renders export statistics
func (m ProgressModel) renderStats() string {
	var b strings.Builder
	
	statsStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#626262")).
		Padding(1, 2)
	
	elapsed := time.Since(m.startTime)
	
	stats := []string{
		fmt.Sprintf("📧 Emails: %d / %d", m.processedEmails, m.totalEmails),
		fmt.Sprintf("⏱️  Elapsed: %s", elapsed.Round(time.Second)),
	}
	
	if m.processedEmails > 0 && !m.isComplete {
		remaining := m.totalEmails - m.processedEmails
		rate := float64(m.processedEmails) / elapsed.Seconds()
		if rate > 0 {
			eta := time.Duration(float64(remaining)/rate) * time.Second
			stats = append(stats, fmt.Sprintf("⏳ ETA: %s", eta.Round(time.Second)))
		}
	}
	
	b.WriteString(statsStyle.Render(strings.Join(stats, "\n")))
	
	return b.String()
}

// startExport simulates starting the export process
func (m ProgressModel) startExport() tea.Cmd {
	return tea.Batch(
		m.progress.Init(),
		func() tea.Msg {
			// Simulate discovering total emails
			return ProgressUpdateMsg{
				Step:      "Scanning emails...",
				Total:     100, // Simulated total
				Processed: 0,
			}
		},
	)
}

