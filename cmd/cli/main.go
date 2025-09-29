package main

import (
	"fmt"
	"os"

	"iridium-exif-cleaner/pkg/exif"
	"iridium-exif-cleaner/pkg/iptc"
	"iridium-exif-cleaner/pkg/xmp"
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
		cleanAllMetadata(program.target)
	}
}

func cleanAllMetadata(filePath string) {
	anyError := false
	anyData := false

	// Clean EXIF
	err := exif.CleanExif(filePath)
	if err != nil && err != exif.ErrNoChanges {
		fmt.Fprintf(os.Stderr, "Error cleaning EXIF: %v\n", err)
		anyError = true
	} else if err == nil {
		fmt.Println("✓ EXIF data removed")
		anyData = true
	}

	// Clean XMP
	err = xmp.CleanXMP(filePath)
	if err != nil && err != xmp.ErrNoXMPData {
		fmt.Fprintf(os.Stderr, "Error cleaning XMP: %v\n", err)
		anyError = true
	} else if err == nil {
		fmt.Println("✓ XMP data removed")
		anyData = true
	}

	// Clean IPTC
	err = iptc.CleanIPTC(filePath)
	if err != nil && err != iptc.ErrNoIPTCData {
		fmt.Fprintf(os.Stderr, "Error cleaning IPTC: %v\n", err)
		anyError = true
	} else if err == nil {
		fmt.Println("✓ IPTC data removed")
		anyData = true
	}

	if anyError {
		os.Exit(1)
	}

	if !anyData {
		fmt.Printf("No metadata found in %s - file unchanged\n", filePath)
	} else {
		fmt.Printf("Successfully cleaned metadata from %s\n", filePath)
	}
}

func dryRunFile(filePath string) {
	fmt.Printf("Dry run: %s\n", filePath)

	// Analyze EXIF
	exifData, err := exif.AnalyzeExif(filePath)
	if err != nil {
		fmt.Printf("Error analyzing EXIF data: %v\n", err)
	}

	// Analyze XMP
	xmpData, err := xmp.AnalyzeXMP(filePath)
	if err != nil {
		fmt.Printf("Error analyzing XMP data: %v\n", err)
	}

	// Analyze IPTC
	iptcData, err := iptc.AnalyzeIPTC(filePath)
	if err != nil {
		fmt.Printf("Error analyzing IPTC data: %v\n", err)
	}

	hasAnyMetadata := (exifData != nil && exifData.HasExif) || 
			  (xmpData != nil && xmpData.HasXMP) || 
			  (iptcData != nil && iptcData.HasIPTC)

	if !hasAnyMetadata {
		fmt.Println("No metadata found - file would remain unchanged.")
		return
	}

	fmt.Println("\nWould remove the following metadata:")
	fmt.Println("====================================")

	// Display EXIF data
	if exifData != nil && exifData.HasExif {
		fmt.Println("\nEXIF Data:")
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
		fmt.Printf("- Total EXIF fields: %d\n", len(exifData.Fields))
	}

	// Display XMP data
	if xmpData != nil && xmpData.HasXMP {
		fmt.Println("\nXMP Data:")
		if xmpData.Creator != "" {
			fmt.Printf("- Creator: %s\n", xmpData.Creator)
		}
		if xmpData.Rights != "" {
			fmt.Printf("- Rights: %s\n", xmpData.Rights)
		}
		if xmpData.Subject != "" {
			fmt.Printf("- Subject: %s\n", xmpData.Subject)
		}
		if xmpData.Title != "" {
			fmt.Printf("- Title: %s\n", xmpData.Title)
		}
		fmt.Printf("- Total XMP fields: %d\n", len(xmpData.Fields))
	}

	// Display IPTC data
	if iptcData != nil && iptcData.HasIPTC {
		fmt.Println("\nIPTC Data:")
		if iptcData.Caption != "" {
			fmt.Printf("- Caption: %s\n", iptcData.Caption)
		}
		if iptcData.Keywords != "" {
			fmt.Printf("- Keywords: %s\n", iptcData.Keywords)
		}
		if iptcData.Copyright != "" {
			fmt.Printf("- Copyright: %s\n", iptcData.Copyright)
		}
		if iptcData.Byline != "" {
			fmt.Printf("- Byline: %s\n", iptcData.Byline)
		}
		if iptcData.Credit != "" {
			fmt.Printf("- Credit: %s\n", iptcData.Credit)
		}
		if iptcData.Source != "" {
			fmt.Printf("- Source: %s\n", iptcData.Source)
		}
		if iptcData.City != "" {
			fmt.Printf("- City: %s\n", iptcData.City)
		}
		if iptcData.Country != "" {
			fmt.Printf("- Country: %s\n", iptcData.Country)
		}
		fmt.Printf("- Total IPTC fields: %d\n", len(iptcData.Fields))
	}

	fmt.Println("\nFile would be cleaned but NOT modified (dry run mode)")
	fmt.Printf("Run without -dry to actually clean: %s %s\n", os.Args[0], filePath)
}