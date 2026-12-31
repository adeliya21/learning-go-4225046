package main

import (
	"fmt"
	"io"
	"net/http"
)

const url = "http://services.explorecalifornia.org/json/tours.php"

func main() {
	fmt.Println("Network requests")

	// step 1: Create cleint and req
	client := http.Client{}
	req, err := http.NewRequest("GET", url, nil)
	checkError(err)

	// step 2: Set req header
	req.Header.Set("User-Agent", "")

	// step 3: Get resp and close resp
	resp, err := client.Do(req)
	checkError(err)
	defer resp.Body.Close()
	fmt.Printf("Response type is: %T.\n", resp)

	// step 4: Save resp into bytes var
	bytes, err := io.ReadAll(resp.Body)
	checkError(err)

	// step 5: Convert bytes to string
	content := string(bytes)
	fmt.Println(content)
}

func checkError(err error) {
	if err != nil {
		panic(err)
	}
}
