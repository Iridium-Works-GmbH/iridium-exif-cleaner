package state

import (
	"iridium-exif-cleaner/pkg/exif"
	"iridium-exif-cleaner/pkg/storage"
)

func (s *AppState) processQueue() {
	storage.LogInfo("waiting for files...")

	for dropped := range s.AdHoc.queue {
		storage.LogDebug("new item %s", dropped.path)

		err := exif.CleanExif(dropped.path)
		if err != nil && err != exif.ErrNoChanges {
			storage.LogError(err.Error())
			continue
		}

		dropped.hasExif = false
		s.AdHoc.Refresh()
	}
}
