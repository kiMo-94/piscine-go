package main

import (
	"fmt"
)

func main() {
	fmt.Printf("%#v\n", SplitWhiteSpaces("Hello how are you?"))
}

func SplitWhiteSpaces(s string) []string {
	var sSlice []string
	var nextWord bool = false
	var wordCounter int = 0

	for index, char := range s {
		if index == 0 || nextWord == true {
			sSlice = append(sSlice, string(char))
			wordCounter++
			nextWord = false
		} else if string(char) == " " || string(char) == "	" || string(char) == "\n" {
			nextWord = true
		} else {
			sSlice[wordCounter-1] += string(char)
		}
	}
	return sSlice
}
