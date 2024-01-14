package piscine

// func main() {
// 	arg := 22
// 	fmt.Println(IterativeFactorial(arg))
// }

func IterativeFactorial(nb int) int {
	if nb < 0 || nb%1 > 0 {
		// fmt.Println("test")
		return 0
	}
	result := 1
	for i := 1; i <= nb; i++ {

		// fmt.Println("original:", result)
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
