// package main

// import "fmt"

// func ubahSkor(s int) {
// 	s = 100
// }

// func main() { 
// 	var skor int = 10; 
// 	ubahSkor(skor)
// 	fmt.Println(skor) 
// }

// Secara standar, bahasa Go itu menganut prinsip Pass by Value. Artinya, kalau kamu mengirim variabel ke dalam fungsi, yang dikirim itu cuma salinan (fotokopi) nilainya saja, bukan variabel aslinya.
// Tanda & (Ampersand) ➡️ Digunakan untuk mencari alamat memori dari sebuah variabel. (Sama seperti yang kamu lakukan di fmt.Scan(&angka)).

// Tanda * (Asterisk/Bintang) ➡️ Punya dua arti tergantung posisi:

// Jika di tipe data (*int), artinya variabel itu menampung alamat memori milik data berjenis integer.

// Jika di dalam kode operasi (*s = 100), artinya kita sedang mengisi/mengubah nilai asli langsung ke alamat memori yang ditunjuk.



package main

import "fmt"

func ubahSkor(s *int) {
	*s = 100
}

func main() { 
	var skor int = 10; 
	ubahSkor(&skor)
	fmt.Println(skor) 
}
