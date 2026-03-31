package main

import "fmt"

func main() {
	//Int
	angka := 10

	switch angka {
	case 1:
		fmt.Println("Angka Satu")
	case 2:
		fmt.Println("Angka Dua")
	case 3:
		fmt.Println("Angka Tiga")
	default:
		fmt.Println("Angka tidak dikenali")
	}
	//String
	hari := "Sabtu"

	switch hari {
	case "Senin", "Selasa", "Rabu", "Kamis", "Jumat":
		fmt.Println("Hari Kerja")
	case "Sabtu", "Minggu":
		fmt.Println("Hari Libur")
	default:
		fmt.Println("Hari tidak dikenali")
	}

	//Short Statement
	switch panjang := len("Geologi"); {
	case panjang > 10:
		fmt.Println("Kata terlalu panjang")
	case panjang <= 9 && panjang >= 5:
		fmt.Println("Kata sedang")
	default:
		fmt.Println("Kata pendek")
	}
}
