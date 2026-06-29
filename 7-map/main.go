package main

import "fmt"

//Map mirip json / object
func main() {
	//Membuat map dengan literal (Contoh 1)
	m := map[string]int{
		"apel": 10,
		"pisang": 20,
	}

	fmt.Println("Membuat map dengan literal : ", m) //map[apel:10 pisang:20]

	//Membuat map dengan make
	m2 := make(map[string]int)
	m2["apel"] = 10
	m2["pisang"] = 20

	fmt.Println("Membuat map dengan make : ", m2) //map[apel:10 pisang:20]

	//Memvbuat map dengan literal (Contoh 2)
	mahasiswa := map[string]string{
		"nama": "Fredo",
		"kelas": "A",
	}

	fmt.Println("Nama : ", mahasiswa["nama"]) //Nama : Fredo
	fmt.Println("Kelas : ", mahasiswa["kelas"]) //Kelas : A

	//Tambah key dan value baru
	mahasiswa["jurusan"] = "Informatika"
	fmt.Println("Jurusan : ", mahasiswa["jurusan"]) //Jurusan : Informatika
}