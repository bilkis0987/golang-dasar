package main

import "fmt"

//variabel di luar function disebut variabel global
var globalVar = "Ini adalah variabel global"

func main() {
	//variabel dengan keyword
	var nama string = "Belajar Golang"
	fmt.Println(nama)
	//dengan type inference
	var umur = 18
	fmt.Println(umur)
	// dengan short declaration
	alamat := "Malang"
	fmt.Println(alamat)
	//multi variable declaration
	var a, b, c = 1, 2, 3
	//tanpa keyword var
	// a, b, c := 1, 2, 3
	fmt.Println(a, b, c)
	//mengganti nilai variabel
	a, b, c = 4, 5, 6
	fmt.Println(a, b, c)
	//print variabel global
	fmt.Println(globalVar)
}