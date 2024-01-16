package piscine

// func main() {
// 	fmt.Println(ToUpper("Hello! How are you?"))
// 	// fmt.Println(ToUpper("What's this 4?"))
// 	// fmt.Println(ToUpper("Whatsthis4"))
// }

func ToUpper(s string) string {
	sSliced := []rune(s)
	newString := ""
	newStringSliced := []rune(newString)

	for i := 0; i < len(s); i++ {
		// lowercase
		if sSliced[i] > 64 && sSliced[i] < 91 { // if it's outside ascii lowercase alphabet values
			sSliced[i] = sSliced[i] + 32
			// fmt.Println(string(sSliced[i]))
			newStringSliced = append(newStringSliced, sSliced[i])
		}
	}
	return string(sSliced)
}
