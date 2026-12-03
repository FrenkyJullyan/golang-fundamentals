package main

import "fmt"

// Variabel di luar fungsi hanya bisa dideklarasikan dengan var
var versi = "1.0.0"

func main() {
	// 1. Dengan Keyword var
	var nama string = "Frenkay"
	var umur int = 17
	fmt.Println("Nama:", nama)
	fmt.Println("Umur:", umur)

	// Deklarasi tanpa langsung mengisi nilai (zero value)
	var status bool
	fmt.Println("Status:", status) // false

	// 2. Dengan Type Inference
	var kota = "Subang" // otomatis bertipe string
	fmt.Println("Kota:", kota)

	// 3. Dengan Short Declaration
	judul := "Belajar Golang"
	nilai := 90
	fmt.Println("Judul:", judul)
	fmt.Println("Nilai:", nilai)

	// Multiple Declaration
	var a, b, c int = 1, 2, 3
	fmt.Println("a, b, c:", a, b, c)

	x, y, z := "A", "B", "C"
	fmt.Println("x, y, z:", x, y, z)

	// Mengganti Nilai Variabel
	var jumlah int = 10
	jumlah = 15
	fmt.Println("Jumlah:", jumlah)

	// Variabel di luar fungsi
	fmt.Println("Versi:", versi)
}
