/*
The Index() function returns the index value of the first
occurrence of a substring in the original string,
otherwise it returns -1 if the substring is not present in the original string.

if substring present >> index value
if no substring >> -1
*/

package piscine

// func main() {
// 	fmt.Println(Index("Hello!", "l"))
// 	fmt.Println(Index("Salut!", "alu"))
// 	fmt.Println(Index("Ola!", "hOl"))
// 	fmt.Println(Index("!*£&^£$£##'[]][]", ""))
// 	fmt.Println(Index("pu\"j{4\"v0K=2J", "vDn9cx($v=_!g"))

// }

//

func Index(s string, toFind string) int {
	// if toFind is an empty string
	if toFind == "" || s == "" {
		return 0
	}

	for i := 0; i <= len(s)-len(toFind); i++ {
		if s[i:i+len(toFind)] == toFind { // slices the string to check for toFind inside it
			return i
		}
	}
	return -1
}
