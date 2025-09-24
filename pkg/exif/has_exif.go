package exif

// returns number of exif fields
func HasExif(filePath string) (bool, int, error) {
	data, err := AnalyzeExif(filePath)
	if err != nil {
		return false, 0, nil
	}

	exif_keys := len(data.Fields)

	return true, exif_keys, nil
}
