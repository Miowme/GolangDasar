package main

import "fmt"

//funtion
func greet(nama string) {
	fmt.Println("Halo,", nama, "Selamat Belajar Golang")
}

func greetAdd(nama string, waktu string) {
	fmt.Println("Hai,", nama, "selamat", waktu)
}

//function named-return
func tambah(a int, b int) (hasil int) {
	hasil = a + b
	return
}

func bagi(c, d float64) (float64, string) {
	if d == 0 {
		return 0, "Tidak bisa membagi dengan nol"
	}
	return c / d, "Berhasil"
}

//fungsi variadik
func jumlahAngka(angka ...int) int {
	total := 0
	for _, v := range angka {
		total += v
	}
	return total
}

func main() {
	greet("Lukman")
	greetAdd("William", "pagi")

	hasil := tambah(2, 3)
	fmt.Println("Hasil: ", hasil)
	fmt.Println(tambah(5, 4))

	hasilBagi, pesan := bagi(9, 3)
	fmt.Println("Hasil bagi: ", hasilBagi, "| Status: ", pesan)

	hasilBagi, pesan = bagi(14, 0)
	fmt.Println("Hasil bagi: ", hasilBagi, "| Status: ", pesan)

	fmt.Println("Hasil penjumlahan: ", jumlahAngka(10, 20, 30, 50))
}
