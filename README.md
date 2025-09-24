# Iridium EXIF Cleaner

Remove EXIF metadata from your photos to protect your privacy. Simple drag-and-drop interface with both GUI and command-line options.

![Iridium EXIF Cleaner Screenshot](misc/screenshot.png)

## Why Remove EXIF Data?

EXIF metadata can contain sensitive information like:
- GPS coordinates (where the photo was taken)
- Camera model and settings
- Date and time stamps
- Software used to edit the photo
- Copyright and artist information

## Quick Start

### GUI Application (Recommended)
1. Build the app: `make gui`
2. Run: `open "build/Iridium EXIF Cleaner.app"`
3. Drag and drop your photos
4. Watch them get cleaned automatically!

### Command Line
```bash
# Build CLI
make cli

# Clean a photo
./build/iridium-exif-cleaner-cli photo.jpg

# See what would be removed (dry run)
./build/iridium-exif-cleaner-cli photo.jpg -dry

# Show help
./build/iridium-exif-cleaner-cli --help
```

## Features

- **Drag & Drop**: Simply drop photos onto the app
- **Real-time Processing**: See files being cleaned as you drop them
- **Privacy First**: All processing happens locally on your computer
- **Multiple Formats**: Supports JPEG (.jpg, .jpeg) and PNG (.png)
- **Dry Run Mode**: Preview what will be removed before cleaning
- **Cross-Platform**: Works on Windows, macOS, and Linux

## Installation

### Download Signed Builds (Recommended)

For most users, we recommend downloading pre-built, code-signed versions from:
**https://www.iridium-works.com/en/tools/exif-cleaner**

These signed builds:
- Install and run without security warnings
- Are notarized for macOS and signed for Windows
- Don't require development tools or compilation

### Build from Source

If you prefer to build locally or need to modify the code:

#### Prerequisites
- Go 1.23.2+ 
- Fyne toolkit (for GUI builds)

#### Build Commands
```bash
# Install dependencies
make deps

# Build GUI app
make gui

# Build command-line tool
make cli
```

**Note**: Locally built applications won't be code-signed, which means:
- macOS may show security warnings when first running the app
- Windows Defender might flag unsigned executables
- For distribution, you'll need to set up code signing yourself

For details on macOS code signing and notarization, see our blog post: http://www.iridium-works.com/en/blog-post/making-macos-app-bundles-signing-notarizing

## Usage Examples

### GUI Application
The GUI shows a clean interface where you can:
- Drop multiple files at once
- See processing status for each file
- View how many EXIF fields were removed
- Files are processed automatically in the background

### Command Line Examples
```bash
# Basic cleaning
./build/iridium-exif-cleaner-cli vacation-photo.jpg

# Check what would be removed first
./build/iridium-exif-cleaner-cli family-photo.jpg -dry

# Process multiple files
for file in *.jpg; do ./build/iridium-exif-cleaner-cli "$file"; done
```

## Privacy & Security

- **No Network Access**: All processing happens locally
- **No Data Collection**: No telemetry or analytics
- **Open Source**: Full source code available for inspection
- **Secure**: Original files are safely backed up during processing

## Supported Formats

- **JPEG** (.jpg, .jpeg) - Full EXIF removal
- **PNG** (.png) - Metadata cleaning

## Build Options

```bash
make deps        # Install dependencies
make gui         # Build GUI app
make cli         # Build command-line tool
```

## Technical Details

For developers and technical users, see [CLAUDE.md](CLAUDE.md) for:
- Architecture overview
- Build system details
- Development workflow
- Code organization