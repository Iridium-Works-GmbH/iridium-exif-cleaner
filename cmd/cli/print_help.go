package main

import (
	"fmt"
	"os"
)

func printHelp() {
	fmt.Println("Iridium EXIF Cleaner CLI")
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Printf("  %s <path> [options]\n", os.Args[0])
	fmt.Println()
	fmt.Println("Options:")
	fmt.Println("  -dry  No modifications")
	fmt.Println("  -help Show this help message")
	fmt.Println()
	fmt.Println("Examples:")
	fmt.Printf("  %s photo.jpg\n", os.Args[0])
	fmt.Printf("  %s photo.jpg -dry\n", os.Args[0])
	fmt.Println()
	fmt.Println("Supported formats: .jpg, .jpeg, .png")
}
