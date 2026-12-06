package main

import "fmt"

func main() {

	var baris int = 5

	for i := 0; i < baris; i++ {
		for j := 0; j < i ; j++{
			fmt.Print("*")
		}
		fmt.Println()
	}
}