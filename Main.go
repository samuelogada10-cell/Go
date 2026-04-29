package main

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

func AnA(txt string) string {
	word := strings.Fields(txt)

	for i := 0; i < len(word)-1; i++ {
		vowels := strings.ContainsAny(string(word[i+1][0]), "aeiouAEIOU")

		if word[i] == "a" && vowels {
			word[i] = "an"
		} else if word[i] == "A" && vowels {
			word[i] = "An"
		} else if word[i] == "an" && !vowels {
			word[i] = "a"
		} else if word[i] == "An" && !vowels {
			word[i] = "A"
		}
	}

	return strings.Join(word, " ")
}

func poun(s string) string {
	reg1 := regexp.MustCompile(`\s*([,.;:?!]+)\s*`)
	s = reg1.ReplaceAllString(s, "$1 ")

	return strings.Join(strings.Fields(s), " ")
}

func qoute(s string) string {
	reg1 := regexp.MustCompile(`"\s*(.*?)\s*"`)
	s = reg1.ReplaceAllString(s, "\"$1\"")

	reg2 := regexp.MustCompile(`'\s*(.*?)\s*'`)
	s = reg2.ReplaceAllString(s, "'$1'")

	return strings.Join(strings.Fields(s), " ")
}

func Join(text string) string {
	word := strings.Split(text, "\n")

	for i := range word {
		word[i] = poun(word[i])
		word[i] = qoute(word[i])
		word[i] = AnA(word[i])
	}

	return strings.Join(word, "\n")
}

func main() {
	hexVal := "1E"
	dectohex, _ := strconv.ParseInt(hexVal, 16, 64)
	fmt.Printf("Hex %s to Dec: %d\n", hexVal, dectohex)

	binVal := "1101"
	dectobin, _ := strconv.ParseInt(binVal, 2, 64)
	fmt.Printf("Bin %s to Dec: %d\n", binVal, dectobin)

	text := `This is a apple .
He said " hello world "`
	fmt.Println(Join(text))
}
