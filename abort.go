package piscine

import (
	"piscine"
)

// func main() {
// 	middle := Abort(2, 3, 8, 5, 7)
// 	fmt.Println(middle)

// 	// Abort(1891136648499304799, -809260274735471131, -241621129180370117, -885702783003011086, -7678783938137608034) == -241621129180370117 instead of -809260274735471131
// }

func Abort(a, b, c, d, e int) int {
	arr := []int{a, b, c, d, e}
	medianA := 0
	medianB := 0
	var medianFinal int

	if !(piscine.IsSorted(f, arr)) {
		// fmt.Printf("Not sorted")
		for i := 0; i < len(arr)-1; i++ {
			for j := 0; j < len(arr)-i-1; j++ {
				if arr[j] > arr[j+1] {
					// Swap digits
					arr[j], arr[j+1] = arr[j+1], arr[j]
				}
			}
		}
	}
	// fmt.Printf("Sorted!")
	for i := 0; i < len(arr); i++ {
		if len(arr)-1%2 == 0 && i == (len(arr)-1)/2 {
			medianA = arr[i]
			medianB = arr[i+1]
			medianFinal = medianA + medianB
		} else if len(arr)-1%2 != 0 && i == (len(arr)-1)/2 {
			medianFinal = arr[i]
		}
	}

	return medianFinal
}

func f(a, b int) int {
	return a - b
}
