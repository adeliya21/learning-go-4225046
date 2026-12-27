package main

import (
	"fmt"
	"sort"
)

func main() {
	fmt.Println("Maps")

	states := make(map[string]string)
	fmt.Println("states:", states)

	states["WA"] = "Washington"
	states["OR"] = "Oregon"
	states["CA"] = "California"
	fmt.Println("states:", states) // since keys are strings, it prints map's values in Alphabetical order of keys

	california := states["CA"]
	fmt.Println(california)

	delete(states, "OR")
	fmt.Println("delete by key:", states)

	states["NY"] = "New York"
	fmt.Println("added new key-pair:", states)

	// For loop can't be relied to output map values to be sorted by its keys
	// By default it is unordered
	for k, v := range states {
		fmt.Printf("%v: %v\n", k, v)
	}

	// For loop with guarantied ordered output of map values requires to sort slice of keys first
	
	//Create slice of keys
	keys := make([]string, len(states))
	i := 0
	for k := range states {
		keys[i] = k
		i++
	}

	// Sort slice of keys
	sort.Strings(keys)
	fmt.Println("\nSorted slice of keys")

	// Loop through states using sorted slice of keys
	for i := range keys {
		fmt.Println(states[keys[i]])
	}
}
