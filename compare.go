package piscine

// func main() {
// 	fmt.Println(Compare("Hello!", "Hello!"))
// 	fmt.Println(Compare("Salut!", "lut!"))
// 	fmt.Println(Compare("Ola!", "Ol"))
// 	fmt.Println(Compare("MNUJ=g_VR*\\qd", "Mye*sns{j P%@"))
// }

/*
function that compares two strings lexicographically. It returns an integer value that indicates the relationship between the two strings
returns 1, 0 or -1, depending on relationshiop:
package piscine

// func main() {
// 	fmt.Println(Compare("Hello!", "Hello!"))
// 	fmt.Println(Compare("Salut!", "lut!"))
// 	fmt.Println(Compare("Ola!", "Ol"))
// 	fmt.Println(Compare("MNUJ=g_VR*\\qd", "Mye*sns{j P%@"))
// }

/*
function that compares two strings lexicographically. It returns an integer value that indicates the relationship between the two strings
returns 1, 0 or -1, depending on relationshiop:

Example
Z : A  >>   1			also: 	Z (90) : A (65) 	a (97) : A (65) >>		if first is bigger > 1
W : W  >>   0
A : Z  >>  -1			also: 	A (65) : Z (90) 	A (65) : a (97)			if second is bigger > -1
Example
Z : A  >>   1			also: 	Z (90) : A (65) 	a (97) : A (65) >>		if first is bigger > 1
W : W  >>   0
A : Z  >>  -1			also: 	A (65) : Z (90) 	A (65) : a (97)			if second is bigger > -1

Equation
	if a > b	return 1		if var1[i] > var2[i]
	if a < b	return -1		if var1[i] < var2[i]
	if a == b	return 0		if var1[i] == var2[i]

How to:
Equation
	if a > b	return 1		if var1[i] > var2[i]
	if a < b	return -1		if var1[i] < var2[i]
	if a == b	return 0		if var1[i] == var2[i]

How to:

convert strings into slices
convert strings into slices
assign slice to a stringSliced var
create a loop that goes thgrough each letter of each string as long as there are letters
the loop should go for as long as (len(var1) && len(var2))
create a loop that goes thgrough each letter of each string as long as there are letters
the loop should go for as long as (len(var1) && len(var2))
	inside a loop, compare two letters
		if a > b	return 1		if var1[i] > var2[i]
		if a < b	return -1		if var1[i] < var2[i]

after loop, at this point, the letters are the same in both strings. whichever is a longer string, has greater ascii value
	compare length of both strings
		if a > b	return 1		if len(var1) > len(var2)
		if a < b	return -1		if len(var1) < len(var2)

if matching strings from the loop are the same length, return 0
*/
		if a > b	return 1		if var1[i] > var2[i]
		if a < b	return -1		if var1[i] < var2[i]

after loop, at this point, the letters are the same in both strings. whichever is a longer string, has greater ascii value
	compare length of both strings
		if a > b	return 1		if len(var1) > len(var2)
		if a < b	return -1		if len(var1) < len(var2)

if matching strings from the loop are the same length, return 0
*/

func Compare(a, b string) int {
	aSliced := []rune(a)
	bSliced := []rune(b)

	for i := 0; i < len(aSliced) && i < len(bSliced); i++ {
	for i := 0; i < len(aSliced) && i < len(bSliced); i++ {
		// comparing ascii values
		if aSliced[i] > bSliced[i] {
			return 1
		} else if aSliced[i] < bSliced[i] {
			return -1
		}
	} // if not returned 1 or -1, the letters are equal

	// If the loop completes, check the lengths of aSliced and bSliced
	if len(aSliced) > len(bSliced) {
		return 1 // if a is longer at that point, it means it's greater
	} else if len(aSliced) < len(bSliced) {
		return -1
	}

	// If the lengths are also equal, the strings are equal
	return 0
}
