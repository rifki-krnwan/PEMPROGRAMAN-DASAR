
package main

import "fmt"

func main() {
	// Operator Aritmatika
	a := 10
	b := 3

	fmt.Println("Operator Aritmatika:")
	fmt.Println("Penjumlahan:", a+b)
	fmt.Println("Modulus:", a%b)

	// Operator Perbandingan
	x := 5
	y := 7

	fmt.Println("\nOperator Perbandingan:")
	fmt.Println("x < y:", x < y)
	fmt.Println("x == y:", x == y)

	// Operator Logika
	c := true
	d := false

	fmt.Println("\nOperator Logika:")
	fmt.Println("AND (&&):", c && d)
	fmt.Println("OR (||):", c || d)
	fmt.Println("NOT (!):", !c)
}
