/*
transform numbers in a string, into int.

- before any number, next number is -

should only return an int.

invalid input,  return 0.

never be more than one sign in a string in the tests

*/

package piscine

// func main() { //	10000 + 2000 + 300 + 40 + 5   5
// 	fmt.Println(TrimAtoi("12345"))
// 	fmt.Println(TrimAtoi("str123ing45"))
// 	fmt.Println(TrimAtoi("012 345"))
// 	fmt.Println(TrimAtoi("Hello World!"))
// 	fmt.Println(TrimAtoi("sd+x1fa2W3s4"))
// 	fmt.Println(TrimAtoi("sd-x1fa2W3s4"))
// 	fmt.Println(TrimAtoi("sdx1-fa2W3s4"))
// 	fmt.Println(TrimAtoi("sdx1+fa2W3s4"))
// }

func TrimAtoi(s string) int {
	result := 0
	length := len(s)
	counter := 0
	var negative bool
	var digitBefore bool

	for _, nonDigit := range s {
		if nonDigit < 48 || nonDigit > 57 {
			counter++
		}
	}
	for index, digit := range s {
		if digit >= 48 && digit <= 57 {
			counter++
			result = result + (int(digit-48) * RecursivePower(10, length-counter))
			digitBefore = true // if a digit happens before '-', digitBefore = true (always)
		} else if digit == '-' && digitBefore == false { // if digit didn't happen before '-', make negative true
			negative = true
		}
		if index == length-1 { // last letter
			if negative == true {
				result *= -1
			}
			return result
		}
	}
	return 0 // if no numbers present
}

func RecursivePower(nb int, power int) int {
	if power < 0 {
		return 0
	} else if power == 0 || nb == 1 || (power == 0 && nb == 0) {
		return 1
	} else if power == 1 {
		return nb
	} else {
		return nb * RecursivePower(nb, power-1)
	}
}
