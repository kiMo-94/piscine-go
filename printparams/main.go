package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	args := os.Args[1:]

	for _, arg := range args {
		for _, char1 := range arg {
			z01.PrintRune(char1)
		}
		z01.PrintRune('\n')
	}
}
