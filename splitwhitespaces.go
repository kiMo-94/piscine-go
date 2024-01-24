package piscine

// func main() {
// 	fmt.Printf("%#v\n", SplitWhiteSpaces("Hello how are you?"))
// 	fmt.Printf("%#v\n", SplitWhiteSpaces(":RSEdPeQy}a ` qmmm.yu%)15u% z)6m]EWHKf  f xTJ/]BJM2k{BL K_z6\\Nuj]?L\\s >'YT^?du\\}Ge= 3fw\"V[E>~'f1R *sk(NmF1c?1r1"))
// 	// []string{":RSEdPeQy}a", "`", "qmmm.yu%)15u%", "z)6m]EWHKf", "f", "xTJ/]BJM2k{BL", "K_z6\\Nuj]?L\\s", ">'YT^?du\\}Ge=", "3fw\"V[E>~'f1R", "*sk(NmF1c?1r1"}
// }
/*
H+ello	h+ow	a+re	y+ou
"H" "e"
*/

func SplitWhiteSpaces(s string) []string {
	var sSlice []string
	var nextWord bool = false
	wordCounter := 0

	for index, char := range s {
		if (index == 0 || nextWord) && !(string(char) == " ") {
			sSlice = append(sSlice, string(char))
			wordCounter++
			nextWord = false
		} else if string(char) == " " || string(char) == "	" || string(char) == "\n" {
			nextWord = true
		} else {
			sSlice[wordCounter-1] += string(char)
		}
	}
	return sSlice
}
