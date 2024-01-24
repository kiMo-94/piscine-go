package main

import (
	"fmt"
)

func main() {
	middle := Abort(2, 3, 8, 5, 7)
	fmt.Println(middle)
}

func Abort(a, b, c, d, e int) int {
	arr := []int{a, b, c, d, e}
	medianA := 0
	medianB := 0
	var medianFinal int
	for i := 0; i < len(arr); i++ {
		if len(arr)-1%2 == 0 && i == (len(arr)-1)/2 {
			medianA = arr[i]
			medianB = arr[i+1]
			medianFinal = medianA + medianB
		} else if len(arr)-1%2 != 0 && i == (len(arr)-1)/2 {
			medianFinal = arr[i]
		}
	}
	return medianFinal
}
