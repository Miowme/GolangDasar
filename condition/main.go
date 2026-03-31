package main

import "fmt"

func main() {
	var nilai int
	fmt.Println("Masukan Nilai: ")
	fmt.Scanln(&nilai)

	if nilai >= 90 {
		fmt.Println("Nilai anda A (Sangat Baik)")
	} else if nilai >= 77 && nilai <= 89 {
		fmt.Println("Nilai anda B (Baik)")
	} else if nilai <= 76 || nilai >= 60 {
		fmt.Println("Nilai anda C (Cukup)")
	} else {
		fmt.Println("Nilai anda D (Butuh perbaikan)")
	}

}
