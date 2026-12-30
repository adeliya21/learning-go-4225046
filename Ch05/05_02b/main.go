package main

import (
	"fmt"
)

func main() {
	dog := Dog{"Poodle", "Woof"}
	dog.Speak()
	dog.Sound = "Arf"
	dog.Speak()
	println(dog.SpeakThreeTimes())
}

type Dog struct {
   Breed string
   Sound string
}

func (d Dog) Speak() {
	fmt.Printf("The %v says %v.\n", d.Breed, d.Sound)
}

// Sprintf is simialr to Printf
// but instead of returing results into console
// it returns result into variable
func (d Dog) SpeakThreeTimes() string {
	return fmt.Sprintf("%v! %v! %v!\n", d.Sound, d.Sound, d.Sound)
}
