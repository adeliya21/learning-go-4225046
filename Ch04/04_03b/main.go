package main

import "fmt"

func main() {

	// ----------------- For loop in Slice --------------------
	colors := []string{"Red", "Green", "Blue"}

	// For + Tab automatically creates for loop broiler template
	for i := 0; i < len(colors); i++ {
		println(colors[i])
	}


	// For loop using range. Note: i is index, not item in colors
	// for i := range colors {
	// 	println(colors[i])
	// }

	// For loop using range and both index and item iterrators
	// for _, color := range colors {
	// 	println(color)
	// }

	// -------------------- For loop in Map ------------------
	states := make(map[string]string)
	states["WA"] = "Washington"
	states["OR"] = "Oregon"
	states["CA"] = "California"

	//For loop in map
	for state, _ := range states {
		println(states[state])
	}
	
	// Similar for loop in map, just diffrent iterrative values used
	// for k, v := range states {
	// 	println(states[k])
	// }

	// ---------------- For loop with bool value == While loop -----------
	value := 0
	sum := 0
	for value < 5 {
		sum += value
		fmt.Printf("Value: %v\n", value)
		fmt.Printf("Sum: %v\n", sum)
		value++ // use this to avoid infinite loop
	}

	// ------------------------- goto in For loop --------------------
	sum = 1
	for sum < 1000 {
		sum += sum
		if sum > 200 {
			goto theEnd // goto Label
		}
	}
	theEnd : println("end of program")
	fmt.Printf("Sum: %v\n", sum)

}
