package main

import "fmt"

type str string // Assigning an alias to an build in types

// Adding methods to the build-in types using custom types
func (text str) log() {
	fmt.Println(text)
}

func main() {
	var name str = "Rohitash Kator"

	name.log()
}
