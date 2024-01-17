package piscine

import (
	"github.com/01-edu/z01"
)

// func main() {
// 	PrintNbrInOrder(321)
// 	PrintNbrInOrder(0)
// 	PrintNbrInOrder(321)
// }

func PrintNbrInOrder(n int) {
	if n < 0 {
		return
	} else if n == 0 {
		z01.PrintRune('0')
	}

	var result []string
	for n > 0 {
		mod := string('0' + (n % 10))
		result = (append(result, mod))
		n = n / 10
	}

	// fmt.Println(result)
	a := ""
	for _, char := range result {
		a = a + char
	}

	for _, char := range a {
		z01.PrintRune(char)
	}
}
