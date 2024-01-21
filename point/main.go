package main

import (
	"github.com/01-edu/z01"
)

func setPoint(ptr *point) {
	ptr.x = 42
	ptr.y = 21
}

type point struct {
	x int
	y int
}

func main() {
	points := point{}

	setPoint(&points)

	message1 := "x = "
	message2 := ", y = "
	message3 := "\n"
	finalMessage := message1 + intToString(points.x) + message2 + intToString(points.y) + message3

	for _, char := range finalMessage {
		z01.PrintRune(char)
	}
}

func intToString(nb int) string {
	result1 := ""
	result2 := ""
	if nb < 0 {
		return ""
	}
	for nb > 0 {
		result1 += string('0' + (nb % 10))
		nb /= 10
	}
	for i := len(result1) - 1; i >= 0; i-- {
		result2 += string(result1[i])
	}
	return result2
}

/*

type student struct {
	name string
	age int
}

changeName(pointer *student, name string) {

}

func main () {
	chris := student {}
	chris.name = "chris"
	chris.age = 30

	changeName(&chris, "Kamil")
}


*/
