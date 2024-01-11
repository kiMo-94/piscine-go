package piscine

import "fmt"

func PrintStr(s string) {
	// Accessing individual characters by index
	// Note that Go uses zero-based indexing
	charAtIndex := s[0] // Accessing the first character 'H'
	fmt.Println(charAtIndex)

	// Iterating through the string and printing each character
	for i := 0; i < len(s); i++ {
		fmt.Printf("%c", s[i])
	}
}
