package main

import "fmt"

func main() {
	//Contoh 1 Switch menggunakan integer
	angka := 10
	switch angka {
	case 1:
		fmt.Println("Angka satu")
	case 2:
		fmt.Println("Angka dua")
	case 3:
		fmt.Println("Angka tiga")
	default:
		fmt.Println("Angka", angka ,"tidak dikenal")
	}

	//Contoh 2 Switch menggunakan string
	hari := "Sabtu"
	switch hari {
	case "Senin", "Selasa", "Rabu", "Kamis", "Jumat":
		fmt.Println(hari, "adalah hari kerja")
	case "Sabtu", "Minggu":
		fmt.Println(hari, "adalah hari libur")
	default:
		fmt.Println("Hari", hari, "tidak valid")
	}

	//Contoh 3 Switch menggunakan short statement
	//Menghitung panjang string langsung
	switch panjang := len("Geologi"); {
		case panjang > 10:
			fmt.Println("Kata terlalu panjang")
		case panjang >= 5:
			fmt.Println("Kata sedang")
		default:
			fmt.Println("Kata pendek")
	}
}