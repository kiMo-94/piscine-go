package piscine

// func main() {
// 	fmt.Println(IsUpper("HELLO"))
// 	fmt.Println(IsUpper("HELLO!"))
// }

func IsUpper(s string) bool {
	sSliced := []rune(s)
	for i := 0; i < len(s); i++ {
		if sSliced[i] > 64 && sSliced[i] < 91 && i == len(sSliced)-1 { // if it's outside ascii uppercase alphabet values
			return true
		}
	}
	return false
}
