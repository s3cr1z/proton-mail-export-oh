package tui

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/ProtonMail/export-tool/internal/mail"
	"github.com/ProtonMail/export-tool/internal/session"
	tea "github.com/charmbracelet/bubbletea"
)

// Message types for TUI communication
type LoginSuccessMsg struct{}
type LoginErrorMsg string
type ProgressUpdateMsg struct {
	Step      string
	Total     int
	Processed int
}
type ProgressCompleteMsg struct{}
type ProgressErrorMsg string

// BackendService handles the integration between TUI and backend
type BackendService struct {
	session *session.Session
	ctx     context.Context
	progressChan chan ProgressUpdateMsg
}

// NewBackendService creates a new backend service
func NewBackendService() *BackendService {
	return &BackendService{
		ctx: context.Background(),
		progressChan: make(chan ProgressUpdateMsg, 100),
	}
}

// LoginCredentials represents login information
type LoginCredentials struct {
	Username string
	Password string
}

// ExportConfig represents the export configuration from TUI
type ExportConfig struct {
	ExportPath         string
	Format             mail.ExportFormat
	IncludeAttachments bool
	Filters            *mail.ExportFilters
}

// Login attempts to authenticate with Proton Mail
func (b *BackendService) Login(creds LoginCredentials) tea.Cmd {
	return func() tea.Msg {
		// TODO: Implement actual login logic
		// This would involve creating a session with the Proton API
		
		// For now, simulate login
		time.Sleep(1 * time.Second) // Simulate network delay
		
		if creds.Username == "" || creds.Password == "" {
			return LoginErrorMsg("Username and password are required")
		}
		
		// Simulate successful login
		return LoginSuccessMsg{}
	}
}

// StartExport begins the export process with the given configuration
func (b *BackendService) StartExport(config ExportConfig) tea.Cmd {
	return func() tea.Msg {
		// Create export task
		exportTask := mail.NewExportTaskWithFilters(
			b.ctx,
			config.ExportPath,
			b.session,
			config.Filters,
			config.Format,
		)
		
		// Start export in background
		go b.runExport(exportTask)
		
		return ProgressUpdateMsg{
			Step:      "Starting export...",
			Total:     0,
			Processed: 0,
		}
	}
}

// runExport runs the export process and sends progress updates
func (b *BackendService) runExport(exportTask *mail.ExportTask) {
	// TODO: Implement actual export with progress reporting
	// This would involve:
	// 1. Setting up progress reporters
	// 2. Running the export task
	// 3. Sending progress updates via tea.Cmd
	
	// For now, simulate export progress
	total := 100
	for i := 0; i <= total; i++ {
		time.Sleep(50 * time.Millisecond) // Simulate work
		
		step := "Exporting emails..."
		if i == 0 {
			step = "Scanning emails..."
		} else if i == total {
			step = "Finalizing export..."
		}
		
		// Send progress update through channel
		select {
		case b.progressChan <- ProgressUpdateMsg{Step: step, Total: total, Processed: i}:
		default:
			// Channel is full, skip this update
		}
	}
}

// ParseFiltersFromTUI converts TUI filter inputs to backend filters
func ParseFiltersFromTUI(filtersModel FiltersModel) *mail.ExportFilters {
	filters := mail.NewExportFilters()
	
	// Parse address/domain filters
	if filtersModel.filterByAddress && filtersModel.addressInput.Value() != "" {
		addressInput := strings.TrimSpace(filtersModel.addressInput.Value())
		if addressInput != "" {
			// Check if it's a domain filter (starts with @)
			if strings.HasPrefix(addressInput, "@") {
				domain := strings.TrimPrefix(addressInput, "@")
				filters.AddDomain(domain)
			} else {
				// Check if it contains @ (full email) or is a domain
				if strings.Contains(addressInput, "@") {
					filters.AddAddress(addressInput)
				} else {
					// Treat as domain
					filters.AddDomain(addressInput)
				}
			}
		}
	}
	
	// Parse folder/label filters
	if filtersModel.filterByFolder && filtersModel.folderInput.Value() != "" {
		folderInput := strings.TrimSpace(filtersModel.folderInput.Value())
		if folderInput != "" {
			// TODO: Convert folder names to label IDs
			// This would require querying the API for available labels
			// For now, treat as label ID directly
			filters.AddLabelID(folderInput)
		}
	}
	
	// Parse date filters
	if filtersModel.filterByDate {
		dateFrom := parseDateInput(filtersModel.dateFromInput.Value())
		dateTo := parseDateInput(filtersModel.dateToInput.Value())
		
		if dateFrom != nil || dateTo != nil {
			filters.SetDateRange(dateFrom, dateTo)
		}
	}
	
	return filters
}

// parseDateInput parses a date string in YYYY-MM-DD format
func parseDateInput(dateStr string) *time.Time {
	dateStr = strings.TrimSpace(dateStr)
	if dateStr == "" {
		return nil
	}
	
	// Try parsing YYYY-MM-DD format
	if t, err := time.Parse("2006-01-02", dateStr); err == nil {
		return &t
	}
	
	// Try parsing other common formats
	formats := []string{
		"2006-01-02 15:04:05",
		"2006/01/02",
		"01/02/2006",
		"02-01-2006",
	}
	
	for _, format := range formats {
		if t, err := time.Parse(format, dateStr); err == nil {
			return &t
		}
	}
	
	return nil
}

// GetProgressChannel returns the progress update channel
func (b *BackendService) GetProgressChannel() <-chan ProgressUpdateMsg {
	return b.progressChan
}

// ConvertExportFormat converts TUI export format to backend format
func ConvertExportFormat(tuiFormat int) mail.ExportFormat {
	switch tuiFormat {
	case 0:
		return mail.FormatEML
	case 1:
		return mail.FormatPDF
	default:
		return mail.FormatEML
	}
}

// GetExportSummary creates a summary of the export configuration
func GetExportSummary(config ExportConfig) string {
	var parts []string
	
	// Format
	formatStr := "EML"
	if config.Format == mail.FormatPDF {
		formatStr = "PDF"
	}
	parts = append(parts, fmt.Sprintf("Format: %s", formatStr))
	
	// Path
	parts = append(parts, fmt.Sprintf("Path: %s", config.ExportPath))
	
	// Attachments
	attachStr := "No"
	if config.IncludeAttachments {
		attachStr = "Yes"
	}
	parts = append(parts, fmt.Sprintf("Include Attachments: %s", attachStr))
	
	// Filters
	if config.Filters.HasFilters() {
		filterParts := []string{}
		
		if len(config.Filters.Addresses) > 0 {
			filterParts = append(filterParts, fmt.Sprintf("Addresses: %s", strings.Join(config.Filters.Addresses, ", ")))
		}
		
		if len(config.Filters.Domains) > 0 {
			filterParts = append(filterParts, fmt.Sprintf("Domains: %s", strings.Join(config.Filters.Domains, ", ")))
		}
		
		if len(config.Filters.LabelIDs) > 0 {
			filterParts = append(filterParts, fmt.Sprintf("Labels: %s", strings.Join(config.Filters.LabelIDs, ", ")))
		}
		
		if config.Filters.DateFrom != nil || config.Filters.DateTo != nil {
			dateRange := "Date Range: "
			if config.Filters.DateFrom != nil {
				dateRange += config.Filters.DateFrom.Format("2006-01-02")
			} else {
				dateRange += "beginning"
			}
			dateRange += " to "
			if config.Filters.DateTo != nil {
				dateRange += config.Filters.DateTo.Format("2006-01-02")
			} else {
				dateRange += "end"
			}
			filterParts = append(filterParts, dateRange)
		}
		
		if len(filterParts) > 0 {
			parts = append(parts, "Filters: "+strings.Join(filterParts, "; "))
		}
	} else {
		parts = append(parts, "Filters: None (export all emails)")
	}
	
	return strings.Join(parts, "\n")
}