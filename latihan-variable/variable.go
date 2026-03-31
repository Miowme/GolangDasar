package main

import "fmt"

func main() {
	var nama string = "William" // syntax: var [nama variable] [tipe data]
	var umur int = 22           // string untuk huruf dan int untuk angka

	city := "Bandung" //golang assign otomatis tipe variablenya
	year := 2025

	const pi = 3.14 // const itu nilainya tidak bisa diubah (tetap)

	fmt.Println("Nama: ", nama) //fmt.println untuk munculkan data
	fmt.Println("Umur: ", umur)
	fmt.Println("Kota: ", city)
	fmt.Println("Tahun: ", year)
	fmt.Println("Nilai pi: ", pi)

}
