package main

import "fmt"

func sapa() {
	fmt.Println("Halo dari fungsi!")
}

func halo(nama string) {
	fmt.Println("Halo", nama)
}

func tambah(a int, b int) {
	fmt.Println("Hasil:", a+b)
}

func kurang(a, b int) {
	fmt.Println("Hasil:", a-b)
}

func kali(a, b int) int {
	return a * b
}

func hitung(a, b int) (int, int) {
	return a + b, a * b
}

func bagi(a, b int) (hasil int) {
	hasil = a / b
	return
}

func main() {
	sapa()

	halo("Frenky")
	tambah(10, 7) // 10 + 7 = 17 (umur Frenky)
	kurang(17, 10)

	hasil := kali(17, 2)
	fmt.Println("Hasil kali:", hasil) // Output: 34

	jumlah, perkalian := hitung(10, 7)
	fmt.Println("Jumlah:", jumlah)       // 17
	fmt.Println("Perkalian:", perkalian) // 70

	// Abaikan salah satu nilai dengan underscore (_)
	_, hanyaPerkalian := hitung(17, 2)
	fmt.Println("Hanya perkalian:", hanyaPerkalian) // 34

	fmt.Println("Hasil bagi:", bagi(34, 2)) // 34 / 2 = 17

	// Fungsi disimpan ke dalam variabel
	f := func(nama string, umur int) {
		fmt.Println("Hai", nama, "umur kamu", umur, "tahun")
	}
	f("Frenky", 17)

	// Langsung dipanggil tanpa variabel (anonymous function)
	func() {
		fmt.Println("Fungsi anonim dijalankan")
	}()
}
