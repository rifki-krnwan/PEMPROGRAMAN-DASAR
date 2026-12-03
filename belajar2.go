
package main

import "fmt"

func main() {
	// Deklarasi variabel dengan tipe data
	var usia int = 25
	var tinggi float32 = 175.5
	var nama string = "Golang"
	var aktif bool = true

	// Deklarasi variabel menggunakan :=
	pesan := `Halo,
Ini adalah teks
dengan banyak baris.`

	namaBelajar := "Belajar Golang"
	umur := 20
	lulus := true

	// Variabel tanpa nilai awal
	var angka int

	// Konversi tipe data
	var x int = 10
	var y float64 = float64(x)

	// Menampilkan semua variabel
	fmt.Println("Usia:", usia)
	fmt.Println("Tinggi:", tinggi)
	fmt.Println("Nama:", nama)
	fmt.Println("Aktif:", aktif)

	fmt.Println("\nPesan:")
	fmt.Println(pesan)

	fmt.Println("\nNama Belajar:", namaBelajar)
	fmt.Println("Umur:", umur)
	fmt.Println("Lulus:", lulus)

	fmt.Println("\nNilai angka:", angka)
	fmt.Println("Nilai x:", x)
	fmt.Println("Nilai y:", y)
}
