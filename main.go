package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"unicode"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Println("Usage: go run main.go <input_file> <output_file>")
		return
	}

	inputFile := os.Args[1]
	outputFile := os.Args[2]

	data, err := os.ReadFile(inputFile)
	if err != nil {
		fmt.Println("Error reading input file:", err)
		return
	}

	text := string(data)
	words := strings.Fields(text)

	// Apply transformations
	words = handleCommands(words)
	result := strings.Join(words, " ")
	result = formatPunctuation(result)
	result = fixQuotes(result)
	result = fixArticles(result)

	err = os.WriteFile(outputFile, []byte(result), 0644)
	if err != nil {
		fmt.Println("Error writing output file:", err)
		return
	}
}

func handleCommands(words []string) []string {
	for i := 0; i < len(words); i++ {
		switch words[i] {

		case "(hex)":
			if i > 0 {
				if val, err := strconv.ParseInt(words[i-1], 16, 64); err == nil {
					words[i-1] = strconv.Itoa(int(val))
				}
			}
			words = remove(words, i)
			i--

		case "(bin)":
			if i > 0 {
				if val, err := strconv.ParseInt(words[i-1], 2, 64); err == nil {
					words[i-1] = strconv.Itoa(int(val))
				}
			}
			words = remove(words, i)
			i--

		case "(up)":
			if i > 0 {
				words[i-1] = strings.ToUpper(words[i-1])
			}
			words = remove(words, i)
			i--

		case "(low)":
			if i > 0 {
				words[i-1] = strings.ToLower(words[i-1])
			}
			words = remove(words, i)
			i--

		case "(cap)":
			if i > 0 {
				words[i-1] = capitalize(words[i-1])
			}
			words = remove(words, i)
			i--

		default:
			if strings.HasPrefix(words[i], "(up,") ||
				strings.HasPrefix(words[i], "(low,") ||
				strings.HasPrefix(words[i], "(cap,") {

				mode := ""
				if strings.Contains(words[i], "up") {
					mode = "up"
				} else if strings.Contains(words[i], "low") {
					mode = "low"
				} else if strings.Contains(words[i], "cap") {
					mode = "cap"
				}

				if i+1 >= len(words) {
					continue
				}
				numStr := strings.TrimRight(words[i+1], ")")
				n, err := strconv.Atoi(numStr)
				if err == nil {
					start := i - n
					if start < 0 {
						start = 0
					}
					for j := start; j < i; j++ {
						switch mode {
						case "up":
							words[j] = strings.ToUpper(words[j])
						case "low":
							words[j] = strings.ToLower(words[j])
						case "cap":
							words[j] = capitalize(words[j])
						}
					}
				}

				// Remove command and number
				words = remove(words, i)
				if i < len(words) {
					words = remove(words, i)
				}
				i--
			}
		}
	}

	return words
}

func capitalize(word string) string {
	if len(word) == 0 {
		return word
	}

	runes := []rune(word)
	runes[0] = unicode.ToUpper(runes[0])
	for i := 1; i < len(runes); i++ {
		runes[i] = unicode.ToLower(runes[i])
	}

	return string(runes)
}

func remove(slice []string, i int) []string {
	return append(slice[:i], slice[i+1:]...)
}

func formatPunctuation(text string) string {
	punct := ".,!?:;"
	var result []rune
	i := 0

	for i < len(text) {
		r := rune(text[i])

		// Remove space before punctuation
		if strings.ContainsRune(punct, r) {
			if len(result) > 0 && result[len(result)-1] == ' ' {
				result = result[:len(result)-1]
			}

			result = append(result, r)

			// Always add a space after punctuation if not end of text
			if i+1 < len(text) {
				next := rune(text[i+1])

				// Avoid multiple spaces: only append if next is not space
				if next != ' ' {
					result = append(result, ' ')
				}
			}

			i++
			continue
		}

		// Collapse multiple spaces
		if r == ' ' {
			if len(result) == 0 || result[len(result)-1] == ' ' {
				i++
				continue
			}
		}

		result = append(result, r)
		i++
	}

	return strings.TrimSpace(string(result))
}

// Fix spacing around single quotes
func fixQuotes(text string) string {
	text = strings.ReplaceAll(text, " '", "'")
	text = strings.ReplaceAll(text, "' ", " '")
	return text
}

// Correct "a" → "an" before vowels/h
func fixArticles(text string) string {
	words := strings.Fields(text)

	for i := 0; i < len(words)-1; i++ {
		w := words[i]
		next := words[i+1]
		if strings.ToLower(w) == "a" && len(next) > 0 {
			first := unicode.ToLower(rune(next[0]))
			if strings.ContainsRune("aeiouh", first) {
				if unicode.IsUpper(rune(w[0])) {
					words[i] = "An"
				} else {
					words[i] = "an"
				}
			}
		}
	}

	return strings.Join(words, " ")
}
