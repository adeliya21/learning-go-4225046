package main

import (
	"fmt"
	"math"
)

func main() {

	f1, f2, f3 := 23.5, 65.1, 76.3
	sum := f1 + f2 + f3
	fmt.Println("Float sum:", sum)

	sum = math.Round(sum * 10) / 10
	fmt.Printf("sum rounded: %v\n\n", sum)

	fmt.Println("pi:", math.Pi)
	radius := 15.5
	circumfernce := radius * 2 * math.Pi
	fmt.Printf("circumference: %.2f\n", circumfernce)
}
