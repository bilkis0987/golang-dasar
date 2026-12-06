package main

import "fmt"

//fungsi dengan return value
func main() {
	//fungsi dengan return value
	fmt.Println("Hasil penjumlahan 10 + 10 =", penjumlahan(10, 10))
	fmt.Println("Hasil pengurangan 10 - 5 =", pengurangan(10, 5))
	fmt.Println("Hasil perkalian 10 * 5 =", perkalian(10, 5))
	fmt.Println("Hasil pembagian 10 / 5 =", pembagian(10, 5))
	fmt.Println("Hasil penjumlahan 10 + 10 (dengan return bernama) =", penjumlahan2(10, 10))
	fmt.Println("Hasil penjumlahan 10 + 10 (dengan function as value) =", penjumlahan3(10, 10))
}
//fungsi penjumlahan
func penjumlahan(a int, b int) int {
	return a + b
}

//fungsi pengurangan
func pengurangan(a int, b int) int {
	return a - b
}

//fungsi perkalian
func perkalian(a int, b int) int {
	return a * b
}

//fungsi pembagian
func pembagian(a int, b int) int {
	return a / b
}

//fungsi dengan return bernama
func penjumlahan2(a int, b int) (hasil int) {
	hasil = a + b
	return
}

//fungsi di dalam fungsi (function as value)
func penjumlahan3(a int, b int) int {
	//fungsi di dalam fungsi
	penjumlahan := func(a int, b int) int {
		return a + b
	}
	return penjumlahan(a, b)
}