package piscine

// import "fmt"

func IterativeFactorial(nb int) int {
	result := 1
	for i := 1; i <= nb; i++ {
		// fmt.Println("original:", result)
		result *= i
		// fmt.Println("i is:", i)
		// fmt.Println("result is:", result)
		// fmt.Println()

		if i >= nb {
			return result
		}
	}
	return result
}
