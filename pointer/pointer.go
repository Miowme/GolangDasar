package main

import "fmt"

func ubahNama(nama *string) {
	*nama = "Andi"
}

//Contoh permainan game

func heal(hp *int) {
	*hp += 20 //Tambah hp langsung di memori
	fmt.Println("Pemain disembuhkan +20!")
}

func attack(hp *int, damage int) {
	*hp -= damage //kurangi hp langsung di memori
	fmt.Printf("Pemain diserang! HP berkurang %d!\n", damage)
	if *hp <= 0 {
		fmt.Println("Game Over! Pemain kalah :(")
	}
}

func main() {
	nama := "Doni"
	ubahNama(&nama)
	fmt.Println("Hasil: ", nama)

	hp := 50
	fmt.Println("HP awal:", hp)

	heal(&hp)
	fmt.Println("HP Sekarang: ", hp)

	attack(&hp, 30)
	fmt.Println("HP Sekarang: ", hp)

	attack(&hp, 50)
	fmt.Println("HP Sekarang: ", hp)
}
