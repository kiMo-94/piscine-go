package piscine

func FirstRune(s string) rune {
	sSlice := []rune(s)
	runeToPrint := ' '

	for i := 0; i <= 1; i++ {
		runeToPrint = sSlice[i]
		return runeToPrint
	}
	return runeToPrint
}
