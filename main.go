package main

import (
	"ASCII-ART/internal/ascii"
	"flag"
	"fmt"
	"os"
	"strings"
)

func main() {
	// Define flags
	alignFlag := flag.String("align", "left", "Text alignment (left, right, center, justify)")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "Usage: go run . [options] <string> [banner]")
		fmt.Fprintln(os.Stderr, "Example:")
		fmt.Fprintln(os.Stderr, "  go run . --align=right \"Hello\" standard")
		fmt.Fprintln(os.Stderr, "  go run . \"Hello\"")
		fmt.Fprintln(os.Stderr, "Options:")
		flag.PrintDefaults()
		fmt.Fprintln(os.Stderr, "Available banners: standard, shadow, thinkertoy")
	}
	flag.Parse()

	// Get remaining non-flag arguments
	args := flag.Args()

	// Validate arguments
	if len(args) < 1 || len(args) > 2 {
		flag.Usage()
		os.Exit(1)
	}

	input := args[0]
	bannerName := "standard"
	if len(args) == 2 {
		bannerName = args[1]
	}

	// Validate alignment value
	validAlignments := map[string]bool{
		"left":    true,
		"right":   true,
		"center":  true,
		"justify": true,
	}
	if !validAlignments[strings.ToLower(*alignFlag)] {
		fmt.Fprintf(os.Stderr, "Error: Invalid alignment value '%s'\n", *alignFlag)
		flag.Usage()
		os.Exit(1)
	}

	// Generate ASCII art with alignment
	art, err := ascii.Generate(input, bannerName, *alignFlag)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Print(art)
}
