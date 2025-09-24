package storage

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"time"
)

type FileEntry struct {
	Path        string    `json:"path"`
	Name        string    `json:"name"`
	IsClean     bool      `json:"is_clean"`
	LastUpdated time.Time `json:"last_updated"`
}

type RecentFolder struct {
	Path        string      `json:"path"`
	Name        string      `json:"name"`
	Files       []FileEntry `json:"files"`
	TotalFiles  int         `json:"total_files"`
	CleanFiles  int         `json:"clean_files"`
	LastUpdated time.Time   `json:"last_updated"`
}

type AppData struct {
	RecentFolders []RecentFolder `json:"recent_folders"`
	LastUpdated   time.Time      `json:"last_updated"`
}

func GetConfigPath() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	configDir := filepath.Join(homeDir, ".config", "iridium-exif-cleaner")
	err = os.MkdirAll(configDir, 0755)
	if err != nil {
		return "", err
	}

	return filepath.Join(configDir, "data.json"), nil
}

func LoadAppData() (*AppData, error) {
	configPath, err := GetConfigPath()
	if err != nil {
		return &AppData{RecentFolders: make([]RecentFolder, 0)}, nil
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		if os.IsNotExist(err) {
			return &AppData{RecentFolders: make([]RecentFolder, 0)}, nil
		}
		return nil, err
	}

	var appData AppData
	err = json.Unmarshal(data, &appData)
	if err != nil {
		return &AppData{RecentFolders: make([]RecentFolder, 0)}, nil
	}

	return &appData, nil
}

func SaveAppData(appData *AppData) error {
	configPath, err := GetConfigPath()
	if err != nil {
		return err
	}

	appData.LastUpdated = time.Now()

	data, err := json.MarshalIndent(appData, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(configPath, data, 0644)
}

func (ad *AppData) AddOrUpdateRecentFolder(folderPath string, file FileEntry) {
	folderName := filepath.Base(folderPath)

	for i := range ad.RecentFolders {
		if ad.RecentFolders[i].Path == folderPath {
			folder := &ad.RecentFolders[i]

			fileExists := false
			for j := range folder.Files {
				if folder.Files[j].Path == file.Path {
					folder.Files[j] = file
					fileExists = true
					break
				}
			}

			if !fileExists {
				folder.Files = append(folder.Files, file)
			}

			folder.LastUpdated = time.Now()
			folder.updateStats()
			return
		}
	}

	newFolder := RecentFolder{
		Path:        folderPath,
		Name:        folderName,
		Files:       []FileEntry{file},
		LastUpdated: time.Now(),
	}
	newFolder.updateStats()

	ad.RecentFolders = append([]RecentFolder{newFolder}, ad.RecentFolders...)

	if len(ad.RecentFolders) > 20 {
		ad.RecentFolders = ad.RecentFolders[:20]
	}
}

func (ad *AppData) RemoveRecentFolder(folderPath string) {
	for i := range ad.RecentFolders {
		if ad.RecentFolders[i].Path == folderPath {
			ad.RecentFolders = slices.Delete(ad.RecentFolders, i, i+1)
			break
		}
	}
}

func (rf *RecentFolder) updateStats() {
	rf.TotalFiles = len(rf.Files)
	rf.CleanFiles = 0
	for _, file := range rf.Files {
		if file.IsClean {
			rf.CleanFiles++
		}
	}
}
