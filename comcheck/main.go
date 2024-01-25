package main

import (
	"fmt"
	"os"
)

func main() {
	args := os.Args[1:]
	for _, char := range args {
		if char == "galaxy" || char == "01" || char == "galaxy 01" {
			fmt.Println("Alert!!!")
			break
		}
	}
}
