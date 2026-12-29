package main

import (
	"fmt"
	"time"
)

func main() {

	weekday := time.Now().Weekday()
	fmt.Printf("Today is %v\n", weekday)

	dayNumber := int(weekday)
	fmt.Printf("The day as a number is %v\n", dayNumber)

	var result string
	dayNumber = 0
	switch dayNumber {
	case 1:
		result = "Mon"
	case 2:
		result = "Tue"
	case 3:
		result = "Wen"
	case 4:
		result = "Thur"
	case 5:
		result = "Fri"
	default:
		result = "Weekend"
	}
	fmt.Println(result)

	x := 42
	switch {
	case x < 0:
		result = "Less than zero"
		fallthrough
	case x == 0:
		result = "Equal to zero"
		fallthrough
	default:
		result = "Greater than zero (default)"
	}
	fmt.Println(result)

}
