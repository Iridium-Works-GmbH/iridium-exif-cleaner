package exif

import (
	"bytes"
	"fmt"
	"image/png"
	"os"
)

func cleanPNG(original *os.File, filePath string) error {
	img, err := png.Decode(original)
	if err != nil {
		return fmt.Errorf("failed to decode PNG: %w", err)
	}

	var buf bytes.Buffer
	err = png.Encode(&buf, img)
	if err != nil {
		return fmt.Errorf("failed to encode PNG: %w", err)
	}

	err = os.WriteFile(filePath, buf.Bytes(), 0644)
	if err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	return nil
}
