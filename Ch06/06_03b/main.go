package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
)

const url = "http://services.explorecalifornia.org/json/tours.php"

func main() {
	// 1: Get JSON content from HTTP
	content := readHttpContent()
	//fmt.Print(content)

	// 2: Get slice from JSON content
	tours := toursFromJSON(content)

	// 3: For loop through slice
	for _, tour := range tours {
		price, _ := strconv.ParseFloat(strings.TrimSpace(tour.Price), 16)
		fmt.Println(tour.Name, price)
	}
}

func toursFromJSON(content string) []Tour {
	// step 1: create slice
	tours := make([]Tour, 0)

	// step 2: create decoder and check for tokenization
	decoder := json.NewDecoder(strings.NewReader(content))
	_, err := decoder.Token() // checks for JSON consistency formating
	checkError(err)

	// step 3: crate iterrating var
	var tour Tour

	// step 4: for loop in JSON content using decoder to append items to slice
	for decoder.More() {
		err := decoder.Decode(&tour) //parses tour obj and puts its values into matching fields of Tour struct
		checkError(err)
		tours = append(tours, tour) 
	}

	// step 5: return slice
	return tours
}

func readHttpContent() string {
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
	fmt.Printf("Response type:%T\n", resp)

	// step 4: Save resp into bytes var
	bytes, err := io.ReadAll(resp.Body)
	checkError(err)
	return string(bytes)

}

func checkError(err error) {
	if err != nil {
		panic(err)
	}
}

type Tour struct {
	Name, Price string
}