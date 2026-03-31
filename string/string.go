package main

import "fmt"

func main() {
	//Deklarasi string dengan kutip ganda
	nama := "William"
	pesan := "Selamat datang di aplikasi kami"

	//Deklarasi string dengan backtip (raw string)
	paragraf := `Halo ini adalah contoh 
				multi-line string di Go.`

	fmt.Println("Nama: ", nama)
	fmt.Println("Pesan: ", pesan)
	fmt.Println("Paragraf:\n", paragraf)
}
