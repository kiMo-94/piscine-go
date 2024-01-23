package piscine

// import "github.com/01-edu/z01"

// package main

// func main() {
// 	a1 := []int{0, 1, 2, 3, 4, 5}
// 	a2 := []int{0, 2, 1, 3}

// 	result1 := IsSorted(f, a1)
// 	result2 := IsSorted(f, a2)

// 	fmt.Println(result1)
// 	fmt.Println(result2)
// }

func f(a, b int) int {
	return a - b
}

func IsSorted(f func(a, b int) int, a []int) bool {
	for i := 0; i < len(a); i++ {
		if f(a[i], a[i+1]) > 0 {
			// fmt.Printf("a[i] is: %v\n", a[i])
			// fmt.Printf("a[i+1] is: %v\n", a[i+1])
			return false
		} else if f(a[i], a[i+1]) < 0 {
			// fmt.Printf("array is: %v\n", a)
			// fmt.Printf("a[i] is: %v\n", a[i])
			// fmt.Printf("a[i+1] is: %v\n", a[i+1])
			if i >= len(a)-2 {
				return true
			}
		}
	}
	return false
}
