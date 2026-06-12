package main

import (
	"ASCII-ART/internal/ascii"
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOutputFlagRequiresEqualsFormat(t *testing.T) {
	var stdout, stderr bytes.Buffer

	code := run([]string{"--output", "test00.txt", "banana", "standard"}, &stdout, &stderr)

	if code == 0 {
		t.Fatal("expected invalid output flag format to fail")
	}
	if stdout.Len() != 0 {
		t.Fatalf("expected no stdout, got %q", stdout.String())
	}
	if stderr.String() != outputUsage {
		t.Fatalf("unexpected usage message:\n%s", stderr.String())
	}
}

func TestOutputFlagWritesRenderedArtToFile(t *testing.T) {
	var expected, stderr bytes.Buffer
	if code := run([]string{"hello", "standard"}, &expected, &stderr); code != 0 {
		t.Fatalf("plain render failed: %s", stderr.String())
	}

	outputPath := filepath.Join(t.TempDir(), "banner.txt")
	var stdout bytes.Buffer
	stderr.Reset()

	code := run([]string{"--output=" + outputPath, "hello", "standard"}, &stdout, &stderr)

	if code != 0 {
		t.Fatalf("output render failed: %s", stderr.String())
	}
	if stdout.Len() != 0 {
		t.Fatalf("expected no stdout when writing to file, got %q", stdout.String())
	}

	got, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatalf("failed to read output file: %v", err)
	}
	if string(got) != expected.String() {
		t.Fatal("output file content does not match stdout rendering")
	}
}

func TestPlainRenderDoesNotWrapLongOutput(t *testing.T) {
	art, err := ascii.Generate("Testing long output!", "standard", "")
	if err != nil {
		t.Fatalf("generate failed: %v", err)
	}

	lines := strings.Split(strings.TrimSuffix(art, "\n"), "\n")
	if len(lines) != 8 {
		t.Fatalf("expected one 8-line ASCII block, got %d lines", len(lines))
	}
}
