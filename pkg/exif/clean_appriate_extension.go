package exif

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func cleanAppropriateExtension(
	filePath string,
) error {
	file, err := os.Open(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	ext := strings.ToLower(filepath.Ext(filePath))
	switch ext {
	case ".jpg", ".jpeg":
		return cleanJPEG(file, filePath)
	case ".png":
		return cleanPNG(file, filePath)
	default:
		return fmt.Errorf("unsupported file format: %s", ext)
	}
}
