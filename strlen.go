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
