package piscine

// func main() {
// 	s := "Hello 78 World!    4455 /"
// 	nb := AlphaCount(s)
// 	fmt.Println(nb)
// }

func AlphaCount(s string) int {
	sSliced := []rune(s)
	counter := 0
	for i := 0; i < len(sSliced); i++ {
		if (sSliced[i] > 64 && sSliced[i] < 91) || (sSliced[i] > 96 && sSliced[i] < 123) { // if it's outside ascii alphabet values
			counter++
			// fmt.Println("sSliced:", string(sSliced[i]))
			// fmt.Println("test-1 ++")
			// fmt.Println("counter:", counter)
			// fmt.Println()
		}

		if i == len(sSliced)-1 {
			// fmt.Println("test-1 exit")
			return counter
		}
	}
	return counter
}
