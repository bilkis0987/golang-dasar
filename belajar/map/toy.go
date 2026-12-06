package main

import (
	"fmt"
	"strings"
)

func main() {
	tokoKomponen := map[string]int{
		"esp32":        75000,
		"oled-display": 35000,
		"relay-module": 25000,
	}

	cekBarang := true 
	var namaBarang string
	
	for cekBarang {
		
		
		fmt.Println("masukan barang yang anda cari")
		fmt.Scan(&namaBarang)

		namaBarang = strings.ToLower(namaBarang)

		harga, ada := tokoKomponen[namaBarang]

	if ada {
		fmt.Printf("Barang ketemu! Harga %s adalah Rp%d \n", namaBarang,  harga)
		} else {
			fmt.Printf("Maaf, barang %s tidak tersedia di toko", namaBarang)
		}
	
		var confirm string
		fmt.Println("apakah anda ingin mencari barang lainnya ? (y/n)")
		fmt.Scan(&confirm)
		if confirm == "y" {
			fmt.Println("lanjut mencari...")
		} else if (confirm == "n") {
			fmt.Println("terima kasih!")
			break
		} else  {
			fmt.Println("Input tidak dikenali, program berhenti.")
			break
		}
	}
}
