package main

import (
	"fmt"

	"example.com/getting-started/calculations"
)

func main() {
	fmt.Println("Hello, World!")

	result, err := calculations.Divide(12, 5)

	if err != nil {
		panic(err)
	}

	fmt.Println(result)
}
