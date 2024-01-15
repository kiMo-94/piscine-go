package main

import "fmt"

func main() {
	fmt.Println(Compare("Hello!", "Hello!"))
	fmt.Println(Compare("Salut!", "lut!"))
	fmt.Println(Compare("Ola!", "Ol"))
}

// function that compares two strings lexicographically. It returns an integer value that indicates the relationship between the two strings
// returns 1, 0 or -1, depending on relationshiop:

// If the two strings are equal, the function returns 0.
// If the first string is lexicographically less than the second string, the function returns a negative value.
// If the first string is lexicographically greater than the second string, the function returns a positive value.

// Example
// Z : A  >>   1			also: 	Z (90) : A (65) 	a (97) : A (65) >>		if first is bigger > 1
// W : W  >>   0
// A : Z  >>  -1			also: 	A (65) : Z (90) 	A (65) : a (97)			if second is bigger > -1

// How to:

/*
convert strings into a slicec
assign slice to a stringSliced var
create a loop that goes thgrough each letter of a string
	inside a loop, compare two letters
		check ascii value of a
		check ascii value of b
		if a > b	return 1		if int(var1[i]) > int(var2[i])
		if a < b	return -1		if int(var1[i]) < int(var2[i])
		if a == b	return 0		if int(var1[i]) == int(var2[i])	*/

func Compare(a, b string) int {
	aSliced := []rune(a)
	bSliced := []rune(b)
	var outcome int

	for i := 0; i < len(aSliced); i++ {
		// comparing ascii values

		if aSliced[i] > bSliced[i] { // if A > B	return 1
			// fmt.Println("a letter is: ", aSliced[i])
			outcome = 1
			return outcome
		} else if aSliced[i] < bSliced[i] { // if A < B	return -1
			// fmt.Println("b letter is: ", bSliced[i])
			outcome = -1
			return outcome
		} else { // if A == B	return 0
			// fmt.Println("a letter is:", int(aSliced[i]), string(aSliced[i]))
			// fmt.Println("b letter is:", int(bSliced[i]), string(bSliced[i]))
			if len(aSliced) > len(bSliced) { // if A is longer by indexes	return 1
				outcome = 1
				return outcome
			} else if len(aSliced) < len(bSliced) { // if B is longer by indexes	return 1
				outcome = 1
				return outcome
			} else {
				outcome = 0
				return outcome
			}
		}
	}
	return outcome
}
