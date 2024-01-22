package piscine

// func main() {
// 	a := []int{1, 2, 3, 4, 5, 6}
// 	ForEach(piscine.PrintNbr, a)
// }

func ForEach(f func(int), a []int) {
	for i := 0; i <= len(a)-1; i++ {
		f(a[i])
	}
}

// func PrintNbr(nb int) {
// 	fmt.Println(nb)
// }
