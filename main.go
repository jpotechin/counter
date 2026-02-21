package main

import (
	"fmt"
	"os"
)

func main() {

	data, _ := os.ReadFile("./words.txt") // For read access.

	fmt.Println("data:", string(data))
}
