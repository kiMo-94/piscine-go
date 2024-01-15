package main

import "fmt"

func main() {
	fmt.Println(IterativePower(0, 0))
}

func IterativePower(nb int, power int) int {
	result := 1
	if power < 0 {
		// fmt.Println("test-1")
		return 0
	} else if power == 1 {
		return nb
	} else if power == 0 {
		return 1
	}
	if nb == 0 {
		// fmt.Println("test-2")
		return 0
	} else if nb == 1 {
		// fmt.Println("test-2")
		return 1
	} else {
		for i := 1; i <= power; i++ {
			// fmt.Println("test-3")
			result = result * nb
			if i >= power {
				return result
			}
		}
		return result
	}
}
