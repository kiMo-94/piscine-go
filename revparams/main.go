package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	args := os.Args[1:]
	var newRunes []rune
	dash := '\n'

	for i := len(args) - 1; i >= 0; i-- {
		for _, char1 := range args[i] {
			newRunes = append(newRunes, char1)
		}
		newRunes = append(newRunes, dash)
		// fmt.Println(newRunes)
	}
	for _, char := range newRunes {
		z01.PrintRune(rune(char))
	}
}
