package main

import "fmt"

func main() {
	// Loop dari 1 sampai 5
	//For dengan semua komponen (klasik)
	for i := 1; i <= 5; i++ {
		fmt.Println("Angka ke-", i)
	}

	//For dengan hanya kondisi (mirip while)
	i := 1
	for i <= 5 {
		fmt.Println("Iterasi ke-", i)
		i++
	}

	//For tanpa kondisi (infinite loop)
	for {
		fmt.Println("Loop tanpa henti!")
		break //gunakan break agar tidak benar-benar infinite
	}

	//For dengan range (iterasi koleksi data)
	buah := []string{"apel", "jeruk", "mangga"}
	for index, item := range buah {
		fmt.Printf("Index %d = %s\n", index, item)
	}

	//For dengan break dan continue
	for i := 1; i <= 5; i++ {
		if i == 3 {
			continue // skip angka 3
		}
		if i == 5 {
			break // berhenti di angka 5
		}
		fmt.Println("Angka ke-", i)
	}
}