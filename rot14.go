package piscine

// import "github.com/01-edu/z01"

// func main() {
// 	result := Rot14("Hello! How are You?")
// 	result2 := Rot14("45TolN6uJkwrm")
// 	result3 := Rot14(" S2oyv vR q u") // == " a2cmj jF e i" instead of " G2cmj jF e i"

// 	for _, r := range result {
// 		z01.PrintRune(r)
// 	}
// 	z01.PrintRune('\n')

// 	for _, r := range result2 {
// 		z01.PrintRune(r)
// 	}
// 	z01.PrintRune('\n')

// 	for _, r := range result3 {
// 		z01.PrintRune(r)
// 	}
// 	z01.PrintRune('\n')
// }

func Rot14(s string) string {
	result := ""
	for _, char := range s {
		// fmt.Printf("char is: %v\n", string(rune(char)))
		// fmt.Printf("result before adding is: %v\n", result)
		if (char >= 65 && char <= 90) || (char >= 97 && char <= 122) {
			// if (char >= 110 && char <= 122) || (char >= 78 && char <= 90) {
			if ((char >= 97 && char <= 122) && char+14 > 122) || ((char >= 65 && char <= 90) && (char+14 > 90)) {
				result += string((rune(char) - 12))
			} else {
				result += string((rune(char) + 14))
			}

			// fmt.Printf("result after adding is: %v\n", result)
		} else {
			result += string(char)
		}
	}
	// should get "Vszzc! Vck ofs Mci?""
	return result
}
