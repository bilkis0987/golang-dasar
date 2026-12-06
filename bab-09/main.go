package main
import "fmt"

func ubah(x int) {
    x = 100
}

func main() {
    a := 10
    ubah(a)
    fmt.Println(a) // Tetap 10

		//pointer default new
		angka := new(int)
		*angka = 50
		fmt.Println(*angka) // Output: 50
}

// func ubah(x *int) {
//     *x = 100
// }

// func main() {
//     a := 10
//     ubah(&a)
//     fmt.Println(a) // Jadi 100
// }


