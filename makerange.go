package main

import "fmt"

func main() {
	fmt.Println(AppendRange(5, 10))
	fmt.Println(AppendRange(10, 5))
}

func AppendRange(min, max int) []int {
	if min >= max {
		return nil
	}

	result := make([]int, max-min)

	for i := 0; i < (max - min); i++ {
		result[i] = min + i
	}
	return result
}
