package piscine

// func main() {
// 	arg := 4
// 	fmt.Println(RecursiveFactorial(arg))
// }

func RecursiveFactorial(nb int) int {
	if nb < 0 || nb > 20 {
		// fmt.Println("test-1")
		return 0
	} else if nb == 1 || nb == 0 {
		return 1
	} else {
		// fmt.Println("nb is:", nb)
		return nb * RecursiveFactorial(nb-1)
	}
	return nb
}
