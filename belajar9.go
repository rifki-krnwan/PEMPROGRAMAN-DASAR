
package main

import "fmt"

func main() {
	// 1. ARRAY
	fmt.Println("1. ARRAY")

	var angka [3]int

	angka[0] = 10
	angka[1] = 20
	angka[2] = 30

	fmt.Println("Array:", angka)
	fmt.Println("Elemen indeks 1:", angka[1])

	// Array dengan deklarasi langsung
	arrAngka := [3]int{10, 20, 30}

	fmt.Println("Array langsung:", arrAngka)

	// 2. SLICE
	fmt.Println("\n2. SLICE")

	sliceAngka := []int{10, 20, 30}

	fmt.Println("Slice awal:", sliceAngka)
	fmt.Println("Elemen indeks 0:", sliceAngka[0])

	// Menambahkan elemen menggunakan append
	sliceAngka = append(sliceAngka, 40)

	fmt.Println("Slice setelah append:", sliceAngka)

	// 3. SLICE DARI ARRAY
	fmt.Println("\n3. SLICE DARI ARRAY")

	arr := [5]int{1, 2, 3, 4, 5}

	slice := arr[1:4]

	fmt.Println("Array:", arr)
	fmt.Println("Hasil slice:", slice)

	// 4. MAP
	fmt.Println("\n4. MAP")

	nilai := map[string]int{
		"Andi":  90,
		"Budi":  85,
	}

	fmt.Println("Nilai Andi:", nilai["Andi"])

	// Menambahkan data ke map
	nilai["Citra"] = 88

	fmt.Println("Nilai setelah ditambahkan:", nilai)

	// Menghapus data dari map
	delete(nilai, "Budi")

	fmt.Println("Nilai setelah Budi dihapus:", nilai)

	// Mengecek keberadaan data
	val, ok := nilai["Dina"]

	if ok {
		fmt.Println("Ada:", val)
	} else {
		fmt.Println("Dina tidak ditemukan")
	}
}
