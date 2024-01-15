package piscine

// func main() {
// 	arg1 := 20
// 	fmt.Println(Fibonacci(arg1))
// }

func Fibonacci(index int) int {
	if index == 0 || index == 1 {
		return index
	} else if index < 0 {
		return -1
	} else {
		return Fibonacci(index-1) + Fibonacci(index-2)
	}
}
