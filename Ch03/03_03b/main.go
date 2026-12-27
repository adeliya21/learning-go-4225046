package main

import (
	"fmt"
)

func main() {
	fmt.Println("Arrays")
	
	var colors [3]string
	fmt.Println(colors)
	colors[0] = "Red"
	colors[1] = "Green"
	colors[2] = "Blue"
	fmt.Println(colors)
	fmt.Println(colors[1])

	var numbers = [5]int{5, 4, 3, 2, 1}
	fmt.Println(numbers)

	fmt.Println("len of colors:", len(colors))
	fmt.Println("len of numbers:", len(numbers))

	//arrays is object
	//when array is passed to func, a copy is made
	//array can only store data, you can't sort, add, remove items at runtime
	//intead use slices
}
