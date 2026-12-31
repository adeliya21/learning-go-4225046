package main

import (
	"fmt"
	"io"
	"os"
)

func main() {
	fmt.Println("Files")
	fileName := "./fromSting.txt"
	file, err := os.Create(fileName) // create file
	defer file.Close() // defer - wait until evrything is done and only then clos the file
	checkError(err)

	length, err := io.WriteString(file, "Hello from Go!") // write into file
	fmt.Printf("Wrote a file with %v characters.\n", length)

	readFile(fileName)
}

func checkError(err error) {
	if err != nil {
		panic(err)
	}
}

func readFile(fileName string) {
	data, err := os.ReadFile(fileName) // read file
	checkError(err)
	fmt.Println("Text read from file:", string(data))
}