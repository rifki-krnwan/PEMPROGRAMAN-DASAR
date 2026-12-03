
package main

import "fmt"

func main() {
	// 1. Percabangan IF, ELSE IF, ELSE
	nilai := 85

	fmt.Println("Percabangan IF:")
	if nilai >= 90 {
		fmt.Println("Nilai A")
	} else if nilai >= 80 {
		fmt.Println("Nilai B")
	} else {
		fmt.Println("Nilai C atau di bawahnya")
	}

	// 2. Percabangan SWITCH
	hari := "Senin"

	fmt.Println("\nPercabangan SWITCH:")
	switch hari {
	case "Senin":
		fmt.Println("Awal minggu")
	case "Sabtu", "Minggu":
		fmt.Println("Weekend!")
	default:
		fmt.Println("Hari biasa")
	}

	// 3. Perulangan FOR
	fmt.Println("\nPerulangan FOR:")
	for i := 0; i < 5; i++ {
		fmt.Println(i)
	}

	// 4. Perulangan FOR dengan BREAK
	fmt.Println("\nPerulangan FOR dengan BREAK:")
	for {
		fmt.Println("Terus jalan...")
		break
	}

	// 5. Perulangan menggunakan RANGE
	angka := []int{1, 2, 3, 4}

	fmt.Println("\nRANGE dengan Index dan Value:")
	for index, value := range angka {
		fmt.Println(index, value)
	}

	// 6. RANGE hanya menampilkan Value
	fmt.Println("\nRANGE hanya Value:")
	for _, value := range angka {
		fmt.Println(value)
	}
}
