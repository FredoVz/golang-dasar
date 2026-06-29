package main

import "fmt"

func main() {
	number := [5]int{10, 20, 30, 40, 50}

	// Menghitung jumlah elemen array
	fmt.Println("Jumlah elemen : ", len(number))

	//Menampilkan index ke-1 dari array
	fmt.Println("Index ke-1 : ", number[1])

	//Mengubah index ke-1 dari array
	number[1] = 80
	fmt.Println("index ke-1 : ", number[1])

	//Belajar looping atau perulangan
	fmt.Println("Ini adalah array : ")

	for index, value := range number {
		fmt.Println("Isi index ke : ", index, " = ", value)
	}

	//Persamaan dan perbandingan dalam array
	arr1 := [3]int{1, 2, 3}
	arr2 := [3]int{4, 5, 6}

	fmt.Println("arr1 == arr2 : ", arr1 == arr2)
	fmt.Println("arr1 != arr2 : ", arr1 != arr2)

}