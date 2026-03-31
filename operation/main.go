package main

import "fmt"

func main() {
	x := 10

	x = 5
	fmt.Println(x)

	x += 2 // x = x + 2
	fmt.Println("x += 2: ", x)

	x -= 2 // x = x -2
	fmt.Println("x -= 2: ", x)

	x *= 4 // x = x * 4
	fmt.Println("x *= 4: ", x)

	x /= 2 // x = x / 2
	fmt.Println("x /= 2: ", x)

	x %= 2 //x = x % 2
	fmt.Println("x %= 2: ", x)

	x++
	fmt.Println("x = x + 1: ", x)

	x--
	fmt.Println("x = x - 1: ", x)
}
