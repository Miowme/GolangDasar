package main

import "fmt"

//Struct
type PersegiPanjang struct {
	Panjang float64
	Lebar   float64
}

//Method: menghitung luas
func (p PersegiPanjang) Luas() float64 {
	return p.Panjang * p.Lebar
}

func (p PersegiPanjang) Keliling() float64 {
	return 2*p.Panjang + 2*p.Lebar
}

func LuasBiasa(panjang, lebar int) int {
	return panjang * lebar
}

func main() {
	pp := PersegiPanjang{Panjang: 10, Lebar: 5}
	pp2 := PersegiPanjang{Panjang: 12, Lebar: 4}
	fmt.Println("Panjang: ", pp.Panjang)
	fmt.Println("Lebar: ", pp.Lebar)
	fmt.Println("Luas: ", pp.Luas())
	fmt.Println("Keliling: ", pp2.Keliling())
	fmt.Println(LuasBiasa(2, 3))
}
