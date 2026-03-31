package main

import "fmt"

func main() {
	//Deklarasi variabel boolean
	var isRaining bool = true
	var isSunny bool = false
	isLoggedIn := true
	hasPermission := false

	//Menampilkan nilai bool
	fmt.Println("Apakah hujan? ", isRaining)
	fmt.Println("Apakah cerah? ", isSunny)
	fmt.Println("Apakah sedang login? ", isLoggedIn)
	fmt.Println("Apakah punya izin? ", hasPermission)
}
