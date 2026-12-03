
package main

import "fmt"

// 1. Membuat Struct Mahasiswa
type Mahasiswa struct {
	Nama string
	Umur int
}

// 2. Method Perkenalan
func (m Mahasiswa) Perkenalan() {
	fmt.Printf("Halo, nama saya %s dan umur saya %d\n", m.Nama, m.Umur)
}

// 3. Method Tahun Lahir
func (m Mahasiswa) TahunLahir(tahunSekarang int) int {
	return tahunSekarang - m.Umur
}

// 4. Method Ubah Nama dengan Value Receiver
func (m Mahasiswa) UbahNamaBaru(nama string) {
	m.Nama = nama
}

// 5. Method Ubah Nama dengan Pointer Receiver
func (m *Mahasiswa) UbahNama(nama string) {
	m.Nama = nama
}

func main() {

	// 6. Membuat data mahasiswa
	mhs := Mahasiswa{
		Nama: "Adit",
		Umur: 21,
	}

	// Menjalankan Method Perkenalan
	fmt.Println("1. Method Perkenalan:")
	mhs.Perkenalan()

	// Menjalankan Method Tahun Lahir
	fmt.Println("\n2. Method Tahun Lahir:")
	tahun := mhs.TahunLahir(2026)
	fmt.Println("Perkiraan tahun lahir:", tahun)

	// Menjalankan Method Value Receiver
	fmt.Println("\n3. Method Value Receiver:")
	mhs.UbahNamaBaru("Budi")
	fmt.Println("Nama setelah Value Receiver:", mhs.Nama)

	// Menjalankan Method Pointer Receiver
	fmt.Println("\n4. Method Pointer Receiver:")
	mhs.UbahNama("Santi")
	fmt.Println("Nama setelah Pointer Receiver:", mhs.Nama)
}
