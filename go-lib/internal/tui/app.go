package tui

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"time"
)

// Screen represents different screens in the TUI
type Screen int

const (
	ScreenWelcome Screen = iota
	ScreenLogin
	ScreenFilters
	ScreenExport
	ScreenProgress
	ScreenComplete
)

// App represents the main TUI application
type App struct {
	currentScreen Screen
	width         int
	height        int
	
	// Backend service
	backend *BackendService
	
	// Shared state
	currentFilters FiltersModel
	
	// Screen models
	welcomeModel  WelcomeModel
	loginModel    LoginModel
	filtersModel  FiltersModel
	exportModel   ExportModel
	progressModel ProgressModel
	completeModel CompleteModel
}

// NewApp creates a new TUI application
func NewApp() *App {
	backend := NewBackendService()
	
	return &App{
		currentScreen: ScreenWelcome,
		backend:       backend,
		welcomeModel:  NewWelcomeModel(),
		loginModel:    NewLoginModelWithBackend(backend),
		filtersModel:  NewFiltersModel(),
		exportModel:   NewExportModelWithBackend(backend),
		progressModel: NewProgressModel(),
		completeModel: NewCompleteModel(),
	}
}

// Init implements tea.Model
func (a *App) Init() tea.Cmd {
	return nil
}

// Update implements tea.Model
func (a *App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		a.width = msg.Width
		a.height = msg.Height
		return a, nil
		
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return a, tea.Quit
		}
		
	case ScreenChangeMsg:
		a.currentScreen = msg.Screen
		
		// Handle screen transitions with data passing
		switch msg.Screen {
		case ScreenExport:
			// Pass filters from filters screen to export screen
			a.currentFilters = a.filtersModel
			a.exportModel.SetFilters(&a.currentFilters)
		case ScreenProgress:
			// Start export with current configuration
			if a.backend != nil {
				config := ExportConfig{
					ExportPath:         a.exportModel.pathInput.Value(),
					Format:             ConvertExportFormat(a.exportModel.exportFormat),
					IncludeAttachments: a.exportModel.includeAttachments,
					Filters:            ParseFiltersFromTUI(a.currentFilters),
				}
				// Start export and begin listening for progress
				return a, tea.Batch(
					a.backend.StartExport(config),
					a.ListenForProgress(),
				)
			}
		}
		
		return a, nil
	}
	
	// Delegate to current screen
	var cmd tea.Cmd
	switch a.currentScreen {
	case ScreenWelcome:
		a.welcomeModel, cmd = a.welcomeModel.Update(msg)
	case ScreenLogin:
		a.loginModel, cmd = a.loginModel.Update(msg)
	case ScreenFilters:
		a.filtersModel, cmd = a.filtersModel.Update(msg)
	case ScreenExport:
		a.exportModel, cmd = a.exportModel.Update(msg)
	case ScreenProgress:
		a.progressModel, cmd = a.progressModel.Update(msg)
	case ScreenComplete:
		a.completeModel, cmd = a.completeModel.Update(msg)
	}
	
	// Handle progress updates at the app level
	if _, ok := msg.(ProgressUpdateMsg); ok && a.currentScreen == ScreenProgress {
		// Continue listening for more progress updates
		cmd = tea.Batch(cmd, a.ListenForProgress())
	}
	
	return a, cmd
}

// View implements tea.Model
func (a *App) View() string {
	// Header
	header := a.renderHeader()
	
	// Current screen content
	var content string
	switch a.currentScreen {
	case ScreenWelcome:
		content = a.welcomeModel.View()
	case ScreenLogin:
		content = a.loginModel.View()
	case ScreenFilters:
		content = a.filtersModel.View()
	case ScreenExport:
		content = a.exportModel.View()
	case ScreenProgress:
		content = a.progressModel.View()
	case ScreenComplete:
		content = a.completeModel.View()
	}
	
	// Footer
	footer := a.renderFooter()
	
	return lipgloss.JoinVertical(lipgloss.Left, header, content, footer)
}

// renderHeader renders the application header
func (a *App) renderHeader() string {
	title := "Proton Mail Export Tool"
	
	headerStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#FAFAFA")).
		Background(lipgloss.Color("#7D56F4")).
		Padding(0, 1).
		Width(a.width)
	
	return headerStyle.Render(title)
}

// renderFooter renders the application footer
func (a *App) renderFooter() string {
	help := "Press 'q' or Ctrl+C to quit"
	
	footerStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#626262")).
		Padding(1, 1).
		Width(a.width)
	
	return footerStyle.Render(help)
}

// ScreenChangeMsg is sent when changing screens
type ScreenChangeMsg struct {
	Screen Screen
}

// ChangeScreen creates a command to change screens
func ChangeScreen(screen Screen) tea.Cmd {
	return func() tea.Msg {
		return ScreenChangeMsg{Screen: screen}
	}
}

// ListenForProgress creates a command to listen for progress updates
func (a *App) ListenForProgress() tea.Cmd {
	return func() tea.Msg {
		if a.backend == nil {
			return nil
		}
		
		select {
		case progress := <-a.backend.GetProgressChannel():
			return progress
		case <-time.After(100 * time.Millisecond):
			// Timeout to prevent blocking
			return nil
		}
	}
}