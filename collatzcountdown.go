/*
Start with a positive integer.
If the number is even, divide it by 2.
If the number is odd, multiply it by 3 and add 1.
Repeat the process with the resulting number.
The conjecture suggests that, no matter which positive integer you start with, you will eventually reach the number 1 by repeatedly applying these rules. For example:

Starting with 6:
6 (even) -> 3 (odd) -> 10 (even) -> 5 (odd) -> 16 (even) -> 8 (even) -> 4 (even) -> 2 (even) -> 1

*/

// package main

// import (
// 	"fmt"
// )

// func main() {
// 	steps := CollatzCountdown(12)
// 	steps1 := CollatzCountdown(9)
// 	steps2 := CollatzCountdown(3)
// 	steps3 := CollatzCountdown(17)

// 	fmt.Println(steps)
// 	fmt.Println(steps1)
// 	fmt.Println(steps2)
// 	fmt.Println(steps3)
// }

package piscine

var counter int = 0

// 12 > 6 > 3 > 10 > 5 > 16 > 8 > 4 > 2 > 1
func CollatzCountdown(start int) int {
	var newCounter int = 0
	if start == 1 {
		newCounter = counter
		counter = 0
		return newCounter
	} else if start <= 0 {
		return -1
	}
	counter++
	if start%2 == 0 {
		// fmt.Printf("----counter is: %v\n", counter)
		// fmt.Printf("----int is: %v\n", start/2)

		return CollatzCountdown((start / 2))
	} else if start%2 == 1 {
		// fmt.Printf("counter is: %v\n", counter)
		// fmt.Printf("int is: %v\n", start*3+1)
		return CollatzCountdown((start * 3) + 1)
	}
	return counter
}

/*
And its output :

$ go run .
9
$

*/
