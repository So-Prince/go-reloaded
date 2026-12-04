# Go Reloaded

A command-line text processor written in Go. It reads a text file, interprets inline transformation commands, normalises punctuation, and writes the result to a separate output file.

## Features

- Convert hexadecimal values with `(hex)` and binary values with `(bin)` to decimal.
- Transform the preceding word with `(up)`, `(low)`, or `(cap)`.
- Transform a specified number of preceding words with `(up, N)`, `(low, N)`, or `(cap, N)`.
- Normalise whitespace around common punctuation.
- Correct basic `a` / `an` usage before words beginning with a vowel or `h`.
- Process UTF-8 text using Unicode-aware case and punctuation handling.
- Return actionable errors for invalid numeric and transformation commands.

## Requirements

- Go 1.22 or later.
- No third-party Go dependencies.

## Run

From the repository root:

```bash
go run . sample.txt output.txt
```

The program requires exactly two arguments: the input file and the output file. It does not overwrite the input unless both paths are deliberately set to the same file.

## Command examples

Input:

```text
1E (hex) files were added. Ready, set, go (up)!
good morning (up, 2)
```

Output:

```text
30 files were added. Ready, set, GO!
GOOD MORNING
```

Other supported transformations:

```text
hello (up)       -> HELLO
HELLO (low)      -> hello
the quick fox (cap, 2) -> the Quick Fox
1010 (bin)       -> 10
```

## Development

Format and validate the code:

```bash
gofmt -w .
go vet ./...
go test -race ./...
go build ./...
```

The test suite covers numeric conversions, single-word and multi-word transformations, malformed commands, punctuation, Unicode input, articles, and file handling.

## Project structure

```text
.
├── main.go
├── main_test.go
├── go.mod
├── sample.txt
└── README.md
```

## Limitations

The `a` / `an` correction is intentionally a simple first-letter heuristic; English pronunciation has exceptions (for example, “a university”). The command processor expects transformation markers in the documented format and reports malformed recognised commands instead of silently ignoring them.

## Author

Prince Ofuru Solomon — [GitHub](https://github.com/So-Prince)
