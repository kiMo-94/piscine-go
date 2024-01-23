package piscine

// func main() {
// 	a1 := []string{"Hello", "how", "are", "you"}
// 	a2 := []string{"This", "is", "4", "you"}

// 	result1 := Any(IsNumeric, a1)
// 	result2 := Any(IsNumeric, a2)

// 	fmt.Println(result1)
// 	fmt.Println(result2)
// }

func Any(f func(string) bool, a []string) bool {
	var boolArray []bool
	// var result bool

	for i := 0; i <= len(a)-1; i++ {
		boolArray = append(boolArray, f(a[i]))
		// fmt.Println(boolArray)
	}

	for _, value := range boolArray {
		if value == true {
			return true
		}
	}
	return false
}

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

// var i int = 2

// func IsPrime(nb int) bool {

// 	fmt.Printf("i is: %v\n", i)
// 	// corner cases
// 	if nb == 0 || nb == 1 {
// 		i = 2
// 		return false

// 		// Checking Prime
// 	} else if nb == i {
// 		i = 2
// 		return true

// 		// base cases
// 	} else if nb%i == 0 {
// 		i = 2
// 		return false
// 	}
// 	i++
// 	return IsPrime(nb)

// }
