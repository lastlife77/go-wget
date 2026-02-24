// Package app provides application bootstrap utilities.
package app

import (
	"flag"
	"fmt"

	"github.com/lastlife77/go-wget/internal/downloader"
)

// Cmd runs the CLI application.
func Cmd() {
	depth := flag.Int("l", 0, "Recursion depth")
	workers := flag.Int("w", 10, "N simultaneous downloads")
	dir := flag.String("o", "", "Output directory")
	flag.Parse()
	if *workers == 0 {
		*workers = 1
	}

	args := flag.Args()

	if len(args) == 0 {
		fmt.Println("Enter the Url")
		return
	}

	url := args[0]
	d := downloader.New(*depth, *dir, *workers)

	err := d.Download(url)
	if err != nil {
		fmt.Printf("Page download error: %v", err)
	}
}
