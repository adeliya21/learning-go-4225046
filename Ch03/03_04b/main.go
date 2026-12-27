package main

import (
	"fmt"
	"sort"
)

func main() {
	// This is an array
	var colorsArray = [3]string{"Red", "Green", "Blue"}
	fmt.Println("colorsArray:", colorsArray)

	// This is a slice
	var colorsSlice = []string{"Red", "Green", "Blue"}
	fmt.Println("colorsSlice:", colorsSlice)

	// This is a memory efficient way to create and allocate memory for slice
	var colors = make([]string, 0, 3) // ([]items type, initial num of items, capacity)
	fmt.Println("colorsMemEfficient:", colors)

	colors = append(colors, "Red", "Green", "Blue")
	fmt.Println("appended to empty slice:", colors)

	colors = append(colors, "Purple", "Fuschia")
	fmt.Println("appended to existing slice:", colors)

	colors = remove(colors, 0)
	fmt.Println("removed item:", colors)

	colors = remove(colors, 1)
	fmt.Println("removed item:", colors)

	sort.Strings(colors) // sorts by Alphabetical ascending order
	fmt.Println("soreted:", colors)
}

func remove(slice []string, i int) []string {
	return append(slice[:i], slice[i+1:]...) 
	// slice[:i] - keep everyting before i
	// slice[i+1:] - keep everything after i
	// ... - unpack the second slice into individual arguments for append()
}
