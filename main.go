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

	data, err := os.ReadFile(sampleFile)
	if err != nil {
		fmt.Println("Error reading file:", err)
		return
	}

	text := string(data)
	text = Toupper(text)
	text = Tolower(text)
	text = Tocap(text)
	text = Hexadecimal(text)
	text = Binary(text)
	text = TolowerN(text)
	text = ToupperN(text)
	text = TitleN(text)
	text = Punctuation(text)
	text = applyAtoAn(text)

	err = os.WriteFile(resultFile, []byte(text), 0644)
	if err != nil {
		fmt.Println("Error writing file:", err)
		return
	}

	fmt.Println("Done")
}
func Toupper(text string) string {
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
func Tolower( text string) string{
	words := strings.Fields(text)
	for i := 1; i < len(words); i++{
		if words[i] == "(low)" {
			words [i-1] = strings.ToLower(words[i-1])
			words[i]=""
		}
	}	
	return strings.Join(words, " ")
}
func Tocap(text string) string {
	words := strings.Fields(text)
	for i := 1; i < len(words); i++{
		if words[i] == "(cap)" {
			words [i-1] = strings.Title(words[i-1])
			words[i]=""
		}
	}
	return strings.Join(words, " ")
}
func Hexadecimal(text string) string {
	words := strings.Fields(text)
	for i := 1; i <len(words); i++ {
		if words[i] == "(hex)"{
			decimal, err := strconv.ParseInt(words[i-1], 16, 64)
			if err == nil {
				words [i-1] = strconv.FormatInt(decimal, 10)
			}
			words[i] = ""
		}
	}
	return strings.Join(words, " ")
}
func Binary (text string) string {
	words := strings.Fields(text)
	for i:=1; i < len(words); i++ {
		if words[i] == "(bin)"{
			decimal, err := strconv.ParseInt(words[i-1], 2, 64)
			if err == nil{
				words[i-1]= strconv.FormatInt(decimal, 10)
			}
			words[i] = ""
		}
	}
	return strings.Join(words, " ")
}
func TolowerN(text string) string {
	words := strings.Fields(text)

	for i := 0; i < len(words); i++ {
		// detect "(low,"
		if words[i] == "(low," && i+1 < len(words) {

			// read number from next word "2)"
			nStr := strings.TrimRight(words[i+1], ")")
			num, err := strconv.Atoi(nStr)
			if err != nil {
				continue
			}

			// lowercase previous N words
			for j := 1; j <= num && i-j >= 0; j++ {
				words[i-j] = strings.ToLower(words[i-j])
			}

			// remove "(low," and "2)"
			words[i] = ""
			words[i+1] = ""
		}
	}

	return strings.Join(words, " ")
}
func ToupperN(text string) string {
	words := strings.Fields(text)
	for i := 0; i < len(words); i++ {
		if words[i] == "(up," && i+1 < len(words) {
			nStr := strings.TrimRight(words[i+1], ")")
			num, err := strconv.Atoi(nStr)
			if err != nil {
				continue
			}
			for j := 1; j <= num && i-j >= 0; j++ {
				words[i-j] = strings.ToUpper(words[i-j])
			}
			words[i] = ""
			words [i+1] = ""
		}
	}
	return strings.Join(words, " ")
}
func TitleN(text string) string {
	words := strings.Fields(text)
	for i := 0; i < len(words);i++ {
		if words[i] == "(cap," && i+1 < len(words) {
			nStr := strings.TrimRight(words[i+1], ")")
			num, err := strconv.Atoi(nStr)
			if err != nil {
				continue
			}
			for j := 1; j <= num && i-j >= 0; j++ {
				words[i-j] = strings.Title(words[i-j])
			}
			words[i] = ""
			words[i+1] = ""
		}
	}
	return strings.Join(words, " ")
}
func Punctuation(text string) string {
		text = strings.ReplaceAll(text, " .", ". ")
		text = strings.ReplaceAll(text, ". ", ". ")
		text = strings.ReplaceAll(text, " . ", ". ")
		text = strings.ReplaceAll(text, ". ", ".")
		text = strings.ReplaceAll(text, " .", ".")


		text = strings.ReplaceAll(text, " ,", ", ")
		text = strings.ReplaceAll(text, ", ", ", ")
		text = strings.ReplaceAll(text, " , ", ", ")
		text = strings.ReplaceAll(text, ", ", ",")
		text = strings.ReplaceAll(text, " ,", ",")

		text = strings.ReplaceAll(text, " ;", "; ")
		text = strings.ReplaceAll(text, "; ", "; ")
		text = strings.ReplaceAll(text, " ; ", "; ")
		text = strings.ReplaceAll(text, "; ", ";")
		text = strings.ReplaceAll(text, " ;", ";")

		text = strings.ReplaceAll(text, " :", ": ")
		text = strings.ReplaceAll(text, ": ", ": ")
		text = strings.ReplaceAll(text, " : ", ": ")
		text = strings.ReplaceAll(text, ": ", ":")
		text = strings.ReplaceAll(text, " :", ":")

		text = strings.ReplaceAll(text, " ?", "? ")
		text = strings.ReplaceAll(text, "? ", "? ")
		text = strings.ReplaceAll(text, " ? ", "? ")
		text = strings.ReplaceAll(text, "? ", "?")
		text = strings.ReplaceAll(text, " ?", "?")

		text = strings.ReplaceAll(text, " !", "! ")
		text = strings.ReplaceAll(text, "! ", "! ")
		text = strings.ReplaceAll(text, " ! ", "! ")
		text = strings.ReplaceAll(text, "! ", "!")
		text = strings.ReplaceAll(text, " !", "!")

		text = strings.ReplaceAll(text, ". . .", "...")
		text = strings.ReplaceAll(text, "! !", "!!")
		text = strings.ReplaceAll(text, "! ?", "!?")

		text = strings.ReplaceAll(text, " '", "' ")
		text = strings.ReplaceAll(text, "' ", "' ")
		text = strings.ReplaceAll(text, " ' ", "' ")
		text = strings.ReplaceAll(text, "' ", "'")
		text = strings.ReplaceAll(text, " '", "'")
	
		text = strings.Join(strings.Fields(text), " ")
		return text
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
