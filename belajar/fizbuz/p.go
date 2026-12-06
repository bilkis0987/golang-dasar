package main

import "fmt"

func main() {
	var fizbuz, fiz, buz, biasa int

	for index := 0; index <= 100; index++ {
		switch {
		case index%15 == 0:
			fmt.Println(index, "fizbuz")
			fizbuz++
		case index%3 == 0:
			fmt.Println(index, "fiz")
			fiz++
		case index%5 == 0:
			fmt.Println(index, "buzz")
			buz++
		default:
			fmt.Println(index)
			biasa++
		}
	}

	fmt.Printf("fizbuz: %d angka\n", fizbuz)
	fmt.Printf("fiz: %d angka\n", fiz)
	fmt.Printf("buz: %d angka\n", buz)
	fmt.Printf("asli: %d angka\n", biasa)
}