package main

import "fmt"

//assignment operator
func main() {
	x := 10

	x = 5
	fmt.Println(x)

	//Operator Assignment Penjumlahan
	x += 2 // x = x + 2
	fmt.Println("x += 2 : ", x)

	//Operator Assignment Pengurangan
	x -= 2 // x = x - 2
	fmt.Println("x -= 2 : ", x)

	//Operator Assignment Perkalian
	x *= 4 // x = x * 4
	fmt.Println("x *= 4 : ", x)

	//Operator Assignment Pembagian
	x /= 2 // x = x / 2
	fmt.Println("x /= 2 : ", x)

	//Operator Assignment Modulus
	x %= 2 // x = x % 2
	fmt.Println("x %= 2 : ", x)
}