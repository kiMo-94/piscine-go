package piscine

import (
	"fmt"
)

// func main() {
// 	a := []int{1, 2, 3, 4, 5, 6}
// 	result := Map(IsPrime, a)
// 	fmt.Println(result)
// }

func Map(f func(int) bool, a []int) []bool {
	var boolArray []bool

	for i := 0; i <= len(a)-1; i++ {
		boolArray = append(boolArray, f(a[i]))
		fmt.Println(boolArray)
	}
	return boolArray
}

// var i int = 2

// func IsPrime(nb int) bool {

// 	fmt.Printf("i is: %v\n", i)
// 	// corner cases
// 	if nb == 0 || nb == 1 {
// 		i = 2
// 		return false

// 		// Checking Prime
// 	} else if nb == i {
// 		i = 2
// 		return true

// 		// base cases
// 	} else if nb%i == 0 {
// 		i = 2
// 		return false
// 	}
// 	i++
// 	return IsPrime(nb)

// }
