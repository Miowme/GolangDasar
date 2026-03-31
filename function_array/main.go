package main

import (
	"fmt"
)

func main() {
	number := [5]int{10, 20, 30, 40, 50}

	//Cara akses dan modifikasi array
	fmt.Println("Jumlah elemen: ", len(number))
	fmt.Println("Indeks ke-1: ", number[1])

	number[1] = 80
	fmt.Println("Indeks ke-1: ", number[1])

	fmt.Println("Ini adalah array: ")

	//Range
	for index, value := range number {
		fmt.Println("Isi Indeks ke: ", index, " = ", value)
	}

	//Perbandingan dalam array
	arr1 := [3]int{1, 2, 3}
	arr2 := [3]int{4, 5, 6}

	fmt.Println("arr1 == arr2: ", arr1 == arr2)
	fmt.Println("arr1 != arr2: ", arr1 != arr2)
}
