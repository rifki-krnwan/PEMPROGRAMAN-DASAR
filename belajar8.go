
package main

import "fmt"

// 1. Fungsi mengubah nilai biasa
func ubahNilai(x int) {
	x = 100
}

// 2. Fungsi mengubah nilai menggunakan pointer
func ubahPointer(x *int) {
	*x = 100
}

func main() {
	// 1. Deklarasi Pointer
	var angka int = 10
	var ptr *int = &angka

	fmt.Println("1. Deklarasi Pointer:")
	fmt.Println("Nilai angka:", angka)
	fmt.Println("Alamat angka:", &angka)
	fmt.Println("Pointer ptr:", ptr)
	fmt.Println("Nilai melalui pointer:", *ptr)

	// 2. Mengubah nilai tanpa Pointer
	fmt.Println("\n2. Mengubah Nilai Tanpa Pointer:")
	a := 10
	ubahNilai(a)
	fmt.Println("Nilai a:", a)

	// 3. Mengubah nilai menggunakan Pointer
	fmt.Println("\n3. Mengubah Nilai Dengan Pointer:")
	b := 10
	ubahPointer(&b)
	fmt.Println("Nilai b:", b)

	// 4. Menggunakan new() untuk Pointer
	fmt.Println("\n4. Menggunakan new():")
	angkaBaru := new(int)
	*angkaBaru = 50
	fmt.Println("Nilai angka baru:", *angkaBaru)
}
