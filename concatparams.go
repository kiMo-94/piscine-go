package piscine

// func main() {
// 	test := []string{"Hello", "how", "are", "you?"}
// 	fmt.Println(ConcatParams(test))
// }

func ConcatParams(args []string) string {
	newString := ""
	nextLine := "\n"

	for i := 0; i < len(args); i++ {
		newString += args[i]
		if i != len(args)-1 {
			newString += nextLine
		} else {
			break
		}

	}
	return newString
	// fmt.Println(newRunes)
}
