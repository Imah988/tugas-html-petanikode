package main
import "fmt"

func perkenalan(nama string, jurusan string) {
    fmt.Println("Halo, saya", nama)
    fmt.Println("Jurusan:", jurusan)
}

func main() {
    perkenalan("Nurul Syaimah", "Sistem Informasi")
}
