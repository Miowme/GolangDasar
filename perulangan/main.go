package main

import "fmt"

func main() {
	fmt.Println("=== Contoh Kombinasi Loop di Go ===")
	//For Standar
	fmt.Println("For standar angka 1 sampai 5")
	for i := 1; i <= 5; i++ {
		fmt.Printf("%d ", i)
	}
	fmt.Println()

	//While style
	fmt.Println("\n While Style")
	j := 2
	for j <= 10 {
		fmt.Printf("%d ", j)
		j += 2
	}
	fmt.Println()

	//Infinite Loop
	fmt.Println("\n Infinite Loop")
	k := 5
	for {
		fmt.Printf("%d", k)
		k--
		if k == 0 {
			break
		}
	}
	fmt.Println()

	//Range Loop: iterasi elemen slice
	fmt.Println("\n Range Loop")
	buah := []string{"apel", "jeruk", "cerry"}
	for index, value := range buah {
		fmt.Printf("%d: %s\n", index, value)
	}
}
