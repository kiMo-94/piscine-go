package piscine

// import "fmt"

func Swap(a *int, b *int) {
	var c int = *a
	// fmt.Println("C is: %v", c)

	var d int = *b
	// fmt.Println("D is: %v", d)

	*a = d
	// fmt.Println("*A is: %v", *a)

	*b = c
	// fmt.Println("*B is: %v", *b)
}
