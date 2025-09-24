package exif

import (
	"bytes"
	"fmt"
	"image/jpeg"
	"os"
)

func cleanJPEG(
	original *os.File,
	filePath string,
) error {
	img, err := jpeg.Decode(original)
	if err != nil {
		return fmt.Errorf("failed to decode JPEG: %w", err)
	}

	var buf bytes.Buffer
	err = jpeg.Encode(&buf, img, &jpeg.Options{Quality: 95})
	if err != nil {
		return fmt.Errorf("failed to encode JPEG: %w", err)
	}

	err = os.WriteFile(filePath, buf.Bytes(), 0644)
	if err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	return nil
}
