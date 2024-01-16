/*
The Index() function returns the index value of the first
occurrence of a substring in the original string,
otherwise it returns -1 if the substring is not present in the original string.

if substring present >> 1index value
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

func Index(s string, toFind string) int {
	sSliced := []rune(s)
	toFindSliced := []rune(toFind)

	if len(sSliced) < 1 || len(toFindSliced) < 1 {
		return 0
	} else {
		for i := 0; i < len(sSliced) && i < len(toFindSliced); i++ {
			// fmt.Println("sSliced[i] is", string(sSliced[i]))
			// fmt.Println("toFindSliced[i] is", string(toFindSliced[0]))
			if sSliced[i] == toFindSliced[i] {
				// fmt.Println("sSliced == toFind")
				return i
			}
		}
		return -1
	}
}
