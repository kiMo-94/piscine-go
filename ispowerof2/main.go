/*

Write a program that determines if a given number is a power of 2. A number n is a power of 2 if it meets the following condition: n = 2 m where m is another integer number.

For example, 4 = 2 2 or 16 = 2 4 are power of 2 numbers while 24 is not.

This program must print true if the given number is a power of 2, otherwise it has to print false.

If there is more than one or no argument, the program should print nothing.

When there is only one argument, it will always be a positive valid int.

*/

package main

import (
	"os"
	"strconv"

	"github.com/01-edu/z01"
)

func main() {
	args := os.Args[1:]
	arr := []int{}
	for _, arg := range args {
		// fmt.Printf("arg is: %v", arg)
		abc, _ := strconv.Atoi(arg)
		arr = append(arr, abc)
	}
	IsPowerOf2(arr)

	// fmt.Printf("arguments are: %v", arr)
}

func IsPowerOf2(arr []int) {
	boolT, boolF := "true", "false"
	if arr[0] == 1 {
		for _, char := range boolT {
			// fmt.Printf("arr[i] is: %v\n", arr[0])
			z01.PrintRune(char)
		}
		// z01.PrintRune('\n')
	}
	for arr[0] > 1 {

		if arr[0]%2 == 0 {
			// fmt.Printf("test1\n")
			arr[0] = arr[0] / 2
			// fmt.Printf("arr[0] is: %v\n", arr[0])
		} else {
			// fmt.Printf("test2\n")
			for _, char := range boolF {
				// fmt.Printf("arr[i] is: %v\n", arr[0])
				z01.PrintRune(char)
			}
			break
		}
		if arr[0] == 1 {
			// fmt.Printf("test3\n")
			for _, char := range boolT {
				// fmt.Printf("arr[i] is: %v\n", arr[0])
				z01.PrintRune(char)
			}
			// z01.PrintRune('\n')
		}

	}
}

/*
func recursivePower(nb int, power int) int {
	if power == 0 {
		return 1
	}
	if power < 0 {
		return 0
	} else {
		return nb * recursivePower(nb, power-1)
	}
}
*/
