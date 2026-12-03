
package main

import "fmt"

func main() {
	// Konstanta sederhana
	const phi = 3.14
	const aplikasi = "Belajar Golang"
	const angka = 10
	const umur int = 25

	// Deklarasi beberapa konstanta sekaligus
	const (
		satu = 1
		dua  = 2
		tiga = 3
	)

	// Menggunakan iota
	const (
		A = iota // 0
		B        // 1
		C        // 2
	)

	// Menampilkan semua konstanta
	fmt.Println("Phi:", phi)
	fmt.Println("Aplikasi:", aplikasi)
	fmt.Println("Angka:", angka)
	fmt.Println("Umur:", umur)

	fmt.Println("Satu:", satu)
	fmt.Println("Dua:", dua)
	fmt.Println("Tiga:", tiga)

	fmt.Println("A:", A)
	fmt.Println("B:", B)
	fmt.Println("C:", C)
}
