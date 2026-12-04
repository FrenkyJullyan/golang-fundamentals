package main

import "fmt"

// Konstanta di luar fungsi
const phi = 3.14
const aplikasi = "Belajar Golang"

func main() {
	// 1. Cara mendeklarasikan konstanta
	fmt.Println("Phi:", phi)
	fmt.Println("Aplikasi:", aplikasi)

	// 2. Konstanta bertipe dan tanpa tipe
	// Konstanta tanpa tipe: tipe akan disesuaikan saat digunakan
	const angka = 10
	fmt.Println("Angka:", angka)

	// Konstanta dengan tipe tertentu
	const umur int = 25
	fmt.Println("Umur:", umur)

	// 3. Grup konstanta
	const (
		satu = 1
		dua  = 2
		tiga = 3
	)
	fmt.Println("Grup konstanta:", satu, dua, tiga)

	// 4. Keyword iota (untuk nilai berurutan)
	const (
		A = iota // 0
		B        // 1
		C        // 2
	)
	fmt.Println("iota:", A, B, C)
}
