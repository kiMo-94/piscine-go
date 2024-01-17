package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	name := os.Args
	nameConcat := ""
	for _, char := range name {
		nameConcat += char
	}

	// nameConcat = []rune(nameConcat)
	for _, char := range nameConcat {
		z01.PrintRune(char)
	}
}
