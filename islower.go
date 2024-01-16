package piscine

// func main() {
// 	fmt.Println(piscine.IsAlpha("Hello! How are you?"))
// 	fmt.Println(piscine.IsAlpha("HelloHowareyou"))
// 	fmt.Println(piscine.IsAlpha("What's this 4?"))
// 	fmt.Println(piscine.IsAlpha("Whatsthis4"))
// }

func IsLower(s string) bool {
	sSliced := []rune(s)
	var outcome bool
	for i := 0; i < len(s); i++ {
		// CAPS
		if sSliced[i] > 96 && sSliced[i] < 123 { // if it's outside ascii uppercase alphabet values
			// fmt.Println("letter:", string(sSliced[i]))
			outcome = true
		} else {
			outcome = false
			return outcome
		}
	}
	return outcome
}
