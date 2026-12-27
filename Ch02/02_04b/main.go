package main

import "fmt"

func main() {
	fmt.Println("Math")

	i1, i2, i3 := 12, 45, 68
	intSum := i1 + i2 + i3
	fmt.Println("intSum:", intSum)

	f1, f2, f3 := 23.5, 65.1, 76.3
	floatSum := f1 + f2 + f3
	fmt.Println("floatSum:", floatSum)

	totalSum := float64(i1) + f2
	fmt.Println("total:", totalSum)

	totalMultiply := float64(i1) * f2
	fmt.Println("totalMultiply:", totalMultiply)
}
