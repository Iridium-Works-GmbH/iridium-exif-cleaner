# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Common Commands

### Build Commands
- `make deps` - Install/update Go dependencies
- `make gui` - Build GUI app as native macOS .app bundle using Fyne
- `make cli` - Build CLI binary only

### Development Workflow
- Primary target: `make gui` creates `build/Iridium EXIF Cleaner.app`
- Test GUI: `open "build/Iridium EXIF Cleaner.app"`
- CLI testing: `./build/iridium-exif-cleaner-cli photo.jpg -dry`

### Dependencies
- Requires Go 1.23.2+ and Fyne toolkit
- Run `make deps` to ensure dependencies are current
- Fyne packaging requires `fyne` command to be installed

## Architecture

### Core Structure
- **cmd/gui** - GUI application entry point using Fyne
- **cmd/cli** - CLI application with argument parsing
- **pkg/app** - Application lifecycle and Fyne app initialization
- **pkg/exif** - EXIF processing core (detection, analysis, cleaning)
- **pkg/xmp** - XMP metadata processing (JPEG only via go-jpeg-image-structure)
- **pkg/iptc** - IPTC metadata processing (JPEG only via go-jpeg-image-structure)
- **pkg/state** - Application state and file processing queue management
- **pkg/storage** - Data persistence (JSON) and logging
- **pkg/ui** - Fyne UI components and widgets

### Key Architectural Patterns
1. **State Management**: Central `AppState` tracks processing queue and app data
2. **File Processing**: Queue-based system with background processing of dropped files
3. **Metadata Operations**: Format-specific cleaning for EXIF, XMP, and IPTC
   - EXIF: JPEG via goexif, PNG via custom logic
   - XMP: JPEG segment-level removal via go-jpeg-image-structure
   - IPTC: JPEG segment-level removal via go-jpeg-image-structure
4. **Persistent Storage**: App state and processed files saved to `~/.config/iridium-exif-cleaner/`

### Data Flow
1. GUI: Files dragged → queue → background processing (all metadata types) → UI updates
2. CLI: Direct file processing with optional dry-run mode showing all metadata types
3. Metadata cleaning dispatches to format-specific handlers based on file extension

### External Dependencies
- `fyne.io/fyne/v2` - Cross-platform GUI framework
- `github.com/rwcarlsen/goexif` - JPEG EXIF processing
- `github.com/dsoprea/go-jpeg-image-structure/v2` - JPEG XMP/IPTC segment processing
- Standard library for PNG processing and file operations

## CLI Interface

The CLI now shows help when run without arguments and supports:
- `./build/iridium-exif-cleaner-cli photo.jpg` - Clean all metadata (EXIF, XMP, IPTC)
- `./build/iridium-exif-cleaner-cli photo.jpg -dry` - Preview all metadata that would be removed
- `./build/iridium-exif-cleaner-cli --help` - Show usage help

The application supports both immediate CLI processing and queued GUI processing with visual feedback for all metadata types.

## Testing

### Test Images with Metadata
- **Adobe Stock images** - Often contain rich XMP and IPTC metadata along with basic EXIF
  - XMP: creator_tool, document_id, instance_id, original_document_id
  - IPTC: current_iptc_digest, coded_character_set, envelope_record_version, category
- **Camera RAW → Lightroom exports** - Full EXIF + added XMP keywords/copyright
- **Professional photography sites** (Flickr, 500px) - Various metadata combinations