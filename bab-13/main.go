package main
import "fmt"

type BisaBerjalan interface {
    Jalan()
}

type Manusia struct {
    Nama string
}

type Robot struct {
    Kode string
}

func (m Manusia) Jalan() {
    fmt.Println(m.Nama, "sedang berjalan")
}

func (r Robot) Jalan() {
    fmt.Println("Robot", r.Kode, "berjalan otomatis")
}

func Gerakkan(b BisaBerjalan) {
    b.Jalan()
}

func main() {
    m := Manusia{Nama: "bilkis"}
    r := Robot{Kode: "RPL-01"}

    Gerakkan(m)
    Gerakkan(r)
}

