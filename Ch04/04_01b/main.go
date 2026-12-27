package main

import (
	"fmt"
)

func main() {
	fmt.Println("Conditional logic")

	//theAnswer := 0
	var result string

	if theAnswer := 42; theAnswer < 0 { // theAnswer is removed by GC once code block logic runs
		result = "Less than zero"
	} else if theAnswer == 0 {
		result = "Equal to zero"
	} else {
		result = "Greater than zero"
	}
	fmt.Println(result)
	//fmt.Print(theAnswer) //not accsible outside of code block logic
}
