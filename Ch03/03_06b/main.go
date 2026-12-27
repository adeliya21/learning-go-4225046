package main

import (
	"fmt"
)

func main() {
	fmt.Println("Structs")

	poodle := Dog{"Poodle", 34}
	fmt.Println(poodle)
	fmt.Printf("%+v\n", poodle) // %+v - shows both field name and its value of the struct
	fmt.Printf("Breed: %v, Weight: %v\n", poodle.Breed, poodle.Weight) // struct's fields can be refernced by their field names

	poodle.Weight = 29 // struct values can be modified
	fmt.Println(poodle)
}

// Capital - public
type Dog struct {
	Breed string
	Weight int
}
