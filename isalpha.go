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
		// lowercase									CAPS									numbers
		if (sSliced[i] > 96 && sSliced[i] < 123) || (sSliced[i] > 64 && sSliced[i] < 91) || (sSliced[i] > 47 && sSliced[i] < 58) { // if it's outside ascii uppercase alphabet values
			// fmt.Println("letter:", string(sSliced[i]))
			outcome = true
		} else {
			outcome = false
			return outcome
		}
	}
	return outcome
}
