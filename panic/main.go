package main

import "fmt"

func main() {
	defer fmt.Println("defer ini tetap berjalan sebelum program mati")
	fmt.Println("Sebelum panic")
	panic("Ada sesuatu yang fatal")
	//baris di bawah ini tidak dieksekusi
	fmt.Println("Setelah panic")
}
