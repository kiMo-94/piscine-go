package piscine

import (
	"piscine"
)

// func main() {
// 	tab1 := []string{"Hello", "how", "are", "you"}
// 	tab2 := []string{"This", "1", "is", "4", "you"}
// 	tab3 := []string{"vvdmljvbawdmt", "xdnuobbwseaae", "mljyuzpklxzta", "mjjypeohtqlyp", "cgninfiobnbxf", "itzjbdvpwzhpq", "jparjycntvnpb", "mipkhvkeyfzup"}
// 	tab4 := []string{"DSFGSDFSDF", "SDFGSVDSVBGJGHJ", "4ERFRSD", "SVFSDSDFS", "SFGSFDBHGJH", "QWEWEWTRYUY", "CVNBMNCXZ"}
// 	tab5 := []string{"hdhorspbucpbn", "cqcnrdayxvfiw", "kopqmjxvokutu", "pajdjcavkqsdr", "xhgeecouuzqwy", "ovpqtkhcymnrc", "kcgrefuryigms", "mmeddtcfngvvf"}

// 	answer1 := CountIf(piscine.IsNumeric, tab1)
// 	answer2 := CountIf(piscine.IsNumeric, tab2)
// 	answer3 := CountIf(piscine.IsLower, tab3)
// 	answer4 := CountIf(piscine.IsUpper, tab4)
// 	answer5 := CountIf(piscine.IsLower, tab5)

// 	fmt.Println(answer1)
// 	fmt.Println(answer2)
// 	fmt.Println(answer3)
// 	fmt.Println(answer4)
// 	fmt.Println(answer5)
// }

func CountIf(f func(string) bool, tab []string) int {
	isTrue := piscine.Any(f, tab)
	counter := 0
	if isTrue {
		for i := 0; i < len(tab); i++ {
			// counter = index + 1
			if f(tab[i]) {
				// fmt.Printf("string is: %v\n", tab[i])
				counter++
			}
		}
		return counter
	}
	return counter
}
