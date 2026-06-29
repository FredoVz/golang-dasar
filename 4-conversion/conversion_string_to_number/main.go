package main

import (
	"fmt"
	"strconv"
)

func main() {
	var text string = "100" //Ubah 100B maka jadi error
	number, err := strconv.Atoi(text) // ubah dari string to int
	if(err != nil) {
		fmt.Println("Pesan Error : ", err.Error())
	} else {
		fmt.Println("Angka:", number)
	}
}