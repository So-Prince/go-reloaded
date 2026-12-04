package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestProcessText(t *testing.T) {
	input := "1E (hex) files were added. Ready, set, go (up)!"
	got, err := processText(input)
	if err != nil {
		t.Fatalf("processText returned error: %v", err)
	}
	want := "30 files were added. Ready, set, GO!"
	if got != want {
		t.Fatalf("processText() = %q, want %q", got, want)
	}
}

func TestCountCommands(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{name: "uppercase two words", in: "good morning (up, 2)", want: "GOOD MORNING"},
		{name: "lowercase one word", in: "HELLO (low,1)", want: "hello"},
		{name: "capitalize two words", in: "the quick fox (cap, 2)", want: "the Quick Fox"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := processText(test.in)
			if err != nil {
				t.Fatalf("processText returned error: %v", err)
			}
			if got != test.want {
				t.Fatalf("processText() = %q, want %q", got, test.want)
			}
		})
	}
}

func TestMalformedCommandsReturnErrors(t *testing.T) {
	tests := []string{
		"(hex) number",
		"hello (hex)",
		"hello (bin)",
		"hello (up, 0)",
		"hello (cap, nope)",
	}
	for _, input := range tests {
		t.Run(input, func(t *testing.T) {
			if _, err := processText(input); err == nil {
				t.Fatalf("processText(%q) expected an error", input)
			}
		})
	}
}

func TestUnicodePunctuationAndArticles(t *testing.T) {
	got, err := processText("café (up), 你好! a apple and A hour")
	if err != nil {
		t.Fatalf("processText returned error: %v", err)
	}
	want := "CAFÉ, 你好! an apple and An hour"
	if got != want {
		t.Fatalf("processText() = %q, want %q", got, want)
	}
}

func TestQuoteSpacingPreservesContractions(t *testing.T) {
	got := fixQuotes("it ' s a ' test '")
	if got != "it's a 'test'" {
		t.Fatalf("fixQuotes() = %q", got)
	}
}

func TestRunReadsTransformsAndWritesFile(t *testing.T) {
	dir := t.TempDir()
	inputPath := filepath.Join(dir, "input.txt")
	outputPath := filepath.Join(dir, "output.txt")

	if err := os.WriteFile(inputPath, []byte("2A (hex) items"), 0o600); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr strings.Builder
	if err := run([]string{inputPath, outputPath}, &stdout, &stderr); err != nil {
		t.Fatalf("run returned error: %v", err)
	}

	output, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(output) != "42 items" {
		t.Fatalf("output = %q, want %q", output, "42 items")
	}
	if !strings.Contains(stdout.String(), "Processed") {
		t.Fatalf("expected success message, got %q", stdout.String())
	}
}

func TestRunValidatesArgumentsAndInputFile(t *testing.T) {
	var stdout, stderr strings.Builder
	if err := run(nil, &stdout, &stderr); err == nil {
		t.Fatal("run should reject missing arguments")
	}
	if err := run([]string{"missing.txt", "out.txt"}, &stdout, &stderr); err == nil {
		t.Fatal("run should return an error for a missing input file")
	}
}
