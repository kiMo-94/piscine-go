package piscine

// func main() {
// 	fmt.Println(IsPrintable("Hello"))
// 	fmt.Println(IsPrintable("Hello\n"))
// }

func IsPrintable(s string) bool {
	sSliced := []rune(s)
	var outcome bool
	if s == "" {
		return true
	}

	for i := 0; i < len(s); i++ {
		// printable charatcers in ascii
		if sSliced[i] > 31 && sSliced[i] < 127 { //
			outcome = true
		} else {
			outcome = false
			return outcome
		}
	}
	return outcome
}
