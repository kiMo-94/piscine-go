package piscine

// import "fmt"

func IterativeFactorial(nb int) int {
	result := 1
	for i := 1; i <= nb; i++ {
		result = result * i
		// fmt.Println("result is: %v", result)

		if i >= nb {
			return result
		}
	}
	return result
}
