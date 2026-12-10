package main
import "fmt"
func main() {
    var matkul [3]string = [3]string{"Algoritma", "Basis Data", "Pemrograman"}
    fmt.Println("Array:", matkul)

    hobi := []string{"Membaca", "Coding"}
    fmt.Println("Slice:", hobi)

    biodata := map[string]string{"nama": "Nurul Syaimah", "jurusan": "Sistem Informasi"}
    fmt.Println("Map:", biodata)
}
