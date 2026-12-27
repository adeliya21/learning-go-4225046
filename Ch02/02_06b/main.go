package main

import (
	"fmt"
	"time"
)

func main() {

	fmt.Println("Dates and times")

	t := time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC)
	fmt.Printf("Go launched at (hardcoded timestamp): %s\n", t)

	n := time.Now()
	fmt.Printf("Now: %s\n", n)
	fmt.Printf("Now type: %T\n", n)
	fmt.Printf("Now ANSIC format: %s\n", n.Format(time.ANSIC))

	tomorrow := n.AddDate(0, 0, 1)
	fmt.Printf("Tomorrow ANSIC format: %s\n", tomorrow.Format(time.ANSIC))

	customFormat := "Mon 2006-02-01"
	fmt.Printf("Tomorrow custom format: %s\n", tomorrow.Format(customFormat))
}
