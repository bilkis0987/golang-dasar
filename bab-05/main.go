package main
import "fmt"

//kostanta
func main() {
	//kostanta tanpa data type 
	const pi = 3.14
	fmt.Println(pi)
	//kostanta dengan data type
	const umur int = 30
	fmt.Println(umur)
	//grup kostanta
	const (
		firstName = "John"
		lastName  = "Doe"
	)
	fmt.Println(firstName, lastName)
	//keyword iota adalah predeclared identifier yang digunakan untuk membuat kostanta bertipe numerik yang nilainya bertambah secara otomatis
	const (
		a = iota //0
		b        //1
		c        //2
	)
	fmt.Println(a, b, c)
}