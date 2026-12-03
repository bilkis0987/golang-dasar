package main

import "fmt"
//operator di golang
	func main() {
		a := 10
		b := 3
		fmt.Println(a + b) // Output: 13
		fmt.Println(a % b) // Output: 1
		fmt.Println(a - b) // Output: 7
		fmt.Println(a * b) // Output: 30
		fmt.Println(a / b) // Output: 3
		//operator perbandingan
		fmt.Println(a == b) // Output: false
		fmt.Println(a != b) // Output: true
		fmt.Println(a > b) // Output: true
		fmt.Println(a < b) // Output: false
		fmt.Println(a >= b) // Output: true
		fmt.Println(a <= b) // Output: false
		//operator logika
		fmt.Println(a > 5 && b < 5) // Output: true
		fmt.Println(a > 5 || b < 5) // Output: true
		fmt.Println(!(a > 5)) // Output: false
	}