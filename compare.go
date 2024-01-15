package piscine

func Compare(a, b string) int {
	aSliced := []rune(a)
	bSliced := []rune(b)
	var outcome int

	for i := 0; i < len(aSliced); i++ {
		// comparing ascii values

		if aSliced[i] > bSliced[i] { // if A > B	return 1
			// fmt.Println("a letter is: ", aSliced[i])
			outcome = 1
			return outcome
		} else if aSliced[i] < bSliced[i] { // if A < B	return -1
			// fmt.Println("b letter is: ", bSliced[i])
			outcome = -1
			return outcome
		} else { // if A == B	return 0
			// fmt.Println("a letter is:", int(aSliced[i]), string(aSliced[i]))
			// fmt.Println("b letter is:", int(bSliced[i]), string(bSliced[i]))
			if len(aSliced) > len(bSliced) { // if A is longer by indexes	return 1
				outcome = 1
				return outcome
			} else if len(aSliced) < len(bSliced) { // if B is longer by indexes	return 1
				outcome = 1
				return outcome
			} else {
				outcome = 0
				return outcome
			}
		}
	}
	return outcome
}
