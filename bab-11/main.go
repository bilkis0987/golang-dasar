package main
import "fmt"

func main() {
	//membuat variabel dari struct
	type Mahasiswa struct {
    Nama  string
    Umur  int
    Aktif bool
}

	var mhs1 Mahasiswa
	mhs1.Nama = "Budi"
	mhs1.Umur = 20
	mhs1.Aktif = true

	fmt.Println(mhs1)

	mhs2 := Mahasiswa{
    Nama:  "Ani",
    Umur:  22,
    Aktif: false,
}
	fmt.Println("Nama:", mhs2.Nama)
	fmt.Println("Umur:", mhs2.Umur)

	//struct di dalam struct
	type Alamat struct {
		Jalan string
		Kota  string
	}

	type Mahasiswa2 struct {
		Nama   string
		Umur   int
		Alamat Alamat
	}

	mhs := Mahasiswa2{
    Nama: "Citra",
    Umur: 21,
    Alamat: Alamat{
        Kota:  "Bandung",
        Jalan: "Jl. Merdeka",
    },
}

fmt.Println(mhs.Alamat.Kota) // Output: Bandung

}
