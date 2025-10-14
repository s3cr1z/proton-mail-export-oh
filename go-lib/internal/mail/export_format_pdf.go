// Copyright (c) 2023 Proton AG
//
// This file is part of Proton Export Tool.
//
// Proton Mail Bridge is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// Proton Mail Bridge is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU General Public License for more details.
//
// You should have received a copy of the GNU General Public License
// along with Proton Export Tool.  If not, see <https://www.gnu.org/licenses/>.

package mail

import (
	"fmt"
	"html"
	"net/mail"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/ProtonMail/go-proton-api"
	"github.com/jung-kurt/gofpdf/v2"
)

// ExportFormat represents the export format type
type ExportFormat int

const (
	FormatEML ExportFormat = iota
	FormatPDF
)

// PDFExporter handles PDF export functionality
type PDFExporter struct {
	pdf      *gofpdf.Fpdf
	pageNum  int
	fontSize float64
}

// NewPDFExporter creates a new PDF exporter
func NewPDFExporter() *PDFExporter {
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.SetMargins(20, 20, 20)
	pdf.SetAutoPageBreak(true, 20)
	
	return &PDFExporter{
		pdf:      pdf,
		pageNum:  0,
		fontSize: 10,
	}
}

// AddMessage adds an email message to the PDF
func (p *PDFExporter) AddMessage(msg proton.Message, content string) error {
	p.pdf.AddPage()
	p.pageNum++
	
	// Set font
	p.pdf.SetFont("Arial", "", p.fontSize)
	
	// Add header
	p.addHeader(msg)
	
	// Add message content
	p.addContent(content)
	
	// Add separator
	p.pdf.Ln(10)
	p.pdf.SetDrawColor(200, 200, 200)
	p.pdf.Line(20, p.pdf.GetY(), 190, p.pdf.GetY())
	p.pdf.Ln(5)
	
	return nil
}

// addHeader adds the email header information
func (p *PDFExporter) addHeader(msg proton.Message) {
	// Title
	p.pdf.SetFont("Arial", "B", 12)
	p.pdf.CellFormat(0, 8, "Email Message", "", 1, "C", false, 0, "")
	p.pdf.Ln(5)
	
	// Header fields
	p.pdf.SetFont("Arial", "B", p.fontSize)
	
	// Subject
	p.pdf.CellFormat(30, 6, "Subject:", "", 0, "L", false, 0, "")
	p.pdf.SetFont("Arial", "", p.fontSize)
	p.pdf.CellFormat(0, 6, p.truncateText(msg.Subject, 80), "", 1, "L", false, 0, "")
	
	// From
	p.pdf.SetFont("Arial", "B", p.fontSize)
	p.pdf.CellFormat(30, 6, "From:", "", 0, "L", false, 0, "")
	p.pdf.SetFont("Arial", "", p.fontSize)
	fromText := p.formatAddress(msg.Sender)
	p.pdf.CellFormat(0, 6, p.truncateText(fromText, 80), "", 1, "L", false, 0, "")
	
	// To
	if len(msg.ToList) > 0 {
		p.pdf.SetFont("Arial", "B", p.fontSize)
		p.pdf.CellFormat(30, 6, "To:", "", 0, "L", false, 0, "")
		p.pdf.SetFont("Arial", "", p.fontSize)
		toText := p.formatMailAddressList(msg.ToList)
		p.pdf.CellFormat(0, 6, p.truncateText(toText, 80), "", 1, "L", false, 0, "")
	}
	
	// CC
	if len(msg.CCList) > 0 {
		p.pdf.SetFont("Arial", "B", p.fontSize)
		p.pdf.CellFormat(30, 6, "CC:", "", 0, "L", false, 0, "")
		p.pdf.SetFont("Arial", "", p.fontSize)
		ccText := p.formatMailAddressList(msg.CCList)
		p.pdf.CellFormat(0, 6, p.truncateText(ccText, 80), "", 1, "L", false, 0, "")
	}
	
	// Date
	p.pdf.SetFont("Arial", "B", p.fontSize)
	p.pdf.CellFormat(30, 6, "Date:", "", 0, "L", false, 0, "")
	p.pdf.SetFont("Arial", "", p.fontSize)
	dateStr := time.Unix(msg.Time, 0).Format("2006-01-02 15:04:05")
	p.pdf.CellFormat(0, 6, dateStr, "", 1, "L", false, 0, "")
	
	p.pdf.Ln(5)
}

// addContent adds the email content
func (p *PDFExporter) addContent(content string) {
	p.pdf.SetFont("Arial", "B", p.fontSize)
	p.pdf.CellFormat(0, 6, "Content:", "", 1, "L", false, 0, "")
	p.pdf.Ln(2)
	
	p.pdf.SetFont("Arial", "", p.fontSize-1)
	
	// Clean and format content
	cleanContent := p.cleanContent(content)
	
	// Split content into lines and add to PDF
	lines := strings.Split(cleanContent, "\n")
	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			p.pdf.Ln(3)
			continue
		}
		
		// Wrap long lines
		wrappedLines := p.wrapText(line, 90)
		for _, wrappedLine := range wrappedLines {
			p.pdf.CellFormat(0, 5, wrappedLine, "", 1, "L", false, 0, "")
		}
	}
}

// formatAddressList formats a list of proton email addresses
func (p *PDFExporter) formatAddressList(addresses []proton.Address) string {
	var result []string
	for _, addr := range addresses {
		if addr.DisplayName != "" {
			result = append(result, fmt.Sprintf("%s <%s>", addr.DisplayName, addr.Email))
		} else {
			result = append(result, addr.Email)
		}
	}
	return strings.Join(result, ", ")
}

// formatAddress formats a single mail.Address
func (p *PDFExporter) formatAddress(addr *mail.Address) string {
	if addr == nil {
		return ""
	}
	if addr.Name != "" {
		return fmt.Sprintf("%s <%s>", addr.Name, addr.Address)
	}
	return addr.Address
}

// formatMailAddressList formats a list of mail.Address
func (p *PDFExporter) formatMailAddressList(addresses []*mail.Address) string {
	var result []string
	for _, addr := range addresses {
		if addr.Name != "" {
			result = append(result, fmt.Sprintf("%s <%s>", addr.Name, addr.Address))
		} else {
			result = append(result, addr.Address)
		}
	}
	return strings.Join(result, ", ")
}

// cleanContent removes HTML tags and cleans up the content
func (p *PDFExporter) cleanContent(content string) string {
	// Remove HTML tags
	re := regexp.MustCompile(`<[^>]*>`)
	cleaned := re.ReplaceAllString(content, "")
	
	// Decode HTML entities
	cleaned = html.UnescapeString(cleaned)
	
	// Remove excessive whitespace
	re = regexp.MustCompile(`\s+`)
	cleaned = re.ReplaceAllString(cleaned, " ")
	
	// Remove excessive newlines
	re = regexp.MustCompile(`\n\s*\n\s*\n`)
	cleaned = re.ReplaceAllString(cleaned, "\n\n")
	
	return strings.TrimSpace(cleaned)
}

// truncateText truncates text to a maximum length
func (p *PDFExporter) truncateText(text string, maxLen int) string {
	if len(text) <= maxLen {
		return text
	}
	return text[:maxLen-3] + "..."
}

// wrapText wraps text to fit within the specified character width
func (p *PDFExporter) wrapText(text string, width int) []string {
	if len(text) <= width {
		return []string{text}
	}
	
	var lines []string
	words := strings.Fields(text)
	currentLine := ""
	
	for _, word := range words {
		if len(currentLine)+len(word)+1 <= width {
			if currentLine == "" {
				currentLine = word
			} else {
				currentLine += " " + word
			}
		} else {
			if currentLine != "" {
				lines = append(lines, currentLine)
			}
			currentLine = word
		}
	}
	
	if currentLine != "" {
		lines = append(lines, currentLine)
	}
	
	return lines
}

// SaveToFile saves the PDF to a file
func (p *PDFExporter) SaveToFile(filename string) error {
	return p.pdf.OutputFileAndClose(filename)
}

// GetPDFPath returns the PDF file path for a given message
func GetPDFPath(outputDir string, msg proton.Message) string {
	// Create a safe filename from subject and timestamp
	subject := msg.Subject
	if subject == "" {
		subject = "No Subject"
	}
	
	// Clean subject for filename
	re := regexp.MustCompile(`[^\w\s-]`)
	cleanSubject := re.ReplaceAllString(subject, "")
	cleanSubject = strings.TrimSpace(cleanSubject)
	if len(cleanSubject) > 50 {
		cleanSubject = cleanSubject[:50]
	}
	
	timestamp := time.Unix(msg.Time, 0).Format("20060102_150405")
	filename := fmt.Sprintf("%s_%s.pdf", timestamp, cleanSubject)
	
	return filepath.Join(outputDir, filename)
}