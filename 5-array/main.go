package main

import "fmt"

func main() {
	var angka [3]int = [3]int{10, 20, 30}
	fmt.Println(angka)    // [10 20 30]
	fmt.Println("Ini adalah value index ke-1 :",angka[1]) // 20
	//Ketika salah satu nilai index array diubah
	angka[1] = 80
	fmt.Println(angka)    // [10 80 30]
	fmt.Println("Ini adalah value index ke-1 :",angka[1]) // 80
}