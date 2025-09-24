package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type ProgramInstructions struct {
	dry    bool
	target string
}

func parseArgs(
	args []string,
) (*ProgramInstructions, error) {
	program := &ProgramInstructions{}

	actualArgs := args[1:]
	for _, arg := range actualArgs {
		if isAskingForHelp(arg) {
			printHelp()
			os.Exit(1)
		}

		if isDryFlag(arg) {
			program.dry = true
			continue
		}

		abs, err := validatePassedFilepath(arg)
		if err != nil {
			return nil, err
		}
		program.target = abs
		continue
	}

	return program, nil
}

func isAskingForHelp(arg1 string) bool {
	switch arg1 {
	case "help":
		return true
	case "-help":
		return true
	case "--help":
		return true
	case "-h":
		return true
	case "--h":
		return true
	default:
		return false
	}
}

func isDryFlag(arg string) bool {
	switch arg {
	case "dry":
		return true
	case "-dry":
		return true
	case "--dry":
		return true
	default:
		return false
	}
}

func validatePassedFilepath(
	arg1 string,
) (string, error) {
	resolved, err := filepath.Abs(arg1)
	if err != nil {
		return "", fmt.Errorf("failed to interpret filepath %s: %w", arg1, err)
	}

	err = validateExtensionSupport(resolved)
	if err != nil {
		return "", err
	}

	stat, err := os.Stat(resolved)
	if err != nil {
		return "", fmt.Errorf("failed to check given path: %w", err)
	}
	if stat.IsDir() {
		return "", fmt.Errorf("directories are not supported")
	}

	return resolved, nil
}

func validateExtensionSupport(
	name string,
) error {
	ext := filepath.Ext(name)
	lower := strings.ToLower(ext)
	switch lower {
	case ".png":
		return nil
	case ".jpg":
		return nil
	case ".jpeg":
		return nil
	default:
		return fmt.Errorf("unsupported format: %s", ext)
	}
}
