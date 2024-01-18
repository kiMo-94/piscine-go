package main

import (
	"fmt"
)

func main() {
	fmt.Println(AppendRange(5, 10))
	fmt.Println(AppendRange(10, 5))
}

func AppendRange(min, max int) []int {
	var result []int

	if min >= max {
		return nil
	}

	for i := 0; i < (max - min); i++ {
		result = append(result, min+i)
	}
	return result
}
