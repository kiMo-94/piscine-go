package piscine

// func main() {
// 	tab1 := []string{"Hello", "how", "are", "you"}
// 	tab2 := []string{"This", "1", "is", "4", "you"}
// 	answer1 := CountIf(IsNumeric, tab1)
// 	answer2 := CountIf(IsNumeric, tab2)
// 	fmt.Println(answer1)
// 	fmt.Println(answer2)
// }

func CountIf(f func(string) bool, tab []string) int {
	str1 := Any(f, tab)
	counter := 0
	isNum := true
	if str1 {
		for _, str2 := range tab {
			for _, char := range str2 {
				if char > 47 && char < 58 && isNum {
					counter++
					isNum = false
					// fmt.Printf("string is: %v\n", str2)
					// fmt.Printf("char in string is: %v\n", char)
					// fmt.Printf("counter is: %v\n", counter)
				}
			}
			isNum = true
		}
		return counter
	}
	return 0
}

// func Any(f func(string) bool, a []string) bool {
// 	var boolArray []bool
// 	// var result bool

// 	for i := 0; i <= len(a)-1; i++ {
// 		boolArray = append(boolArray, f(a[i]))
// 		// fmt.Println(boolArray)
// 	}

// 	for _, value := range boolArray {
// 		if value == true {
// 			return true
// 		}
// 	}
// 	return false
// }

// func IsNumeric(s string) bool {
// 	sSliced := []rune(s)
// 	var trueBool int = 0
// 	if s == "" {
// 		return false
// 	}

// 	for _, char := range sSliced {
// 		if char > 47 && char < 58 {
// 			// fmt.Println(char)
// 			trueBool += 1
// 		}
// 	}

// 	if trueBool > 0 {
// 		trueBool = 0
// 		return true
// 	}
// 	return false
// }
