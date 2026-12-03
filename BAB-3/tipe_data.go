package main

import "fmt"

func main() {
	// 1. Tipe Data Angka (Number)

	// Integer
	var usia int = 17
	fmt.Println("Usia:", usia)

	// Float
	var tinggi float32 = 175.5
	fmt.Println("Tinggi:", tinggi)

	// 2. Tipe Data String
	var nama string = "Frenkay"
	fmt.Println("Nama:", nama)

	// String multi-baris dengan backtick
	pesan := `Hello guys!,
Ini adalah teks
dengan banyak baris.`
	fmt.Println(pesan)

	// 3. Tipe Data Boolean
	var aktif bool = true
	fmt.Println("Aktif:", aktif)

	// Boolean sering digunakan dalam kondisi
	if aktif {
		fmt.Println("Status: aktif")
	}

	// 4. Tipe Data Default (Deklarasi tanpa Tipe)
	namaLain := "Belajar Golang"
	umur := 17
	lulus := true
	fmt.Println(namaLain, umur, lulus)

	// 5. Zero Value
	var angka int
	fmt.Println("Zero value int:", angka) // 0

	// 6. Konversi Tipe Data
	var x int = 10
	var y float64 = float64(x)
	fmt.Println("x:", x)
	fmt.Println("y:", y)
}
