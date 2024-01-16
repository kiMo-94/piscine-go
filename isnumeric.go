package piscine

// func main() {
// 	fmt.Println(IsNumeric("010203"))
// 	fmt.Println(IsNumeric("01,02,03"))
// }

func IsNumeric(s string) bool {
	sSliced := []rune(s)
	var outcome bool
	if s == "" {
		return true
	}

	for i := 0; i < len(s); i++ {
		// numbers
		if sSliced[i] > 47 && sSliced[i] < 58 { //
			outcome = true
		} else {
			outcome = false
			return outcome
		}
	}
	return outcome
}
