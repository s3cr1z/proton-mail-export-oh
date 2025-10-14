package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/ProtonMail/export-tool/internal/tui"
)

func main() {
	// Create the main TUI application
	app := tui.NewApp()
	
	// Start the Bubble Tea program
	p := tea.NewProgram(app, tea.WithAltScreen())
	
	if _, err := p.Run(); err != nil {
		fmt.Printf("Error running TUI: %v\n", err)
		os.Exit(1)
	}
}