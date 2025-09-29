# Iridium EXIF Cleaner

Remove EXIF, XMP, and IPTC metadata from your photos to protect your privacy. Simple drag-and-drop interface with both GUI and command-line options.

![Iridium EXIF Cleaner Screenshot](misc/screenshot.png)

## Why Remove Metadata?

Photo metadata can contain sensitive information like:
- **EXIF**: GPS coordinates, camera model/settings, date/time stamps
- **XMP**: Creator information, editing software, document IDs, keywords
- **IPTC**: Copyright, byline, caption, location details, contact information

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

- **Comprehensive Metadata Removal**: Removes EXIF, XMP, and IPTC metadata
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
- View how many metadata fields were removed (EXIF, XMP, IPTC)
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

## Troubleshooting

### Log Files

The GUI application creates detailed logs for troubleshooting:
- **Location**: `~/.config/iridium-exif-cleaner/debug.log`
- **Contents**: File processing activities, errors, and debug information
- **Note**: CLI version outputs directly to terminal (no log file)

Check the log file if you encounter issues with file processing or unexpected behavior.

## Supported Formats & Metadata Types

### JPEG Files (.jpg, .jpeg)
- **EXIF**: Complete removal of camera data, GPS, timestamps, etc.
- **XMP**: Removal of Adobe/creator metadata, keywords, document IDs
- **IPTC**: Removal of copyright, captions, location data, contact info

### PNG Files (.png)
- **EXIF**: Complete removal of embedded EXIF data
- **XMP/IPTC**: Not supported (JPEG-only formats)

## Known Limitations

- **Format Support**: Only JPEG and PNG files are supported
- **XMP/IPTC**: Only available for JPEG files (not PNG, TIFF, or other formats)
- **RAW Files**: Not supported (Canon CR2, Nikon NEF, Sony ARW, etc.)
- **Other Formats**: HEIC, WebP, TIFF, and other image formats are not supported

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

### Testing

Developers can run the end-to-end test script to verify functionality:

```bash
# Run comprehensive metadata test
./test_metadata.sh
```

This script:
- Tests all metadata types (EXIF, XMP, IPTC) on a sample JPEG
- Verifies before/after cleaning results
- Checks file integrity and size reduction
- Requires `all_three.original.jpg` test file with all metadata types

Of course, the double-check can be faulty so i'd recommend triple-checking against some other tool for specific data you need removed. A simple issue for "xyz file didn't work" with what didn't get cleaned properly is greatly appreciated.

I would include images in the repo for automated testing, but i'm not sure about the legal implications. Tip: Stock images often are full of accreditation metadata.
