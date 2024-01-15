package piscine

// import "fmt"

// func main() {
// 	fmt.Println(IterativePower(4, 3))
// }

func IterativePower(nb int, power int) int {
	result := 1
	if power < 0 {
		// fmt.Println("test-1")
		return 0
	} else if nb == 0 {
		// fmt.Println("test-2")
		return 0
	} else if nb == 1 {
		// fmt.Println("test-2")
		return nb
	} else {
		for i := 1; i <= power; i++ {
			// fmt.Println("test-3")
			result = result * nb
			if i >= power {
				return result
			}
		}
		return result
	}
}
