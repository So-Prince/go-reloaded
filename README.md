# Go Reloaded

A command-line text-processing program written in Go. It reads an input text file, applies transformations, and writes the processed text to an output file.

## Features implemented
- Convert hexadecimal values marked with (hex) to decimal.
- Convert binary values marked with (bin) to decimal.
- Apply uppercase (up), lowercase (low), or capitalisation (cap) to preceding words.
- Apply case transformations to a specified number of preceding words.
- Normalise common punctuation spacing.
- Adjust quoted text and the indefinite article before vowel/h sounds.

## Requirements
Go installed. The module version is specified in go.mod.

## Run
    go run . sample.txt output.txt

The program expects an input path and an output path.

## Example
Input:
    1E (hex) files were added. Ready, set, go (up)!

Expected transformation:
    30 files were added. Ready, set, GO!

## Development checks
    go test ./...
    go vet ./...

## Implementation
The program uses Go's standard library for file handling, string manipulation, numeric conversion, and Unicode-aware character operations. Add tests for malformed commands, punctuation groups, Unicode input, and file errors before relying on it for arbitrary text.

## Author
Prince Ofuru Solomon — https://github.com/So-Prince