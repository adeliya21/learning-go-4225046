package main

import (
	"fmt"
)

func main() {
	fmt.Println("Pointers")

	//&variable1 - memory address
	//*pointer1 - value of pointer

	//anInt := 42
	var p *int //= &anInt

	if p == nil {
		fmt.Println("p is nil")
	} else {
		fmt.Println("p is:", p)
		fmt.Println("*p is:", *p)
	}

	value1 := 28.3
	pointer1 := &value1
	fmt.Println("pointer1:", *pointer1)

	value2 := 42.13
	pointer2 := &value2
	fmt.Println("pointer2:", *pointer2)
	fmt.Println("value2:", value2)

	*pointer2 = *pointer2 / 31
	fmt.Println("pointer2:", *pointer2)
	fmt.Println("value2:", value2)
}
