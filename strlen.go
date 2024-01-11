<<<<<<< HEAD
package piscine

func StrLen(s string) int {

	runes := []rune(s)
	var totalNo = 0

	for i := 0; i < len(runes); i++ {
		totalNo++
		if totalNo >= len(runes) {
			return totalNo
		} else {
		}
	}
	return totalNo
}
=======
package piscine

func StrLen(s string) int {

	runes := []rune(s)
	var totalNo = 0

	for i := 0; i < len(runes); i++ {
		totalNo++
		if totalNo >= len(runes) {
			return totalNo
		} else {
		}
	}
	return totalNo
}
>>>>>>> 200ff4d6a3cc6519cd12bddf86a24782336fa9ee
