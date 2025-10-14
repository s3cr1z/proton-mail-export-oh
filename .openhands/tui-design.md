# Proton Mail Export TUI Design

## Architecture Overview

### Current State
- C++ CLI frontend (cli/bin/main.cpp) with cxxopts
- Go backend library (go-lib/) with export pipeline
- CGO interface bridging C++ and Go

### New Architecture
- **Go TUI Frontend**: Using Bubble Tea (Charm.sh) for modern terminal interface
- **Go Backend Library**: Keep existing export pipeline (enhanced)
- **Direct Integration**: No CGO needed, pure Go architecture

## User Flow Design

### 1. Welcome Screen
```
┌─────────────────────────────────────────────────────────────┐
│                    Proton Mail Export Tool                  │
│                                                             │
│  A modern tool for exporting your Proton Mail data         │
│                                                             │
│  ► Start Export                                             │
│    Settings                                                 │
│    Help                                                     │
│    Exit                                                     │
│                                                             │
│  Use ↑/↓ to navigate, Enter to select, q to quit          │
└─────────────────────────────────────────────────────────────┘
```

### 2. Authentication Screen
```
┌─────────────────────────────────────────────────────────────┐
│                      Authentication                         │
│                                                             │
│  Email: [user@proton.me                    ]               │
│  Password: [••••••••••••••••••••••••••••••]               │
│  2FA Code: [123456]                                        │
│                                                             │
│  ► Login                                                    │
│    Back                                                     │
│                                                             │
│  Tab to navigate fields, Enter to submit                   │
└─────────────────────────────────────────────────────────────┘
```

### 3. Export Configuration Screen
```
┌─────────────────────────────────────────────────────────────┐
│                    Export Configuration                     │
│                                                             │
│  Output Directory: [/home/user/exports     ] [Browse]      │
│  Export Format:    [● EML Files  ○ PDF Files]             │
│                                                             │
│  ┌─── Filters ─────────────────────────────────────────┐   │
│  │ ○ Export All Emails                                 │   │
│  │ ● Apply Filters:                                    │   │
│  │   □ By Address/Domain                               │   │
│  │   □ By Date Range                                   │   │
│  │   □ By Labels/Folders                               │   │
│  └─────────────────────────────────────────────────────┘   │
│                                                             │
│  ► Configure Filters                                        │
│    Start Export                                             │
│    Back                                                     │
└─────────────────────────────────────────────────────────────┘
```

### 4. Filter Configuration Screen
```
┌─────────────────────────────────────────────────────────────┐
│                     Filter Configuration                    │
│                                                             │
│  ┌─── Address/Domain Filters ─────────────────────────┐    │
│  │ Addresses: [john@example.com, jane@company.org]    │    │
│  │ Domains:   [company.org, partner.com]              │    │
│  └─────────────────────────────────────────────────────┘    │
│                                                             │
│  ┌─── Date Range Filter ──────────────────────────────┐    │
│  │ From: [2024-01-01] To: [2024-12-31]                │    │
│  └─────────────────────────────────────────────────────┘    │
│                                                             │
│  ┌─── Label Filters ──────────────────────────────────┐    │
│  │ Available Labels:    Selected Labels:              │    │
│  │ □ Inbox             ☑ Important                    │    │
│  │ □ Sent              ☑ Work                         │    │
│  │ □ Drafts            □ Personal                     │    │
│  │ □ Archive           □ Projects                     │    │
│  └─────────────────────────────────────────────────────┘    │
│                                                             │
│  ► Apply Filters                                            │
│    Clear All                                                │
│    Back                                                     │
└─────────────────────────────────────────────────────────────┘
```

### 5. Export Progress Screen
```
┌─────────────────────────────────────────────────────────────┐
│                      Export Progress                        │
│                                                             │
│  Status: Downloading messages...                            │
│                                                             │
│  Overall Progress:                                          │
│  ████████████████████████████████████████████████ 75%      │
│  (1,500 / 2,000 messages)                                  │
│                                                             │
│  Current Stage: Metadata Collection                        │
│  ██████████████████████████████████████████████████ 100%   │
│                                                             │
│  Next Stage: Content Download                              │
│  ████████████████████████████████████████████████ 75%      │
│                                                             │
│  Speed: 45 messages/sec                                     │
│  ETA: 2 minutes remaining                                   │
│                                                             │
│  Press 'p' to pause, 'q' to cancel                        │
└─────────────────────────────────────────────────────────────┘
```

### 6. Export Complete Screen
```
┌─────────────────────────────────────────────────────────────┐
│                     Export Complete!                        │
│                                                             │
│  ✓ Successfully exported 1,500 messages                    │
│  ✓ Export saved to: /home/user/exports/proton-export-2024  │
│  ✓ Total size: 2.3 GB                                      │
│                                                             │
│  Export Summary:                                            │
│  • Format: EML Files                                        │
│  • Filters Applied: Address, Date Range                     │
│  • Duration: 5 minutes 23 seconds                          │
│                                                             │
│  ► Open Export Folder                                       │
│    Export Again                                             │
│    Exit                                                     │
│                                                             │
│  Press any key to continue                                  │
└─────────────────────────────────────────────────────────────┘
```

## Technical Components

### 1. TUI Framework (Bubble Tea)
- **Main Application**: Root Bubble Tea model
- **Screen Models**: Separate models for each screen
- **Navigation**: State machine for screen transitions
- **Input Handling**: Keyboard shortcuts and form inputs

### 2. Visual Components (Lip Gloss)
- **Styling**: Consistent color scheme and typography
- **Layout**: Responsive boxes and panels
- **Progress Bars**: Visual progress indicators
- **Forms**: Styled input fields and buttons

### 3. Interactive Components (Bubbles)
- **Text Inputs**: Email, password, directory paths
- **Lists**: Label selection, file browsing
- **Progress**: Real-time export progress
- **Spinners**: Loading indicators

### 4. Export Formats
- **EML**: Current format (enhanced)
- **PDF**: New format with proper email rendering

### 5. Enhanced Filtering
- **Visual Selection**: Checkbox-based filter selection
- **Real-time Preview**: Show estimated message count
- **Filter Validation**: Input validation and error handling

## Key Features

### Accessibility
- Screen reader compatible
- High contrast mode support
- Keyboard-only navigation
- Clear focus indicators

### User Experience
- Intuitive navigation flow
- Clear visual feedback
- Progress transparency
- Error handling with helpful messages

### Performance
- Async operations with progress tracking
- Cancellable operations
- Memory-efficient processing
- Real-time status updates

## Implementation Strategy

1. **Create TUI Application Structure**
2. **Implement Screen Models**
3. **Add PDF Export Support**
4. **Enhance Filtering System**
5. **Add Progress Tracking**
6. **Test and Polish**