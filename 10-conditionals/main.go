package main

import "fmt"

func main() {
	//If
	x := 10
	fmt.Println("Contoh If")
	if x > 5 {
		fmt.Println("x lebih besar dari 5")
	}

	//If else
	x2 := 3
	fmt.Println("Contoh If Else")
	if x2 > 5 {
		fmt.Println("x lebih besar dari 5")
	} else {
		fmt.Println("x tidak lebih besar dari 5")
	}

	//If else if
	nilai := 75
	fmt.Println("Contoh If, Else If, Else")
	if nilai > 90 {
		fmt.Println("Grade A")
	} else if nilai >= 75 {
		fmt.Println("Grade B")
	} else {
		fmt.Println("Grade C")
	}

	//If short statement
	angka := 2
	fmt.Println("Contoh If Short Statement")
	if v := angka*2; v > 10 {
		fmt.Println("Hasil lebih besar dari 10:", v)
	}
}