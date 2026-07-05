package main

import "fmt"

// Memberi nama pada return
// Menamai return value "hasil"
func tambah2(a, b int) (hasil int) { // (a int , b int)
	hasil = a + b
	// cukup tulis return saja
	return
}

func main() {
	fmt.Println(tambah2(3, 5)) // 8
}