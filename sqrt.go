package main

import (
	"fmt"
)

func main() {
	fmt.Println(Sqrt(4))
	fmt.Println(Sqrt(3))
}

func Sqrt(nb int) int {
	root := 1
	for root*root <= nb { // loops going as long as root*root is less than nb
		if root*root == nb { // when reached, return root
			return root
		}
		root++ // otherwise keep looping
	}
	return 0 // indicates that the square root is not an int (float64)
}
