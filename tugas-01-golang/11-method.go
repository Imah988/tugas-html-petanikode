package main
import "fmt"

type Mahasiswa struct {
    Nama string
    Jurusan string
}

func (m Mahasiswa) Perkenalan() {
    fmt.Println("Halo, saya", m.Nama)
    fmt.Println("Jurusan:", m.Jurusan)
}

func main() {
    mhs := Mahasiswa{Nama: "Nurul Syaimah", Jurusan: "Sistem Informasi"}
    mhs.Perkenalan()
}
