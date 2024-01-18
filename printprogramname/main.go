package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	args := os.Args
	name := args[0]

	for _, char := range name {
		z01.PrintRune(char)
	}
	z01.PrintRune('\n')
}

// func main() {
// 	name := os.Args[0]
// 	nameSliced := []rune(name)

// 	fmt.Println(name)
// 	fmt.Println(os.Args)
// 	fmt.Println(os.Args)
// 	fmt.Println(len(os.Args))

// 	for i := len(nameSliced) - 2; i > 0; i++ {
// 		if nameSliced[i] == '\\' || nameSliced[i] == '/' {
// 		}
// 		if name[i] > '.' {
// 			z01.PrintRune(nameSliced[i])
// 		}
// 	}

// }

// var nameConcat rune
// for _, char := range name {
// 	nameConcat += char
// }

// // nameConcat = []rune(nameConcat)
// for _, char := range nameConcat {
// 	z01.PrintRune(char)
// }

// }
