package main

import "fmt"

func main() {
	// 1. Operator Aritmatika
	a := 10
	b := 3
	fmt.Println("Penjumlahan:", a+b) // 13
	fmt.Println("Pengurangan:", a-b) // 7
	fmt.Println("Perkalian:", a*b)   // 30
	fmt.Println("Pembagian:", a/b)   // 3
	fmt.Println("Modulus:", a%b)     // 1

	// 2. Operator Perbandingan
	x := 5
	y := 7
	fmt.Println("x == y:", x == y) // false
	fmt.Println("x != y:", x != y) // true
	fmt.Println("x > y:", x > y)   // false
	fmt.Println("x < y:", x < y)   // true
	fmt.Println("x >= y:", x >= y) // false
	fmt.Println("x <= y:", x <= y) // true

	// 3. Operator Logika
	p := true
	q := false
	fmt.Println("p && q:", p && q) // false
	fmt.Println("p || q:", p || q) // true
	fmt.Println("!p:", !p)         // false
}
