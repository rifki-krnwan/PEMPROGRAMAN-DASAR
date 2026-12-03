
package main

import "fmt"

// 1. Membuat Struct Alamat
type Alamat struct {
	Kota  string
	Jalan string
}

// 2. Membuat Struct Mahasiswa
type Mahasiswa struct {
	Nama   string
	Umur   int
	Aktif  bool
	Alamat Alamat
}

// 3. Fungsi mengubah umur menggunakan Pointer
func ubahUmur(m *Mahasiswa) {
	m.Umur = 25
}

func main() {

	// 4. Membuat Struct dengan deklarasi kosong
	fmt.Println("1. Struct Deklarasi Kosong")

	var mhs1 Mahasiswa

	mhs1.Nama = "Budi"
	mhs1.Umur = 20
	mhs1.Aktif = true

	fmt.Println(mhs1)

	// 5. Membuat Struct dengan nilai langsung
	fmt.Println("\n2. Struct Nilai Langsung")

	mhs2 := Mahasiswa{
		Nama:  "Ani",
		Umur:  22,
		Aktif: false,
	}

	fmt.Println("Nama:", mhs2.Nama)
	fmt.Println("Umur:", mhs2.Umur)
	fmt.Println("Aktif:", mhs2.Aktif)

	// 6. Struct Bersarang (Nested Struct)
	fmt.Println("\n3. Nested Struct")

	mhs3 := Mahasiswa{
		Nama: "Citra",
		Umur: 21,
		Alamat: Alamat{
			Kota:  "Bandung",
			Jalan: "Jl. Merdeka",
		},
	}

	fmt.Println("Nama:", mhs3.Nama)
	fmt.Println("Kota:", mhs3.Alamat.Kota)
	fmt.Println("Jalan:", mhs3.Alamat.Jalan)

	// 7. Mengubah Struct menggunakan Pointer
	fmt.Println("\n4. Struct dengan Pointer")

	mhs4 := Mahasiswa{
		Nama: "Doni",
		Umur: 20,
	}

	fmt.Println("Umur sebelum diubah:", mhs4.Umur)

	ubahUmur(&mhs4)

	fmt.Println("Umur setelah diubah:", mhs4.Umur)
}
