package state

import (
	"iridium-exif-cleaner/pkg/exif"
	"iridium-exif-cleaner/pkg/iptc"
	"iridium-exif-cleaner/pkg/storage"
	"iridium-exif-cleaner/pkg/xmp"
)

func (s *AppState) processQueue() {
	storage.LogInfo("waiting for files...")

	for dropped := range s.AdHoc.queue {
		storage.LogDebug("new item %s", dropped.path)

		// Clean XMP/IPTC first (before EXIF modifies the file structure)
		if dropped.hasXMP {
			err := xmp.CleanXMP(dropped.path)
			if err != nil && err != xmp.ErrNoXMPData {
				storage.LogError("XMP cleaning error: %s", err.Error())
			} else if err == nil {
				storage.LogInfo("XMP data cleaned from %s", dropped.path)
				dropped.hasXMP = false
			} else {
				storage.LogDebug("No XMP data to clean in %s", dropped.path)
			}
		}

		if dropped.hasIPTC {
			err := iptc.CleanIPTC(dropped.path)
			if err != nil && err != iptc.ErrNoIPTCData {
				storage.LogError("IPTC cleaning error: %s", err.Error())
			} else if err == nil {
				storage.LogInfo("IPTC data cleaned from %s", dropped.path)
				dropped.hasIPTC = false
			} else {
				storage.LogDebug("No IPTC data to clean in %s", dropped.path)
			}
		}

		// Clean EXIF last
		if dropped.hasExif {
			err := exif.CleanExif(dropped.path)
			if err != nil && err != exif.ErrNoChanges {
				storage.LogError("EXIF cleaning error: %s", err.Error())
			} else if err == nil {
				storage.LogInfo("EXIF data cleaned from %s", dropped.path)
				dropped.hasExif = false
			} else {
				storage.LogDebug("No EXIF data to clean in %s", dropped.path)
			}
		}

		s.AdHoc.Refresh()
	}
}
