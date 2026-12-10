package main
import "fmt"

type Mahasiswa struct {
    Nama string
    NIM string
    Jurusan string
}

func main() {
    mhs := Mahasiswa{Nama: "Nurul Syaimah", NIM: "D0426013", Jurusan: "Sistem Informasi"}
    fmt.Println("Nama:", mhs.Nama)
    fmt.Println("NIM:", mhs.NIM)
    fmt.Println("Jurusan:", mhs.Jurusan)
}
