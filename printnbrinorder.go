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

	// initialise variable as an empty string
	var result string

	// keep modulo'ing the number input variable n to get teh remainder
	for n > 0 {
		mod := string('0' + (n % 10)) // store remainder in a mod and convert to a string		>> n%10 = 	321%10 = 1 		>	 	32%10 = 2 	>	3%10 = 0
		result = result + mod         // store the first digit in the result string		on each iteration, concat (add) first string with next and keep repeating >> "1">"12">"123"
		n = n / 10                    // divide n by 10 to reduce the n tenfold 		>> 321/10 = 32 	  > 	32/10 = 3	 > 		2/10 = 0
	}

	for _, char := range result {
		z01.PrintRune(char)
	}
}
