package main

import "fmt"

func main() {
	var angka1, angka2 int

	//Input dari pengguna
	fmt.Print("Masukkan angka pertama: ")
	fmt.Scanln(&angka1)
	fmt.Print("Masukkan angka kedua: ")
	fmt.Scanln(&angka2)
	// Latihan perbandingan
	//Println udah hasil interpretasi dan sudah ada penambahan enter
	//%d adalah placeholder format verb untuk angka bulat (int32. int64)
	//%v adalah placeholder format default untuk boolean string, angka, dsb
	fmt.Println("\n=== Hasil Perbandingan ===")
	//Printf untuk menampilkan raw string
	fmt.Printf("%d == %d ? %v\n", angka1, angka2, angka1 == angka2)
	fmt.Printf("%d != %d ? %v\n", angka1, angka2, angka1 != angka2)
	fmt.Printf("%d > %d ? %v\n", angka1, angka2, angka1 > angka2)
	fmt.Printf("%d < %d ? %v\n", angka1, angka2, angka1 < angka2)
	fmt.Printf("%d >= %d ? %v\n", angka1, angka2, angka1 >= angka2)
	fmt.Printf("%d <= %d ? %v\n", angka1, angka2, angka1 <= angka2)
}