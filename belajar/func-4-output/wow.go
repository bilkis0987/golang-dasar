package main

import "fmt"

func main() {
	var angka1, angka2 int
	fmt.Print("masukan angka pertama :")
	fmt.Scan(&angka1)
	fmt.Print("masukan angka kedua :")
	fmt.Scan(&angka2)
	jumblah, kurang, kali, bagi := hitung(angka1, angka2)

  fmt.Println("hasil jumblah " , jumblah)
  fmt.Println("hasil kurang " , kurang)
  fmt.Println("hasil kali " , kali)
  fmt.Println("hasil bagi " , bagi)
}

func hitung(a, b int) (int, int, int, int) {
	hasil1 := a + b
	hasil2 := a - b
	hasil3 := a * b
	hasil4 := a / b

	return hasil1, hasil2, hasil3, hasil4
} 