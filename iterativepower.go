package piscine

// func main() {
// 	fmt.Println(IterativePower(0, 0))
// }

func IterativePower(nb int, power int) int {
	result := 1
	if power < 0 || nb == 0 {
		return 0
	} else if power == 1 {
		return nb
	} else if power == 0 || nb == 1 {
		return 1
	} else {
		for i := 1; i <= power; i++ {
			result = result * nb
			if i >= power {
				return result
			}
		}
		return result
	}
}
