package main

import "fmt"

func main() {
	// 1. Struktur Kondisional: if, else if, else
	nilai := 85

	if nilai >= 90 {
		fmt.Println("Nilai A")
	} else if nilai >= 80 {
		fmt.Println("Nilai B")
	} else {
		fmt.Println("Nilai C atau di bawahnya")
	}

	// 2. Struktur Pemilihan: switch
	hari := "Senin"

	switch hari {
	case "Senin":
		fmt.Println("Awal minggu")
	case "Sabtu", "Minggu":
		fmt.Println("Weekend!")
	default:
		fmt.Println("Hari biasa")
	}

	// 3. Struktur Perulangan: for
	// a. Standar (mirip for di C/C++)
	for i := 0; i < 5; i++ {
		fmt.Println("Perulangan ke-", i)
	}

	// b. Tanpa kondisi (infinite loop)
	hitungan := 0
	for {
		fmt.Println("Terus jalan...")
		hitungan++
		if hitungan == 3 {
			break // keluar dari loop
		}
	}

	// c. Dengan range
	angka := []int{1, 2, 3, 4}

	for index, value := range angka {
		fmt.Println("Index:", index, "Value:", value)
	}

	// Kalau hanya butuh nilainya saja
	for _, value := range angka {
		fmt.Println("Nilai:", value)
	}
}
