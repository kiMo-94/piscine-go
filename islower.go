package piscine

// func main() {
// 	fmt.Println(IsLower("hello"))
// 	fmt.Println(IsLower("hello!"))
// 	fmt.Println(IsLower("Hello!"))
// 	fmt.Println(IsLower("j;g>+@*tp:A"))
// }

func IsLower(s string) bool {
	sSliced := []rune(s)
	var outcome bool
	for i := 0; i < len(s); i++ {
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
