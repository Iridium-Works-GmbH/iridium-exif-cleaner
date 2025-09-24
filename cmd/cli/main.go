package main

import (
	"fmt"
	"os"

	"iridium-exif-cleaner/pkg/exif"
)

func main() {
	program, err := parseArgs(os.Args)
	if err != nil {
		printHelp()
		fmt.Fprintf(os.Stderr, "\nError: %v\n", err)
		os.Exit(1)
	}

	if program.target == "" {
		printHelp()
		os.Exit(0)
	}

	if program.dry {
		dryRunFile(program.target)
	} else {
		err := exif.CleanExif(program.target)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error cleaning file: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("successfully cleaned %s\n", program.target)
		os.Exit(0)
	}
}

func dryRunFile(filePath string) {
	fmt.Printf("Dry run: %s\n", filePath)

	exifData, err := exif.AnalyzeExif(filePath)
	if err != nil {
		fmt.Printf("Error analyzing EXIF data: %v\n", err)
		os.Exit(1)
	}

	if !exifData.HasExif {
		fmt.Println("No EXIF data found - file would remain unchanged.")
		return
	}

	fmt.Println("\nWould remove the following EXIF data:")
	fmt.Println("====================================")

	if exifData.Camera != "" {
		fmt.Printf("- Camera: %s\n", exifData.Camera)
	}
	if exifData.DateTime != "" {
		fmt.Printf("- Date/Time: %s\n", exifData.DateTime)
	}
	if exifData.GPS != "" {
		fmt.Printf("- GPS Data: %s\n", exifData.GPS)
	}
	if exifData.Software != "" {
		fmt.Printf("- Software: %s\n", exifData.Software)
	}
	if exifData.Artist != "" {
		fmt.Printf("- Artist: %s\n", exifData.Artist)
	}
	if exifData.Copyright != "" {
		fmt.Printf("- Copyright: %s\n", exifData.Copyright)
	}

	if len(exifData.Fields) > 0 {
		fmt.Printf("- Total fields to remove: %d\n", len(exifData.Fields))
	}

	fmt.Println("\nFile would be cleaned but NOT modified (dry run mode)")
	fmt.Printf("Run without -dry to actually clean: %s -file %s\n", os.Args[0], filePath)
}
