# Proton Mail Export

A powerful tool that allows you to export your Proton Mail emails in multiple formats including EML, MBOX, and PDF. Features both a modern Terminal User Interface (TUI) and traditional command-line interface with advanced filtering options.

## Features

- **Multiple Export Formats**: EML, MBOX, and PDF support
- **Modern TUI Interface**: Intuitive terminal user interface with keyboard navigation
- **Advanced Filtering**: Filter by sender/recipient, folders/labels, and date ranges
- **Real-time Progress**: Live progress updates during export operations
- **Cross-platform**: Works on Windows, Linux, and macOS

## Installation

### Prerequisites

- **C++ 17 compatible compiler**
  - Linux/macOS: GCC or Clang
  - Windows: MSVC 2022 (Visual Studio 2022)
- **CMake** >= 3.23
- **Go** >= 1.24
- **Git** (for cloning and submodules)

### Step 1: Clone the Repository

```bash
git clone https://github.com/thematr1xx/proton-mail-export.git
cd proton-mail-export
```

### Step 2: Initialize Submodules

```bash
git submodule update --init --recursive
```

### Step 3: Build the Application

#### Linux/macOS

Using the build script (requires Ninja):
```bash
./build.sh
```

Or manually with CMake:
```bash
export BUILD_DIR=cmake-build-release
cmake -S. -B $BUILD_DIR -G "Unix Makefiles"
cmake --build $BUILD_DIR --config Release
```

#### Windows

Open Command Prompt or PowerShell as Administrator and run:
```cmd
set BUILD_DIR=cmake-build-release
cmake -S. -B %BUILD_DIR% -G "Visual Studio 17 2022" -DVCPKG_TARGET_TRIPLET=x64-windows-static
cmake --build %BUILD_DIR% --config Release
```

**Note:** An active internet connection is required in order to download a standalone MinGW compiler needed to compile the CGO module.

## Usage

### TUI Mode (Recommended)

Launch the modern terminal interface:
```bash
# From build directory
./cmake-build-release/go-lib/bin/tui

# Or run directly with Go
cd go-lib && go run cmd/tui/main.go
```

The TUI provides a guided workflow:
1. **Welcome** - Introduction and navigation help
2. **Login** - Authenticate with your Proton Mail account
3. **Filters** - Configure export filters (optional)
4. **Export** - Choose format and destination
5. **Progress** - Real-time export progress
6. **Complete** - Export summary and results

### CLI Mode (Legacy)

For automated scripts or advanced users:
```bash
# Basic export
./cmake-build-release/cli/proton-mail-export --username your@protonmail.com --output ./exports/

# With filtering
./cmake-build-release/cli/proton-mail-export --username your@protonmail.com --output ./exports/ --format pdf --date-from 2024-01-01
```

## Project Structure

- [`go-lib/`](go-lib/): CGO shared library implementation and TUI application
- [`lib/`](lib/): C++ shared library over the exported C interface from [`go-lib/`](go-lib/)
- [`cli/`](cli/): Traditional CLI application
- [`build.sh`](build.sh): Automated build script for Linux/macOS

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Test thoroughly
5. Submit a pull request

## License

See the [LICENSE](LICENSE) file for details.
