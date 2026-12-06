package main
import "fmt"

//method
type Mahasiswa struct {
	Nama  string
	Umur  int
	Aktif bool
}
func main() {
    mhs := Mahasiswa{Nama: "bilkis", Umur: 18}
    mhs.Perkenalan()
}

func (m Mahasiswa) Perkenalan() {
		fmt.Println("Halo, nama saya", m.Nama, "dan umur saya", m.Umur)
}