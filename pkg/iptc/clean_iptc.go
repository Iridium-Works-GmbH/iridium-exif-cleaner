package iptc

import (
	"errors"
	"fmt"
	"os"

	jis "github.com/dsoprea/go-jpeg-image-structure/v2"
)

var ErrNoIPTCData = errors.New("no IPTC data found - skipping file")

func CleanIPTC(filePath string) error {
	hasIPTC, err := HasIPTC(filePath)
	if err != nil {
		return err
	}

	if !hasIPTC {
		return ErrNoIPTCData
	}

	return cleanJPEGIPTC(filePath)
}

func cleanJPEGIPTC(filePath string) error {
	// Parse JPEG file
	jmp := jis.NewJpegMediaParser()
	intfc, err := jmp.ParseFile(filePath)
	if err != nil {
		return fmt.Errorf("failed to parse JPEG file: %w", err)
	}

	sl := intfc.(*jis.SegmentList)
	segments := sl.Segments()

	// Filter out IPTC segments
	var cleanSegments []*jis.Segment
	iptcRemoved := false
	
	for _, segment := range segments {
		if segment.IsIptc() {
			iptcRemoved = true
			continue // Skip IPTC segments
		}
		cleanSegments = append(cleanSegments, segment)
	}

	if !iptcRemoved {
		return ErrNoIPTCData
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