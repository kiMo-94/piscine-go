package piscine

func StrRev(s string) string {
	runes := []byte(s)

	sFinalised := " "

	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {

		runes[i], runes[j] = runes[j], runes[i]

		sFinalised = string(runes)

		if j == 0 {
			return sFinalised
		} else {
		}
	}
	return sFinalised
}
