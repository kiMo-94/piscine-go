package piscine

func DivMod(a int, b int, div *int, mod *int) {
	var c int = a / b
	*div = c

	var d int = a % b

	*mod = d
}
