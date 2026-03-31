package main

import "fmt"

func main() {
	arr := [6]int{10, 20, 30, 40, 50, 60}

	s1 := arr[:] //untuk mengambil seluruh element
	fmt.Println("Ini adalah Slice1: ", s1)

	s2 := arr[:3] //ambil array hingga indeks 0 sampai 2
	fmt.Println("Ini adalah Slice2: ", s2)

	s3 := arr[2:] //ambil array dari indeks 2 sampai array habis
	fmt.Println("Ini adalah Slice3: ", s3)

	s4 := arr[1:4] //ambil array dari indeks 1 sampai indeks 3
	fmt.Println("Ini adalah Slice4: ", s4)
}
