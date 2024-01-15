package piscine

// func main() {
// 	fmt.Println(RecursivePower(1, 1))
// }

func RecursivePower(nb int, power int) int {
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
		// fmt.Println("nb is:", nb)
		return nb * RecursivePower(nb, power-1)
	}
	return nb
}
