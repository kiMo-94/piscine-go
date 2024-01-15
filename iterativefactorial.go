package piscine

// import "fmt"

// func main() {
// 	arg := 21
// 	fmt.Println(IterativeFactorial(arg))
// }

func IterativeFactorial(nb int) int {
	if nb < 0 || nb > 20 { // || nb%1 != 0 >>  negative or decimal (if remainder of modulo 1 is not 0 >>   )
		return 0
	}
	result := 1
	for i := 1; i <= nb; i++ {
		result *= i

		if i >= nb {
			return result
		}
	}
	return result

	return result
}
