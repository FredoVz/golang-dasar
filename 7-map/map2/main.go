package main

import "fmt"

func main() {
	mahasiswa := map[string]int{
		"Fredo": 90,
		"Kevin": 80,
		"Yafet": 80,
	}

	for key, value := range mahasiswa {
		fmt.Println(key, ":", value)
	}
}