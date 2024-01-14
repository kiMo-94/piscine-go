package piscine

// import "fmt"

// func main() {
// 	arg := 24
// 	fmt.Println(IterativeFactorial(arg))
// }

func IterativeFactorial(nb int) int {
	if nb < 0 || nb%1 != 0 {
		// fmt.Println("(", nb, ") == a negative number")
		// fmt.Println("exit - invalid type")
		return 0
	}
	result := 1
	for i := 1; i <= nb; i++ {

		// fmt.Println("value:", result)
		// fmt.Println()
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
