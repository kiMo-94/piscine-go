package piscine

// func main() {
// 	z01.PrintRune(LastRune("Hello!"))
// 	z01.PrintRune(LastRune("Salut!"))
// 	z01.PrintRune(LastRune("Ola!"))
// 	z01.PrintRune('\n')
// }

func LastRune(s string) rune {
	sSlice := []rune(s)
	runeToPrint := ' '

	for i := len(sSlice) - 1; i >= len(sSlice)-2; i-- {

		runeToPrint = sSlice[i]
		return runeToPrint
	}
	return runeToPrint
}
