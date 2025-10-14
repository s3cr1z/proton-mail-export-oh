package tui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/lipgloss"
)

// LoginModel represents the login screen
type LoginModel struct {
	usernameInput textinput.Model
	passwordInput textinput.Model
	focused       int // 0 = username, 1 = password, 2 = login button
	loginStatus   string
	isLoggingIn   bool
	backend       *BackendService
}

// NewLoginModel creates a new login screen model
func NewLoginModel() LoginModel {
	return NewLoginModelWithBackend(nil)
}

// NewLoginModelWithBackend creates a new login screen model with backend service
func NewLoginModelWithBackend(backend *BackendService) LoginModel {
	usernameInput := textinput.New()
	usernameInput.Placeholder = "Enter your Proton Mail username"
	usernameInput.Focus()
	usernameInput.CharLimit = 100
	usernameInput.Width = 50
	
	passwordInput := textinput.New()
	passwordInput.Placeholder = "Enter your password"
	passwordInput.EchoMode = textinput.EchoPassword
	passwordInput.EchoCharacter = '•'
	passwordInput.CharLimit = 100
	passwordInput.Width = 50
	
	return LoginModel{
		usernameInput: usernameInput,
		passwordInput: passwordInput,
		focused:       0,
		loginStatus:   "",
		isLoggingIn:   false,
		backend:       backend,
	}
}

// Update implements tea.Model
func (m LoginModel) Update(msg tea.Msg) (LoginModel, tea.Cmd) {
	var cmd tea.Cmd
	
	switch msg := msg.(type) {
	case LoginSuccessMsg:
		m.isLoggingIn = false
		m.loginStatus = "Login successful!"
		return m, ChangeScreen(ScreenFilters)
		
	case LoginErrorMsg:
		m.isLoggingIn = false
		m.loginStatus = string(msg)
		return m, nil
		
	case tea.KeyMsg:
		switch msg.String() {
		case "tab", "shift+tab", "up", "down":
			// Cycle through inputs
			if msg.String() == "up" || msg.String() == "shift+tab" {
				m.focused--
				if m.focused < 0 {
					m.focused = 2
				}
			} else {
				m.focused++
				if m.focused > 2 {
					m.focused = 0
				}
			}
			
			// Update focus
			if m.focused == 0 {
				m.usernameInput.Focus()
				m.passwordInput.Blur()
			} else if m.focused == 1 {
				m.usernameInput.Blur()
				m.passwordInput.Focus()
			} else {
				m.usernameInput.Blur()
				m.passwordInput.Blur()
			}
			
		case "enter":
			if m.focused == 2 || (m.usernameInput.Value() != "" && m.passwordInput.Value() != "") {
				// Attempt login
				m.isLoggingIn = true
				m.loginStatus = "Logging in..."
				if m.backend != nil {
					creds := LoginCredentials{
						Username: m.usernameInput.Value(),
						Password: m.passwordInput.Value(),
					}
					return m, m.backend.Login(creds)
				}
				return m, m.attemptLogin()
			}
			
		case "esc":
			return m, ChangeScreen(ScreenWelcome)
		}
	}
	
	// Update the focused input
	if m.focused == 0 {
		m.usernameInput, cmd = m.usernameInput.Update(msg)
	} else if m.focused == 1 {
		m.passwordInput, cmd = m.passwordInput.Update(msg)
	}
	
	return m, cmd
}

// View implements tea.Model
func (m LoginModel) View() string {
	var b strings.Builder
	
	// Title
	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#7D56F4")).
		Padding(1, 0)
	
	b.WriteString(titleStyle.Render("Login to Proton Mail"))
	b.WriteString("\n\n")
	
	// Username input
	b.WriteString("Username:\n")
	b.WriteString(m.usernameInput.View())
	b.WriteString("\n\n")
	
	// Password input
	b.WriteString("Password:\n")
	b.WriteString(m.passwordInput.View())
	b.WriteString("\n\n")
	
	// Login button
	loginButtonStyle := lipgloss.NewStyle().
		Padding(0, 2).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#7D56F4"))
	
	if m.focused == 2 {
		loginButtonStyle = loginButtonStyle.
			Bold(true).
			Background(lipgloss.Color("#7D56F4")).
			Foreground(lipgloss.Color("#FAFAFA"))
	}
	
	loginText := "Login"
	if m.isLoggingIn {
		loginText = "Logging in..."
	}
	
	b.WriteString(loginButtonStyle.Render(loginText))
	b.WriteString("\n\n")
	
	// Status message
	if m.loginStatus != "" {
		statusStyle := lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FF6B6B"))
		if strings.Contains(m.loginStatus, "successful") {
			statusStyle = statusStyle.Foreground(lipgloss.Color("#51CF66"))
		}
		b.WriteString(statusStyle.Render(m.loginStatus))
		b.WriteString("\n")
	}
	
	// Help text
	helpStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#626262")).
		Italic(true)
	
	b.WriteString(helpStyle.Render("Tab to navigate • Enter to login • Esc to go back"))
	
	return b.String()
}

// attemptLogin simulates a login attempt
func (m LoginModel) attemptLogin() tea.Cmd {
	return func() tea.Msg {
		// TODO: Implement actual login logic
		// For now, simulate success if both fields are filled
		if m.usernameInput.Value() != "" && m.passwordInput.Value() != "" {
			return LoginSuccessMsg{}
		}
		return LoginErrorMsg("Please fill in both username and password")
	}
}

