package main

import (
	"fmt"
)

/*
*********** Zero values **************
0 for numeric types,
false for the boolean type, and
"" (the empty string) for strings.

*/

func Compact(ptr *[]string) int {
	arrSize := 0
	for _, char := range *ptr {
		if !( /*char == 0 || char == false ||*/ char == "") {
			fmt.Printf("char is: %v\n", char)

			arrSize++
			fmt.Printf("arrSize is: %v\n", arrSize)
		}
	}
	return arrSize
}

var N int = 6

func main() {
	a := make([]string, N)
	a[0] = "a"
	a[2] = "b"
	a[4] = "c"

	for _, v := range a {
		fmt.Println(v)
	}

	fmt.Println("Size after compacting:", Compact(&a))

	for _, v := range a {
		fmt.Println(v)
	}
}
