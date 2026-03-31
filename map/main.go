package main

import "fmt"

func main() {
	mahasiswa := map[string]string{
		"nama":  "william",
		"kelas": "A",
	}

	fmt.Println("Nama: ", mahasiswa["nama"])
	fmt.Println("Kelas: ", mahasiswa["kelas"])

	//Cara menambahkan map
	mahasiswa["jurusan"] = "informatika"
	fmt.Println("Jurusan: ", mahasiswa["jurusan"])
}
