package xmp

import (
	"errors"
	"fmt"
	"os"

	jis "github.com/dsoprea/go-jpeg-image-structure/v2"
)

var ErrNoXMPData = errors.New("no XMP data found - skipping file")

func CleanXMP(filePath string) error {
	hasXMP, err := HasXMP(filePath)
	if err != nil {
		return err
	}

	if !hasXMP {
		return ErrNoXMPData
	}

	return cleanJPEGXMP(filePath)
}

func cleanJPEGXMP(filePath string) error {
	// Parse JPEG file
	jmp := jis.NewJpegMediaParser()
	intfc, err := jmp.ParseFile(filePath)
	if err != nil {
		return fmt.Errorf("failed to parse JPEG file: %w", err)
	}

	sl := intfc.(*jis.SegmentList)
	segments := sl.Segments()

	// Filter out XMP segments
	var cleanSegments []*jis.Segment
	xmpRemoved := false
	
	for _, segment := range segments {
		if segment.IsXmp() {
			xmpRemoved = true
			continue // Skip XMP segments
		}
		cleanSegments = append(cleanSegments, segment)
	}

	if !xmpRemoved {
		return ErrNoXMPData
	}

	// Create cleaned image
	cleanSL := jis.NewSegmentList(cleanSegments)
	
	// Create temporary file
	tmpFile := filePath + ".tmp"
	outputFile, err := os.Create(tmpFile)
	if err != nil {
		return fmt.Errorf("failed to create temporary file: %w", err)
	}

	// Write cleaned image
	err = cleanSL.Write(outputFile)
	outputFile.Close()
	if err != nil {
		os.Remove(tmpFile)
		return fmt.Errorf("failed to write cleaned image: %w", err)
	}

	// Replace original file
	err = os.Rename(tmpFile, filePath)
	if err != nil {
		os.Remove(tmpFile)
		return fmt.Errorf("failed to replace original file: %w", err)
	}

	return nil
}