package exif

import (
	"errors"
	"fmt"
)

var ErrNoChanges = errors.New("no exif data found - skipping file")

func CleanExif(
	filePath string,
) error {
	hasExif, _, err := HasExif(filePath)
	if err != nil {
		return err
	}

	if !hasExif {
		return ErrNoChanges
	}

	err = cleanAppropriateExtension(filePath)
	if err != nil {
		return fmt.Errorf("failed to clean file: %w", err)
	}

	return nil
}
