
package main

import "fmt"

// 1. Fungsi tanpa parameter
func sapa() {
	fmt.Println("Halo dari fungsi!")
}

// 2. Fungsi dengan parameter
func halo(nama string) {
	fmt.Println("Halo", nama)
}

// 3. Fungsi dengan dua parameter
func tambah(a, b int) {
	fmt.Println("Hasil:", a+b)
}

// 4. Fungsi dengan nilai return
func kali(a, b int) int {
	return a * b
}

// 5. Fungsi dengan multiple return
func hitung(a, b int) (int, int) {
	return a + b, a * b
}

// 6. Fungsi dengan named return
func bagi(a, b int) (hasil int) {
	hasil = a / b
	return
}

func main() {
	// Memanggil fungsi tanpa parameter
	fmt.Println("1. Fungsi Sapa:")
	sapa()

	// Memanggil fungsi dengan parameter
	fmt.Println("\n2. Fungsi Halo:")
	halo("Golang")

	// Memanggil fungsi tambah
	fmt.Println("\n3. Fungsi Tambah:")
	tambah(5, 3)

	// Memanggil fungsi kali
	fmt.Println("\n4. Fungsi Kali:")
	hasil := kali(3, 4)
	fmt.Println("Hasil:", hasil)

	// Memanggil fungsi hitung
	fmt.Println("\n5. Multiple Return:")
	jumlah, perkalian := hitung(2, 5)
	fmt.Println("Jumlah:", jumlah)
	fmt.Println("Perkalian:", perkalian)

	// Memanggil fungsi bagi
	fmt.Println("\n6. Named Return:")
	fmt.Println("Hasil:", bagi(10, 2))

	// 7. Anonymous Function
	fmt.Println("\n7. Anonymous Function:")
	f := func(nama string) {
		fmt.Println("Hai", nama)
	}
	f("Golang")
}
