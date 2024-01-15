<<<<<<< HEAD
package main

import (
	"github.com/01-edu/z01"
)

func main() {
	z01.PrintRune(FirstRune("Hello!"))
	z01.PrintRune(FirstRune("Salut!"))
	z01.PrintRune(FirstRune("Ola!"))
	z01.PrintRune('\n')
}
=======
package piscine
>>>>>>> e7460f65e895d2267432f40fa73f0e1494e05ae6

func FirstRune(s string) rune {
	sSlice := []rune(s)
	runeToPrint := ' '

	for i := 0; i <= 1; i++ {
		runeToPrint = sSlice[i]
		return runeToPrint
	}
	return runeToPrint
}
