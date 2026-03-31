package main

import "fmt"

func main() {
	s := make([]int, 3, 5)

	fmt.Println(s)
	fmt.Println("Panjang Slice: ", len(s))
	fmt.Println("Capacity: ", cap(s))

	//Menambahkan elemen ke slice
	s = append(s, 10, 20)
	fmt.Println("Slice setelah diappend: ", s)

	//Cara copy slice
	slice2 := make([]int, 3)
	slice3 := copy(slice2, s)

	fmt.Println("Copied: ", slice2)
	fmt.Println("Jumlah elemen yang tersalin: ", slice3)

	angka := []int{1, 2, 3, 4, 5}
	slice4 := angka[1:4]
	fmt.Println("Slice 4: ", slice4)
}
