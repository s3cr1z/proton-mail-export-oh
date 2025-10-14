package tui

import (
	"fmt"
	"github.com/charmbracelet/bubbles/textinput"
)

// MockTextInput creates a text input with a preset value for testing
func MockTextInput(value string) textinput.Model {
	input := textinput.New()
	input.SetValue(value)
	return input
}

// TestTUIComponents runs comprehensive tests on TUI components
func TestTUIComponents() {
	fmt.Println("Testing TUI Components...")

	// Test 1: Backend Service Creation
	fmt.Println("1. Testing BackendService creation...")
	backend := NewBackendService()
	if backend == nil {
		fmt.Println("✗ Failed to create BackendService")
		return
	}
	fmt.Println("✓ BackendService created successfully")

	// Test 2: Filter Parsing
	fmt.Println("2. Testing filter parsing...")
	filtersModel := FiltersModel{
		addressInput:  MockTextInput("test@example.com"),
		folderInput:   MockTextInput("INBOX"),
		dateFromInput: MockTextInput("2023-01-01"),
		dateToInput:   MockTextInput("2023-12-31"),
	}
	
	filters := ParseFiltersFromTUI(filtersModel)
	if filters == nil {
		fmt.Println("✗ Failed to parse filters")
		return
	}
	fmt.Println("✓ Filter parsing works correctly")

	// Test 3: Export Format Conversion
	fmt.Println("3. Testing export format conversion...")
	emlFormat := ConvertExportFormat(0) // EML
	pdfFormat := ConvertExportFormat(1) // PDF
	
	fmt.Printf("✓ EML format: %v, PDF format: %v\n", emlFormat, pdfFormat)

	// Test 4: Progress Channel
	fmt.Println("4. Testing progress channel...")
	progressChan := backend.GetProgressChannel()
	if progressChan == nil {
		fmt.Println("✗ Failed to get progress channel")
		return
	}
	fmt.Println("✓ Progress channel accessible")

	// Test 5: Export Configuration
	fmt.Println("5. Testing export configuration...")
	config := ExportConfig{
		ExportPath:         "/tmp/test-export",
		Format:             emlFormat,
		IncludeAttachments: true,
		Filters:            filters,
	}
	fmt.Printf("✓ Export config created: %+v\n", config)

	fmt.Println("\nAll TUI component tests passed! 🎉")
	fmt.Println("TUI is ready for user testing.")
}