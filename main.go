package main

import (
	"fmt"
	"os"
	"strings"
    "strconv"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Println("Usage: go run . <sample-file> <result-file>")
		return
	}

	sampleFile := os.Args[1]
	resultFile := os.Args[2]

	// Read the sample file
	data, err := os.ReadFile(sampleFile)
	if err != nil {
		fmt.Println("Error reading file:", err)
		return
	}

	// Convert file data to text
	text := string(data)
	// Apply (up) rule
	text = applyUp(text)
    // Apply (low) rule
    text = applyLow(text)
    // Apply (cap) rule
    text = applyCap(text)
    // Apply (hex) rule
    text = applyHex(text)
    // Apply (bin) rule
    text = applyBin(text)

	text = applyUpN(text)

	text = applyLowN(text)

	text = applyCapN(text)

	text = formartPanctuation(text)

	text = applyAtoAn(text)

	// Write to result file
	err = os.WriteFile(resultFile, []byte(text), 0644)
	if err != nil {
		fmt.Println("Error writing file:", err)
		return
	}

	fmt.Println("Text successfully written to result file.")
}

func applyUp(text string) string {
	words := strings.Fields(text)

	for i := 0; i < len(words); i++ {
		if words[i] == "(up)" && i > 0 {
			words[i-1] = strings.ToUpper(words[i-1])
			words = append(words[:i], words[i+1:]...)
			i--
		}
	}

	return strings.Join(words, " ")
}

func applyLow(text string) string {
	words := strings.Fields(text)

	for i := 0; i < len(words); i++ {
		if words[i] == "(low)" && i > 0 {
			words[i-1] = strings.ToLower(words[i-1])
			words = append(words[:i], words[i+1:]...)
			i-- // adjust index after removal
		}
	}

	return strings.Join(words, " ")
}

func applyCap(text string) string {
	words := strings.Fields(text)

	for i := 0; i < len(words); i++ {
		if words[i] == "(cap)" && i > 0 {
			// Capitalize all words before it
			for j := i - 1; j >= 0; j-- {
				words[j] = strings.Title(words[j])
			}
			// Remove the (cap) marker
			words = append(words[:i], words[i+1:]...)
			i--
		}
	}

	return strings.Join(words, " ")
}

func applyHex(text string) string {
	words := strings.Fields(text)

	for i := 0; i < len(words); i++ {
		if words[i] == "(hex)" && i > 0 {
			hexStr := words[i-1]
			// Convert hex to decimal
			num, err := strconv.ParseInt(hexStr, 16, 64)
			if err == nil {
				words[i-1] = fmt.Sprintf("%d", num)
			}
			// Remove the (hex) marker
			words = append(words[:i], words[i+1:]...)
			i--
		}
	}

	return strings.Join(words, " ")
}

func applyBin(text string) string {
	words := strings.Fields(text)

	for i := 0; i < len(words); i++ {
		if words[i] == "(bin)" && i > 0 {
			binStr := words[i-1]

			// Convert binary to decimal
			num, err := strconv.ParseInt(binStr, 2, 64)
			if err == nil {
				words[i-1] = fmt.Sprintf("%d", num)
			}

			// Remove the (bin) marker
			words = append(words[:i], words[i+1:]...)
			i--
		}
	}

	return strings.Join(words, " ")
}

func applyUpN(text string) string {
	words := strings.Fields(text)

	for i := 0; i < len(words); i++ {
		if strings.HasPrefix(words[i], "(up,") && strings.HasSuffix(words[i], ")") && i > 0 {
			numStr := strings.TrimSuffix(strings.TrimPrefix(words[i], "(up,"), ")")

			n, err := strconv.Atoi(numStr)
			if err != nil {
				continue 
			}

			for j := i - 1; j >= 0 && n > 0; j-- {
				words[j] = strings.ToUpper(words[j])
				n--
			}

			words = append(words[:i], words[i+1:]...)
			i--
		}
	}

	return strings.Join(words, " ")
}

func applyLowN(text string) string {
	words := strings.Fields(text)

	for i := 0; i < len(words); i++ {
		if strings.HasPrefix(words[i], "(low,") && strings.HasSuffix(words[i], ")") && i > 0 {
			numStr := strings.TrimSuffix(strings.TrimPrefix(words[i], "(low,"), ")")

			n, err := strconv.Atoi(numStr)
			if err != nil {
				continue 
			}

			for j := i - 1; j >= 0 && n > 0; j-- {
				words[j] = strings.ToLower(words[j])
				n--
			}

			words = append(words[:i], words[i+1:]...)
			i--
		}
	}

	return strings.Join(words, " ")
}

func applyCapN(text string) string {
	words := strings.Fields(text)

	for i := 0; i < len(words); i++ {
		if strings.HasPrefix(words[i], "(cap,") && strings.HasSuffix(words[i], ")") && i > 0 {
			numStr := strings.TrimSuffix(strings.TrimPrefix(words[i], "(cap,"), ")")

			n, err := strconv.Atoi(numStr)
			if err != nil {
				continue 
			}

			for j := i - 1; j >= 0 && n > 0; j-- {
				words[j] = strings.Title(words[j])
				n--
			}

			words = append(words[:i], words[i+1:]...)
			i--
		}
	}

	return strings.Join(words, " ")
}

func formartPanctuation(text string) string {
	words := strings.Fields(text)

	for i := 0; i < len(words); i++ {
		word := words[i]

		if word == "'" && i+2 < len(words) && words[i+2] == "'" {
			words[i] = "'" + words[i+1] + "'"
			words = append(words[:i+1], words[i+3:]...)
			i--
			continue
		}

		if word == "." || word == "," || word == "!" || word == "?" || word == ":" || word == ";" {
			if i > 0 {
				words[i-1] = words[i-1] + word

				words = append(words[:i], words[i+1:]...)
				i--
			}
		}

		if word == "..." || word == "!?" || word == "!!" {
			if i > 0 {
				words[i-1] = words[i-1] + word
				words = append(words[:i], words[i+1:]...)
				i--
			
			}
		}		
	}

	return strings.Join(words, " ")
}

func applyAtoAn(text string) string {
	words := strings.Fields(text)

	for i := 0; i < len(words)-1; i++ {
		current := words[i]
		next := strings.ToLower(words[i+1])

		if current == "a" || current == "A" {
			firstChar := next[0]

			if firstChar == 'a' || firstChar == 'e' || firstChar == 'i' ||
				firstChar == 'o' || firstChar == 'u' || firstChar == 'h' {

				if current == "A" {
					words[i] = "An"
				} else {
					words[i] = "an"
				}

			}
		}
	}
	return strings.Join(words, " ")
}
