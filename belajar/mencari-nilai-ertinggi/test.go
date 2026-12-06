package main

import "fmt"

func main() {
	// mencari nilai tertinggi dari sebuah slice
	nilaiUjian  := []int{70, 85, 53, 74, 65, 12,55, 77, 100 }
	nilaiTertinggi := nilaiUjian[0]

	// for i := 0 ; i < len(nilaiUjian); i++ {
	// 	if nilaiUjian[i] < nilaiTertinggi {
	// 		nilaiTertinggi = nilaiUjian[i]
	// 	}
	// }

	for _, nilai := range nilaiUjian{
		if nilai > nilaiTertinggi {
			nilaiTertinggi = nilai
		}
	}
	fmt.Println("nilai tertinggi ",  nilaiTertinggi)
}