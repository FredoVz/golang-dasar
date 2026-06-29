package main

import "fmt"

func main() {
	a := 10
	b := 3

	fmt.Println("a + b = ", a+b) //Penjumlahan
	fmt.Println("a - b = ", a-b) //Pengurangan
	fmt.Println("a * b = ", a*b) //Perkalian
	fmt.Println("a / b = ", a/b) //Pembagian (int, hasil bulat)
	fmt.Println("a % b = ", a%b) //Modulus (sisa pembagian)

	//Dengan float
	x := 7.0
	y := 2.0
	fmt.Println("x / y = ", x/y) //Hasil pecahan
}