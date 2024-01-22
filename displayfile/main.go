package main

import (
	"fmt"
	"os"
)

func main() {
	file, err := os.Open("quest8.txt")
	args := os.Args[1:]

	if len(args) == 0 {
		fmt.Println("File name missing")
		return
	} else if len(args) > 1 {
		fmt.Println("Too many arguments")
	} else if err != nil {
		fmt.Printf("The mistake is: %v\n", err.Error())
	}

	arr := make([]byte, 34)

	file.Read(arr)
	// fmt.Println(string(arr))
}

/*
file, err := os.Open("sample.txt")

if err != nil {
	fmt.Printf("the mistake is: %v\n", err.Error())
}

fmt.Println(file.Stat())

arr := make([]byte, 6)

file.Read(arr)

fmt.Println(string(arr))

file.Close()

*/
