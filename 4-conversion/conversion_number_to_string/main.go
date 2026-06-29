package main

import (
	"fmt"
	"strconv"
)

func main() {
	var score int = 95
	var text string = strconv.Itoa(score) // ubah dari int to string

	fmt.Println("Nilai score:", score)
	fmt.Println("Nilai ujian:", text)
}