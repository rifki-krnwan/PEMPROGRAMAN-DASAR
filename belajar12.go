
package main

import "fmt"

// 1. Membuat Interface
type BisaBerjalan interface {
	Jalan()
}

// 2. Membuat Struct Manusia
type Manusia struct {
	Nama string
}

// 3. Membuat Struct Robot
type Robot struct {
	Kode string
}

// 4. Method untuk Manusia
func (m Manusia) Jalan() {
	fmt.Println(m.Nama, "sedang berjalan")
}

// 5. Method untuk Robot
func (r Robot) Jalan() {
	fmt.Println("Robot", r.Kode, "berjalan otomatis")
}

// 6. Fungsi menggunakan Interface
func Gerakkan(b BisaBerjalan) {
	b.Jalan()
}

// 7. Fungsi dengan Empty Interface
func CetakData(data interface{}) {
	fmt.Println(data)
}

func main() {

	// Membuat objek Manusia dan Robot
	m := Manusia{Nama: "Andi"}
	r := Robot{Kode: "RX-01"}

	// Menjalankan Interface
	fmt.Println("1. Interface BisaBerjalan:")
	Gerakkan(m)
	Gerakkan(r)

	// Menjalankan Empty Interface
	fmt.Println("\n2. Empty Interface:")
	CetakData("Belajar Golang")
	CetakData(100)
	CetakData(true)
	CetakData(3.14)
}
