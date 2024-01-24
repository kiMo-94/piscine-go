// package main

// import (
// 	"fmt"
// )

// func main() {
// 	a1 := []int{0, 1, 2, 3, 4, 5}
// 	a2 := []int{0, 2, 1, 3}
// 	a3 := []int{930896, 773700, 755497, 689745, 380843, -369911, -594973, -923478}

// 	result1 := IsSorted(f, a1)
// 	result2 := IsSorted(f, a2)
// 	result3 := IsSorted(f, a3)

// 	// highestNum := piscine.IterativeFactorial(19)

// 	fmt.Println(result1)
// 	fmt.Println(result2)
// 	fmt.Println(result3)
// 	// fmt.Println()
// 	// fmt.Println(highestNum)

// }

package piscine

func F(a, b int) int {
	return a - b
}

func IsSorted(F func(a, b int) int, a []int) bool {
	for i := 0; i < len(a)-1; i++ {
		//													a1 := []int{0, 1, 2, 3, 4, 5}
		//													a2 := []int{0, 2, 1, 3}
		// 													a3 := []int{930896, 773700, 755497, 689745, 380843, -369911, -594973, -923478}
		// if a > b	return 1 (positive)		4 3 2 1
		// we're checking if the set is sorted in a descending order
		if F(a[i], a[i+1]) > 0 {
			// if it detects a descending order, breaks the loop
			break
		}
		if i == len(a)-2 {
			// if loop didn't break, means all are in ascending order
			return true
		}

	}
	for i := 0; i < len(a)-1; i++ {
		// if a < b	return -1 (negative)	1 2 3 4
		// if the loop didn't return, some numbers have been ascending
		// now we're checking if the set is sorted in a descending order
		if F(a[i], a[i+1]) < 0 {
			// if detects a ascending order, returns false
			return false
		}
	}
	return true
}
