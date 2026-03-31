package main

import "fmt"

func main() {
	mahasiswa := map[string]int{
		"william": 90,
		"joko":    80,
		"yusuf":   80,
	}
	//cara update key dari map
	mahasiswa["joko"] = 77
	fmt.Println("Nama mahasiswa: ", mahasiswa["joko"])
	fmt.Println("Nama mahasiswa: ", mahasiswa["william"])

	//cara cek apakah key sudah ada di map
	val, status := mahasiswa["william"]
	fmt.Println("Apakah mahasiswa william ada? ", val, status)

	//cara hapus key di map
	delete(mahasiswa, "yusuf")
	fmt.Println("Daftar mahasiswa", mahasiswa)

	//hitung panjang map
	panjang := len(mahasiswa)
	fmt.Println("Panjang Map", panjang)
}
