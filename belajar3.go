
package main

import "fmt"

// Variabel global
var versi = "1.0.0"

func main() {
	// Deklarasi variabel dengan tipe data
	var nama string = "Golang"
	var umur int = 25
	var status bool
	var kota = "Jakarta"

	// Deklarasi menggunakan :=
	judul := "Belajar Golang"
	nilai := 90

	// Deklarasi beberapa variabel sekaligus
	var a, b, c int = 1, 2, 3
	x, y, z := "A", "B", "C"

	// Mengubah nilai variabel
	var jumlah int = 10
	jumlah = 15

	// Menampilkan hasil
	fmt.Println("Nama:", nama)
	fmt.Println("Umur:", umur)
	fmt.Println("Status:", status)
	fmt.Println("Kota:", kota)

	fmt.Println("Judul:", judul)
	fmt.Println("Nilai:", nilai)

	fmt.Println("A:", a)
	fmt.Println("B:", b)
	fmt.Println("C:", c)

	fmt.Println("X:", x)
	fmt.Println("Y:", y)
	fmt.Println("Z:", z)

	fmt.Println("Jumlah:", jumlah)
	fmt.Println("Versi:", versi)
}
