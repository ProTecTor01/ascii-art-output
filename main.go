package main

import (
	"ASCII-ART/internal/ascii"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

const outputUsage = "Usage: go run . [OPTION] [STRING] [BANNER]\nEX: go run . --output=<fileName.txt> something standard\n"

func main() {
	run(os.Args[1:], os.Stdout, os.Stderr)
}

func run(rawArgs []string, stdout, stderr io.Writer) int {
	if !validOutputFlagFormat(rawArgs) {
		printUsage(stderr)
		return 1
	}

	flags := flag.NewFlagSet("ascii-art", flag.ContinueOnError)
	flags.SetOutput(io.Discard)

	alignFlag := flags.String("align", "", "Text alignment (left, right, center, justify)")
	outputFile := flags.String("output", "", "Write result to a file")
	flags.Usage = func() {
		printUsage(stderr)
	}

	if err := flags.Parse(rawArgs); err != nil {
		printUsage(stderr)
		return 1
	}

	args := flags.Args()
	if len(args) < 1 || len(args) > 2 {
		printUsage(stderr)
		return 1
	}

	input := args[0]
	bannerName := "standard"
	if len(args) == 2 {
		bannerName = args[1]
	}

	align := strings.ToLower(*alignFlag)
	validAlignments := map[string]bool{
		"left":    true,
		"right":   true,
		"center":  true,
		"justify": true,
	}
	if alignFlagProvided(rawArgs) && !validAlignments[align] {
		fmt.Fprintf(stderr, "Error: Invalid alignment value '%s'\n", *alignFlag)
		printUsage(stderr)
		return 1
	}

	art, err := ascii.Generate(input, bannerName, align)
	if err != nil {
		fmt.Fprintf(stderr, "Error: %v\n", err)
		return 1
	}

	if *outputFile != "" {
		if err := os.WriteFile(*outputFile, []byte(art), 0644); err != nil {
			fmt.Fprintf(stderr, "Error: %v\n", err)
			return 1
		}
		return 0
	}

	fmt.Fprint(stdout, art)
	return 0
}

func printUsage(w io.Writer) {
	fmt.Fprint(w, outputUsage)
}

func validOutputFlagFormat(args []string) bool {
	for _, arg := range args {
		if arg == "--" {
			break
		}
		if strings.HasPrefix(arg, "--output") {
			if !strings.HasPrefix(arg, "--output=") || strings.TrimPrefix(arg, "--output=") == "" {
				return false
			}
			continue
		}
		if strings.HasPrefix(arg, "-output") {
			return false
		}
	}
	return true
}

func alignFlagProvided(args []string) bool {
	for _, arg := range args {
		if arg == "--" {
			break
		}
		if arg == "--align" || arg == "-align" || strings.HasPrefix(arg, "--align=") || strings.HasPrefix(arg, "-align=") {
			return true
		}
	}
	return false
}
