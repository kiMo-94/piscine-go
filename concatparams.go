package main

import (
	"fmt"
)

func main() {
	test := []string{"Hello", "how", "are", "you?"}
	fmt.Println(ConcatParams(test))
}

func ConcatParams(args []string) string {
	newString := ""
	nextLine := "\n"

	for i := 0; i < len(args); i++ {
		newString += args[i]
		newString += nextLine
	}
	return newString
	// fmt.Println(newRunes)
}
