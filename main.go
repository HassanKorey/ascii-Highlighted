package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
)

// var codes string

var	AnsiCodes = map[string]string{

		"reset":  "\033[m",
		"red":    "\033[31m",
		"green":  "\033[32m",
		"yellow": "\033[33m",
		"blue":   "\033[34m",
		"purple": "\033[35m",
		"cyan":   "\033[36m",
		"white":  "\033[37m",
	}

func main() {

	colorPtr := flag.String("color", "reset", "color to use (red, green, blue, yellow)")
	flag.Parse()



	selectedColors := strings.ToLower(*colorPtr)
	
	codes, exists := AnsiCodes[selectedColors]

	if !exists {
		codes = AnsiCodes["reset"]
	}

	args := flag.Args()

	if len(args) < 1 || len(args) > 2 {
		fmt.Println("usage: go run . --color=red <Hello> <Hello, world!> or go run . --color=red <Hello, world!>")
		return
	}

	var subString, input string

	if len(args) == 2 {
	subString = args[0]

	input = args[1]

	} else{

		subString = ""

		input = args[0]
	}

	if input == "" {
		return
	}
 
	input = strings.ReplaceAll(input, "\\n", "\n")
	colored := make([]bool, len(input))
	if subString == ""{
		for i := range colored{
			colored[i] = true
		}  
	} else {
	for i := 0; i < len(input); i++ {
		if i+len(subString) > len(input) {
			continue
		}
		if input[i:i+len(subString)] == subString {
			beforeSkip := i
			i += len(subString) - 1

			for j := beforeSkip; j < beforeSkip+len(subString); j++ {
				colored[j] = true

			}
		}
	}
}

	if IsOnlyNewLine(input) {
		for range input {
			fmt.Println()
		}
		return
	}

	content := LoadBanner("standard")

	words := strings.Split(input, "\n")

	output := drawAscii(words, content, colored, codes)

	fmt.Println(output)

}

func drawAscii(words []string, content []string, colored []bool, codes string) string{

	globalIdx := 0
	output := ""
	for i, word := range words {

		if word == "" {
			fmt.Println()
			globalIdx++
			continue
		}

		for row := 0; row < 8; row++ {

			currentLnIdx := globalIdx
			for _, char := range word {
				start := 1 + (int(char)-32)*9
				output = content[start+row]
				if colored[currentLnIdx] == true {
					output = codes + output + AnsiCodes["reset"]
					fmt.Printf("%s", output)
				} else {
					output = content[start+row]
					fmt.Printf("%s", output)
				}
				currentLnIdx++
			}
			
			fmt.Println()
		}

		globalIdx += len(word)

		if i < len(word)-1{
			globalIdx++
		}
	}
	// fmt.Print(AnsiCodes["reset"])

	return output
}

func IsOnlyNewLine(input string) bool {

	for _, char := range input {

		if char != '\n' {
			return false
		}
	}
	return true
}

func LoadBanner(style string) []string {

	filename := fmt.Sprintf("%s.%s", style, "txt")

	content, err := os.ReadFile(filename)

	if err != nil {
		fmt.Printf("expected nil, error is %v", err)
	}

	lines := strings.ReplaceAll(string(content), "\r\n", "\n")
	splittedLines := strings.Split(lines, "\n")

	return splittedLines

}
