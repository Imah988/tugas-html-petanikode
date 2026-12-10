package main
import "fmt"
func main() {
    nilai := 85
    if nilai >= 80 {
        fmt.Println("Nilai:", nilai)
        fmt.Println("Keterangan: Lulus, Bagus!")
    } else {
        fmt.Println("Nilai:", nilai)
        fmt.Println("Keterangan: Belum Lulus")
    }

    switch nilai {
    case 85:
        fmt.Println("Grade: A")
    default:
        fmt.Println("Grade: Lainnya")
    }
}
