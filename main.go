package main

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"unicode"
)

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(args []string, stdout, stderr io.Writer) error {
	if len(args) != 2 {
		return fmt.Errorf("usage: go run . <input_file> <output_file>")
	}

	input, err := os.ReadFile(args[0])
	if err != nil {
		return fmt.Errorf("read input file: %w", err)
	}

	result, err := processText(string(input))
	if err != nil {
		return fmt.Errorf("process input: %w", err)
	}

	if err := os.WriteFile(args[1], []byte(result), 0o644); err != nil {
		return fmt.Errorf("write output file: %w", err)
	}

	fmt.Fprintf(stdout, "Processed %s -> %s\n", args[0], args[1])
	return nil
}

// processText applies the text commands, then normalises punctuation,
// quote spacing, and the indefinite article.
func processText(input string) (string, error) {
	words := strings.Fields(input)
	words, err := handleCommands(words)
	if err != nil {
		return "", err
	}

	result := strings.Join(words, " ")
	result = formatPunctuation(result)
	result = fixQuotes(result)
	result = fixArticles(result)
	return result, nil
}

func handleCommands(words []string) ([]string, error) {
	words = expandCommandPunctuation(words)
	for i := 0; i < len(words); i++ {
		switch words[i] {
		case "(hex)", "(bin)":
			if i == 0 {
				return nil, fmt.Errorf("%s must follow a number", words[i])
			}
			base := 16
			if words[i] == "(bin)" {
				base = 2
			}
			value, err := strconv.ParseInt(words[i-1], base, 64)
			if err != nil {
				return nil, fmt.Errorf("invalid base-%d number %q before %s", base, words[i-1], words[i])
			}
			words[i-1] = strconv.FormatInt(value, 10)
			words = removeAt(words, i)
			i--

		case "(up)", "(low)", "(cap)":
			if i == 0 {
				return nil, fmt.Errorf("%s must follow at least one word", words[i])
			}
			words[i-1] = transformCase(words[i-1], strings.Trim(words[i], "()"))
			words = removeAt(words, i)
			i--

		default:
			mode, count, consumed, matched, err := parseCountCommand(words, i)
			if err != nil {
				return nil, err
			}
			if !matched {
				continue
			}
			if i == 0 {
				return nil, fmt.Errorf("(%s) command has no preceding words", mode)
			}
			if count > i {
				count = i
			}
			start := i - count
			for j := start; j < i; j++ {
				words[j] = transformCase(words[j], mode)
			}
			for n := 0; n < consumed; n++ {
				words = removeAt(words, i)
			}
			i--
		}
	}
	return words, nil
}

func expandCommandPunctuation(words []string) []string {
	expanded := make([]string, 0, len(words))
	for _, word := range words {
		commandEnd := -1
		for _, command := range []string{"(hex)", "(bin)", "(up)", "(low)", "(cap)"} {
			if strings.HasPrefix(word, command) {
				commandEnd = len(command)
				break
			}
		}
		if commandEnd == -1 {
			for _, prefix := range []string{"(up,", "(low,", "(cap,"} {
				if strings.HasPrefix(word, prefix) {
					commandEnd = strings.Index(word, ")") + 1
					break
				}
			}
		}
		if commandEnd > 0 && commandEnd < len(word) {
			suffix := word[commandEnd:]
			if strings.Trim(suffix, ".,!?;:") == "" {
				expanded = append(expanded, word[:commandEnd], suffix)
				continue
			}
		}
		expanded = append(expanded, word)
	}
	return expanded
}

func parseCountCommand(words []string, index int) (mode string, count, consumed int, matched bool, err error) {
	word := words[index]
	for _, candidate := range []string{"up", "low", "cap"} {
		prefix := "(" + candidate + ","
		if !strings.HasPrefix(word, prefix) {
			continue
		}

		countText := strings.TrimSuffix(strings.TrimPrefix(word, prefix), ")")
		consumed = 1
		if countText == "" && index+1 < len(words) {
			countText = strings.TrimSuffix(words[index+1], ")")
			consumed = 2
		}
		if countText == "" {
			return candidate, 0, consumed, true, fmt.Errorf("missing word count for (%s, N)", candidate)
		}
		count, err = strconv.Atoi(countText)
		if err != nil || count < 1 {
			return candidate, 0, consumed, true, fmt.Errorf("invalid word count %q for (%s, N)", countText, candidate)
		}
		return candidate, count, consumed, true, nil
	}
	return "", 0, 0, false, nil
}

func transformCase(word, mode string) string {
	switch mode {
	case "up":
		return strings.ToUpper(word)
	case "low":
		return strings.ToLower(word)
	case "cap":
		return capitalize(word)
	default:
		return word
	}
}

func capitalize(word string) string {
	runes := []rune(strings.ToLower(word))
	if len(runes) == 0 {
		return word
	}
	runes[0] = unicode.ToUpper(runes[0])
	return string(runes)
}

func removeAt(words []string, index int) []string {
	return append(words[:index], words[index+1:]...)
}

func formatPunctuation(text string) string {
	punctuation := ".,!?;:"
	runes := []rune(text)
	result := make([]rune, 0, len(runes))

	for i, current := range runes {
		if unicode.IsSpace(current) {
			if len(result) == 0 || unicode.IsSpace(result[len(result)-1]) {
				continue
			}
			result = append(result, ' ')
			continue
		}

		if strings.ContainsRune(punctuation, current) {
			for len(result) > 0 && unicode.IsSpace(result[len(result)-1]) {
				result = result[:len(result)-1]
			}
			result = append(result, current)

			if i+1 < len(runes) && !unicode.IsSpace(runes[i+1]) &&
				!strings.ContainsRune(punctuation, runes[i+1]) &&
				runes[i+1] != ')' && runes[i+1] != ']' &&
				runes[i+1] != '}' && runes[i+1] != '"' &&
				runes[i+1] != '\'' {
				result = append(result, ' ')
			}
			continue
		}

		result = append(result, current)
	}

	return strings.TrimSpace(string(result))
}

// fixQuotes removes accidental whitespace just inside paired single quotes
// while preserving normal apostrophes in contractions such as "it's".
func fixQuotes(text string) string {
	runes := []rune(text)
	result := make([]rune, 0, len(runes))
	inQuote := false

	for i := 0; i < len(runes); i++ {
		current := runes[i]
		if current != '\'' {
			result = append(result, current)
			continue
		}

		previousIsLetter := len(result) > 0 && unicode.IsLetter(result[len(result)-1])
		nextIsLetter := i+1 < len(runes) && unicode.IsLetter(runes[i+1])
		if previousIsLetter && nextIsLetter {
			result = append(result, current)
			continue
		}

		if !inQuote {
			result = append(result, current)
			inQuote = true
			for i+1 < len(runes) && unicode.IsSpace(runes[i+1]) {
				i++
			}
			continue
		}

		for len(result) > 0 && unicode.IsSpace(result[len(result)-1]) {
			result = result[:len(result)-1]
		}
		result = append(result, current)
		inQuote = false
	}

	return string(result)
}

func fixArticles(text string) string {
	words := strings.Fields(text)
	for i := 0; i < len(words)-1; i++ {
		if strings.EqualFold(words[i], "a") {
			next := []rune(words[i+1])
			if len(next) == 0 {
				continue
			}
			first := unicode.ToLower(next[0])
			if strings.ContainsRune("aeiouh", first) {
				if words[i] == "A" {
					words[i] = "An"
				} else {
					words[i] = "an"
				}
			}
		}
	}
	return strings.Join(words, " ")
}
