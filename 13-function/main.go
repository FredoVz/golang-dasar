package main

import "fmt"

func greetings() {
	fmt.Println("Halo, selamat datang di belajar Golang!")
}

// Function with parameter
// Fungsi dengan parameter nama
func greet(nama string) {
	fmt.Println("Halo,", nama, "selamat belajar Golang!")
}

// Function multi parameter
func greetAdd(waktu, nama string) {
	fmt.Println("Halo", nama, ", selamat", waktu)
}

// Function return
func tambah(a int, b int) int {
	return a + b
}

// Function, multiple return
func bagi(a, b float64) (float64, string) {
	if b == 0 {
		return 0, "Tidak bisa membagi dengan nol"
	}
	return a / b, "Berhasil"
}

func main() {
	// Cara pemanggilan fungsi
	greetings()
	greetings()

	greet("Fredo")
	greet("Yafet")
	greet("Kevin")

	greetAdd("pagi", "Fredo")

	hasil := tambah(2, 2)
	fmt.Println(hasil)
	fmt.Println(tambah(1, 2))

	hasilBagi1, pesan := bagi(10, 2)
	fmt.Println("Hasil:", hasilBagi1, "| Status:", pesan)
	hasilBagi2, pesan := bagi(10, 0)
	fmt.Println("Hasil:", hasilBagi2, "| Status:", pesan)
}