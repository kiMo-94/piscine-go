package main

import "fmt"

func main() {
	fmt.Println(ToLower("Hello! How are you?"))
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
