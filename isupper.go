package piscine

// func main() {
// 	fmt.Println(IsUpper("HELLO"))
// 	fmt.Println(IsUpper("HELLO!"))
// 	fmt.Println(IsUpper("J;G>+Dh@*tP:A"))
// }

func IsUpper(s string) bool {
	sSliced := []rune(s)
	var outcome bool
	for i := 0; i < len(s); i++ {
		if sSliced[i] > 64 && sSliced[i] < 91 { // if it's outside ascii uppercase alphabet values
			// fmt.Println("letter:", string(sSliced[i]))
			outcome = true
		} else {
			outcome = false
			return outcome
		}
	}
	return outcome
}
