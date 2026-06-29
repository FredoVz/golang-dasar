package main

import "fmt"

func main() {
	//Variable
	//Cara klasik: sebutkan tipe datanya
	var nama string = "Fredo"
	var umur int = 28
	//Golang juga bisa otomatis menebak tipe datanya (type inference)
	kota := "Surabaya"
	tahun := 2026

	//Konstanta
	const pi = 3.14

	fmt.Println("Nama : ", nama)
	fmt.Println("Umur : ", umur)
	fmt.Println("Kota : ", kota)
	fmt.Println("Tahun : ", tahun)
	fmt.Println("Pi : ", pi)

	//Jika coba diubah maka akan error
	//pi = 3.1 //tidak boleh
}