package main
import "fmt"

type Perkenalan interface {
    Sapa()
}

type Mahasiswa struct {
    Nama string
}

func (m Mahasiswa) Sapa() {
    fmt.Println("Halo, saya", m.Nama)
}

func main() {
    var p Perkenalan = Mahasiswa{Nama: "Nurul Syaimah"}
    p.Sapa()
}
