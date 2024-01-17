package main

import (
	"fmt"
)

func main() {
	fmt.Println(Capitalize("Hello! How are you? How+are+things+4you?"))
}

func Capitalize(s string) string {
	var capitalized bool = true
	var result string

	s = ToLower(s)

	for _, char := range s {
		if capitalized == true {
			result += ToUpper(string(char))
			capitalized = false
		} else {
			result += string(char)
		}
		if !((char > 64 && char < 91) || (char > 96 && char < 123) || (char > 47 && char < 58)) { // if it's outside ascii alphabet values
			capitalized = true
		}
	}
	return result
}

func ToLower(s string) string {
	sSliced := []rune(s)
	newString := ""
	newStringSliced := []rune(newString)

	for i := 0; i < len(s); i++ {
		// lowercase
		if sSliced[i] > 64 && sSliced[i] < 91 { // if it's outside ascii lowercase alphabet values
			sSliced[i] = sSliced[i] + 32
			// fmt.Println(string(sSliced[i]))
			newStringSliced = append(newStringSliced, sSliced[i])
		}
	}
	return string(sSliced)
}

func ToUpper(s string) string {
	sSliced := []rune(s)
	newString := ""
	newStringSliced := []rune(newString)

	for i := 0; i < len(s); i++ {
		// lowercase
		if sSliced[i] > 96 && sSliced[i] < 123 { // if it's outside ascii uppercase alphabet values
			sSliced[i] = sSliced[i] - 32
			// fmt.Println(string(sSliced[i]))
			newStringSliced = append(newStringSliced, sSliced[i])
		}
	}
	return string(sSliced)
}
