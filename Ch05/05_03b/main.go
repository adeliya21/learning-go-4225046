package main

import (
	"fmt"
	"time"
)

func main() {
	fmt.Println("Goroutines") 
	go say("Hello from Goroutine") 
	fmt.Println("Hello from main") 

	// anonymous Goroutine func - declaring and running it at the same time
	go func(message string) {
		fmt.Println(message)
	}("Hello from anonymous Goroutine func")

	time.Sleep(2 * time.Second) 
	fmt.Println("All done") 
}

func say(message string) {
	time.Sleep(1 * time.Second)
	fmt.Println(message)
}
