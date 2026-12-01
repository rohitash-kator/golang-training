package main

import "fmt"

func main() {
	age := 32 // regular variable

	// fmt.Println("Age:", age)
	// fmt.Println(getAdultYears(age))

	agePointer := &age

	fmt.Println("Age:", *agePointer)
	getAdultYears(agePointer)

	fmt.Println("Adult age:", age)

}

// func getAdultYears(age int) int {
// 	return age - 18
// }

func getAdultYears(age *int) {
	*age = *age - 18
}
