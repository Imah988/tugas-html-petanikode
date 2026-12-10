package main
import "fmt"
func main() {
    nama := "Imah"
    pNama := &nama
    fmt.Println("Nilai nama:", nama)
    fmt.Println("Alamat nama:", pNama)
    fmt.Println("Nilai dari pointer:", *pNama)
}
