package main

import (
	"fmt"
)

func main() {
	fmt.Println("Functions")

	doSomething()
}

func doSomething() {
	fmt.Println("Doing something")
	value1 := 5
	value2 := 10
	sum := addValues(value1, value2)
	fmt.Printf("The sum of %v and %v is %v.\n", value1, value2, sum)

	value3 := 56
	sumAll := addAllValues(value1, value2, value3)
	fmt.Printf("The sum of all values is %v.\n", sumAll)

	sumAll, count, average := returnSeveralValues(value1, value2, value3)
	fmt.Printf("The sum of all values is %v.\n", sumAll)
	fmt.Printf("The count is %v.\n", count)
	fmt.Printf("The average is %v.\n", average)
}

func addValues(value1 int, value2 int) int {
	return value1 + value2
}

// ... - slice
func addAllValues(values ...int) int {
	sum := 0
	for _, v := range values {
		sum += v
	}
	return sum
}

// func can return more than 1 value
func returnSeveralValues(values ...int) (int, int, float64) {
	sum := 0
	for _, v := range values {
		sum += v
	}
	count := len(values)
	average := float64(sum) / float64(count)
	return sum, count, average
}