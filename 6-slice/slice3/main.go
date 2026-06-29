package main

import "fmt"

func main() {
	//Membuat value array slice s
	s := make([]int,3,5)
	fmt.Println(s)

	//Panjang elemen slice s
	fmt.Println("Len : ", len(s))

	//Kapasitas elemen slice s
	fmt.Println("Cap : ", cap(s))

	//Menambah elemen slice s
	s = append(s, 10, 20)
	fmt.Println("Setelah di append : ", s)

	//Membuat slice baru dengan copy
	slice2 := make([]int,3)
	slice3 := copy(slice2, s)
	fmt.Println("Copied : ", slice2)
	fmt.Println("Jumlah elemen yang tersalin : ", slice3)

	//Fitur slicing mengambil elemen array dari indeks ke-1 sampai indeks ke-4
	angka := []int{1, 2, 3, 4, 5}
	slice4 := angka[1:4]
	fmt.Println("Slice 4 : ", slice4)
}