package piscine

// func main() {
// 	z01.PrintRune(NRune("Hello!", 3))
// 	z01.PrintRune(NRune("Salut!", 2))
// 	z01.PrintRune(NRune("Bye!", -1))
// 	z01.PrintRune(NRune("Bye!", 5))
// 	z01.PrintRune(NRune("Ola!", 4))
// 	z01.PrintRune('\n')
// }

func NRune(s string, n int) rune {
	sSlice := []rune(s)

	if n > len(sSlice) || n < 0 {
		return 0
	} else {
		if n == 0 {
			return sSlice[n]
		} else {
			return sSlice[n-1]
		}
	}
}
