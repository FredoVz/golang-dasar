package main

import "fmt"

func main() {
	arr := [6]int{10, 20, 30, 40, 50, 60}

	s1 := arr[:] //Ini untuk mengambil seluruh elemen dalam array
	fmt.Println("Ini adalah s1 : ", s1)

	s2 := arr[:3] //Ini untuk mengambil elemen awal sampai indeks ke-2
	fmt.Println("Ini adalah s2 : ", s2)

	s3 := arr[2:] //Ini untuk mengambil elemen indeks ke-2 sampai ke akhir
	fmt.Println("Ini adalah s3 : ", s3)

	s4 := arr[1:4] //Ini untuk mengambil elemen indeks ke-1 sampai indeks ke-3
	fmt.Println("Ini adalah s4 : ", s4)
}