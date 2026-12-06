package main 

import "fmt"

func main() {
//kondisional if, if else, else 
for i := 0; i < 10; i++ {
	if i%2 == 0 {
		fmt.Println(i, "adalah bilangan genap")
	} else if i%2 != 0 {
		fmt.Println(i, "adalah bilangan ganjil")
	} else {
		fmt.Println(i, "adalah bilangan nol")
	}
}
// konsional switch case
for i := 0; i < 10; i++ {
	switch i % 2 {
	case 0:
		fmt.Println(i, "adalah bilangan genap")
	case 1:
		fmt.Println(i, "adalah bilangan ganjil")
	default:
		fmt.Println(i, "adalah bilangan nol")
	}
}
}