# Proton Mail Export Tool - Advanced Export Functionality

## Overview

This repository contains the Proton Mail Export Tool, a cross-platform application that allows users to export their Proton Mail emails as EML files. The tool is built with a multi-layered architecture combining Go, C++, and CMake.

## Architecture

The project consists of three main components:

1. **Go Library** (`go-lib/`): Core export functionality implemented in Go
   - Handles Proton Mail API communication
   - Implements email download, decryption, and export logic
   - Provides CGO interface for C++ integration

2. **C++ Library** (`lib/`): C++ wrapper around the Go library
   - Provides C++ interface over the exported C functions from Go
   - Handles memory management and error handling

3. **CLI Application** (`cli/`): Command-line interface
   - Built with C++ using cxxopts for argument parsing
   - Provides interactive prompts and progress reporting
   - Supports both backup (export) and restore operations

## Advanced Export Functionality: Filtering and Selection Features

### Feature Request

This feature request proposes adding advanced export options to the proton-mail-export CLI tool. The goal is to allow users to export emails based on specific filters such as:

- **Address/Domain Filtering**: Export emails from/to specific email addresses or domains
- **Folder/Label Filtering**: Export emails from specific folders or with specific labels
- **Date Range Filtering**: Export emails within a specific date range

This will improve user control, efficiency, and usability—especially for those with large mailboxes or specialized export needs.

### Implementation Plan

#### 1. Go Library Extensions (`go-lib/internal/mail/`)

**New Filter Types:**
- `AddressFilter`: Filter by sender/recipient email addresses or domains
- `LabelFilter`: Filter by folder/label IDs
- `DateRangeFilter`: Filter by date range (from/to timestamps)

**Modified Components:**
- `export.go`: Add filter configuration to `ExportTask`
- `export_stage_metadata.go`: Implement filtering logic in metadata retrieval
- `export_backup.go`: Extend CGO interface to accept filter parameters

#### 2. C++ Library Extensions (`lib/include/`)

**New Structures:**
```cpp
struct ExportFilters {
    std::vector<std::string> addresses;
    std::vector<std::string> domains;
    std::vector<std::string> labelIds;
    std::optional<std::time_t> dateFrom;
    std::optional<std::time_t> dateTo;
};
```

**Modified Interface:**
- `etbackup.hpp`: Add filter parameters to backup creation
- Extend `Backup` class to accept filter configuration

#### 3. CLI Application Extensions (`cli/bin/`)

**New Command Line Arguments:**
- `--filter-address`: Filter by specific email addresses (comma-separated)
- `--filter-domain`: Filter by email domains (comma-separated)
- `--filter-label`: Filter by label names or IDs (comma-separated)
- `--date-from`: Start date for export (ISO 8601 format)
- `--date-to`: End date for export (ISO 8601 format)

**Modified Components:**
- `main.cpp`: Add new CLI arguments and validation
- `backup_task.cpp`: Pass filter parameters to backup creation

### Benefits

1. **Improved Efficiency**: Users can export only relevant emails, reducing export time and storage requirements
2. **Enhanced Usability**: Targeted exports for specific use cases (legal discovery, archival, migration)
3. **Better Resource Management**: Smaller, focused exports are easier to manage and process
4. **Flexible Workflows**: Support for various export scenarios and user needs

### Technical Considerations

1. **API Compatibility**: Leverage existing Proton Mail API filtering capabilities
2. **Performance**: Implement efficient filtering at the API level to minimize data transfer
3. **User Experience**: Provide clear error messages and validation for filter parameters
4. **Backward Compatibility**: Ensure existing functionality remains unchanged

### Current Status

The implementation is in progress, focusing on:
1. Understanding the existing codebase architecture
2. Identifying integration points for filter parameters
3. Designing the filter system to work across all layers (Go/C++/CLI)
4. Implementing the filtering logic while maintaining performance and reliability

This feature will significantly enhance the tool's capabilities for users with large mailboxes or specific export requirements.