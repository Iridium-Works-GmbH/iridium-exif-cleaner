package storage

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
)

var logFile *os.File

func GetLogPath() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	configDir := filepath.Join(homeDir, ".config", "iridium-exif-cleaner")
	err = os.MkdirAll(configDir, 0755)
	if err != nil {
		return "", err
	}

	return filepath.Join(configDir, "debug.log"), nil
}

func InitLogger() error {
	logPath, err := GetLogPath()
	if err != nil {
		return err
	}

	logFile, err = os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return err
	}

	log.SetOutput(logFile)
	log.SetFlags(log.LstdFlags | log.Lshortfile)
	
	LogInfo("Logger initialized, log file: %s", logPath)
	return nil
}

func CloseLogger() {
	if logFile != nil {
		logFile.Close()
	}
}

func LogInfo(format string, args ...any) {
	message := fmt.Sprintf("[INFO] "+format, args...)
	log.Println(message)
}

func LogDebug(format string, args ...any) {
	message := fmt.Sprintf("[DEBUG] "+format, args...)
	log.Println(message)
}

func LogError(format string, args ...any) {
	message := fmt.Sprintf("[ERROR] "+format, args...)
	log.Println(message)
}