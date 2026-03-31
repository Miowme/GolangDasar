package main

import (
	"fmt"
	"strconv"
)

// Method parsing
func main() {
	var text string = "100"
	number, err := strconv.Atoi(text) //string to int
	if err != nil {
		fmt.Println("Pesan Error: ", err.Error())
	} else {
		fmt.Println("Angka: ", number)
	}
}
