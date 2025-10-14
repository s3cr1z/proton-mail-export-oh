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
	"net/mail"
	"strings"
	"time"

	"github.com/ProtonMail/go-proton-api"
	"golang.org/x/exp/slices"
)

// ExportFilters defines the filtering criteria for email export
type ExportFilters struct {
	// Email address filters (sender or recipient)
	Addresses []string
	
	// Domain filters (sender or recipient domains)
	Domains []string
	
	// Label IDs to filter by
	LabelIDs []string
	
	// Date range filters
	DateFrom *time.Time
	DateTo   *time.Time
}

// NewExportFilters creates a new ExportFilters instance
func NewExportFilters() *ExportFilters {
	return &ExportFilters{
		Addresses: make([]string, 0),
		Domains:   make([]string, 0),
		LabelIDs:  make([]string, 0),
	}
}

// HasFilters returns true if any filters are configured
func (f *ExportFilters) HasFilters() bool {
	return len(f.Addresses) > 0 || 
		   len(f.Domains) > 0 || 
		   len(f.LabelIDs) > 0 || 
		   f.DateFrom != nil || 
		   f.DateTo != nil
}

// GetAPIFilter returns a proton.MessageFilter for API-level filtering
// Only includes filters that are supported by the Proton Mail API
func (f *ExportFilters) GetAPIFilter() proton.MessageFilter {
	filter := proton.MessageFilter{
		Desc: true, // Always sort by descending order
	}
	
	// Use single label filter if only one label is specified
	// API doesn't support multiple label filtering
	if len(f.LabelIDs) == 1 {
		filter.LabelID = f.LabelIDs[0]
	}
	
	return filter
}

// ShouldIncludeMessage determines if a message should be included based on client-side filters
func (f *ExportFilters) ShouldIncludeMessage(meta proton.MessageMetadata) bool {
	// Check date range filter
	if !f.matchesDateRange(meta.Time) {
		return false
	}
	
	// Check address/domain filters (OR logic between address and domain filters)
	if !f.matchesAddressOrDomain(meta) {
		return false
	}
	
	// Check label filters (client-side for multiple labels)
	if !f.matchesLabels(meta.LabelIDs) {
		return false
	}
	
	return true
}

// matchesAddressOrDomain checks if the message matches either address or domain filters
func (f *ExportFilters) matchesAddressOrDomain(meta proton.MessageMetadata) bool {
	hasAddressFilters := len(f.Addresses) > 0
	hasDomainFilters := len(f.Domains) > 0
	
	// If no address or domain filters, include all
	if !hasAddressFilters && !hasDomainFilters {
		return true
	}
	
	// Check address filters
	if hasAddressFilters && f.matchesAddresses(meta) {
		return true
	}
	
	// Check domain filters
	if hasDomainFilters && f.matchesDomains(meta) {
		return true
	}
	
	return false
}

// matchesDateRange checks if the message time falls within the specified date range
func (f *ExportFilters) matchesDateRange(messageTime int64) bool {
	if f.DateFrom == nil && f.DateTo == nil {
		return true
	}
	
	msgTime := time.Unix(messageTime, 0)
	
	if f.DateFrom != nil && msgTime.Before(*f.DateFrom) {
		return false
	}
	
	if f.DateTo != nil && msgTime.After(*f.DateTo) {
		return false
	}
	
	return true
}

// matchesAddresses checks if the message involves any of the specified email addresses
func (f *ExportFilters) matchesAddresses(meta proton.MessageMetadata) bool {
	if len(f.Addresses) == 0 {
		return true
	}
	
	// Check sender
	if meta.Sender != nil && f.containsAddress(meta.Sender.Address) {
		return true
	}
	
	// Check recipients (To, CC, BCC)
	for _, addr := range meta.ToList {
		if f.containsAddress(addr.Address) {
			return true
		}
	}
	
	for _, addr := range meta.CCList {
		if f.containsAddress(addr.Address) {
			return true
		}
	}
	
	for _, addr := range meta.BCCList {
		if f.containsAddress(addr.Address) {
			return true
		}
	}
	
	return false
}

// matchesDomains checks if the message involves any of the specified domains
func (f *ExportFilters) matchesDomains(meta proton.MessageMetadata) bool {
	if len(f.Domains) == 0 {
		return true
	}
	
	// Check sender domain
	if meta.Sender != nil && f.containsDomain(meta.Sender.Address) {
		return true
	}
	
	// Check recipient domains (To, CC, BCC)
	for _, addr := range meta.ToList {
		if f.containsDomain(addr.Address) {
			return true
		}
	}
	
	for _, addr := range meta.CCList {
		if f.containsDomain(addr.Address) {
			return true
		}
	}
	
	for _, addr := range meta.BCCList {
		if f.containsDomain(addr.Address) {
			return true
		}
	}
	
	return false
}

// matchesLabels checks if the message has any of the specified labels
func (f *ExportFilters) matchesLabels(messageLabelIDs []string) bool {
	if len(f.LabelIDs) == 0 {
		return true
	}
	
	// Check if message has any of the specified labels
	for _, labelID := range f.LabelIDs {
		if slices.Contains(messageLabelIDs, labelID) {
			return true
		}
	}
	
	return false
}

// containsAddress checks if the given email address is in the filter list (case-insensitive)
func (f *ExportFilters) containsAddress(address string) bool {
	address = strings.ToLower(address)
	for _, filterAddr := range f.Addresses {
		if strings.ToLower(filterAddr) == address {
			return true
		}
	}
	return false
}

// containsDomain checks if the given email address domain is in the filter list (case-insensitive)
func (f *ExportFilters) containsDomain(address string) bool {
	if addr, err := mail.ParseAddress(address); err == nil {
		parts := strings.Split(addr.Address, "@")
		if len(parts) == 2 {
			domain := strings.ToLower(parts[1])
			for _, filterDomain := range f.Domains {
				if strings.ToLower(filterDomain) == domain {
					return true
				}
			}
		}
	}
	return false
}

// AddAddress adds an email address to the filter
func (f *ExportFilters) AddAddress(address string) {
	if address != "" {
		f.Addresses = append(f.Addresses, address)
	}
}

// AddDomain adds a domain to the filter
func (f *ExportFilters) AddDomain(domain string) {
	if domain != "" {
		f.Domains = append(f.Domains, domain)
	}
}

// AddLabelID adds a label ID to the filter
func (f *ExportFilters) AddLabelID(labelID string) {
	if labelID != "" {
		f.LabelIDs = append(f.LabelIDs, labelID)
	}
}

// SetDateRange sets the date range filter
func (f *ExportFilters) SetDateRange(from, to *time.Time) {
	f.DateFrom = from
	f.DateTo = to
}