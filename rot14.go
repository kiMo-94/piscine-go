package piscine

// func main() {
// 	result := Rot14("Hello! How are You?")

// 	for _, r := range result {
// 		z01.PrintRune(r)
// 	}
// 	z01.PrintRune('\n')
// }

func Rot14(s string) string {
	result := ""
	for _, char := range s {
		char += 14
		result += string((rune(char) + 14))
	}
	return result
}
