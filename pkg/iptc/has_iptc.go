package iptc

import (
	jis "github.com/dsoprea/go-jpeg-image-structure/v2"
)

func HasIPTC(filePath string) (bool, error) {
	// Only support JPEG files for now
	if !isJPEG(filePath) {
		return false, nil
	}

	jmp := jis.NewJpegMediaParser()
	intfc, err := jmp.ParseFile(filePath)
	if err != nil {
		return false, err
	}

	sl := intfc.(*jis.SegmentList)
	segments := sl.Segments()

	for _, segment := range segments {
		if segment.IsIptc() {
			return true, nil
		}
	}

	return false, nil
}