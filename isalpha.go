package piscine

// func main() {
// 	fmt.Println(IsAlpha("Hello! How are you?"))
// 	fmt.Println(IsAlpha("HelloHowareyou"))
// 	fmt.Println(IsAlpha("What's this 4?"))
// 	fmt.Println(IsAlpha("Whatsthis4"))
// }

func IsAlpha(s string) bool {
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
