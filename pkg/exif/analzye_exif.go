package exif

import (
	"fmt"
	"os"

	"github.com/rwcarlsen/goexif/exif"
	"github.com/rwcarlsen/goexif/tiff"
)

type ExifData struct {
	HasExif   bool
	Fields    map[string]string
	Camera    string
	DateTime  string
	GPS       string
	Software  string
	Artist    string
	Copyright string
}

type exifWalker struct {
	data *ExifData
}

func (w *exifWalker) Walk(name exif.FieldName, tag *tiff.Tag) error {
	val, err := tag.StringVal()
	if err == nil && val != "" {
		w.data.Fields[string(name)] = val
	}
	return nil
}

func AnalyzeExif(filePath string) (*ExifData, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	exifData, err := exif.Decode(file)
	if err != nil {
		return nil, err
	}

	data := &ExifData{
		HasExif: true,
		Fields:  make(map[string]string),
	}

	if tag, err := exifData.Get(exif.Make); err == nil {
		if make, err := tag.StringVal(); err == nil {
			data.Camera += make
		}
	}
	if tag, err := exifData.Get(exif.Model); err == nil {
		if model, err := tag.StringVal(); err == nil {
			if data.Camera != "" {
				data.Camera += " "
			}
			data.Camera += model
		}
	}

	if tag, err := exifData.Get(exif.DateTime); err == nil {
		if dateTime, err := tag.StringVal(); err == nil {
			data.DateTime = dateTime
		}
	}

	if _, err := exifData.Get(exif.GPSLatitude); err == nil {
		data.GPS = "Present"
	}

	if tag, err := exifData.Get(exif.Software); err == nil {
		if software, err := tag.StringVal(); err == nil {
			data.Software = software
		}
	}

	if tag, err := exifData.Get(exif.Artist); err == nil {
		if artist, err := tag.StringVal(); err == nil {
			data.Artist = artist
		}
	}

	if tag, err := exifData.Get(exif.Copyright); err == nil {
		if copyright, err := tag.StringVal(); err == nil {
			data.Copyright = copyright
		}
	}

	w := &exifWalker{data: data}
	exifData.Walk(w)

	return data, nil
}
