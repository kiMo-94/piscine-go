package piscine

func LastRune(s string) rune {
	sSlice := []rune(s)
	runeToPrint := ' '

	for i := len(sSlice) - 1; i >= len(sSlice)-2; i-- {
		runeToPrint = sSlice[n-1]
		return runeToPrint
	}
	return runeToPrint
}
