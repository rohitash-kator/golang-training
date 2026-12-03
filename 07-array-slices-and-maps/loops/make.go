package main

import "fmt"

type floatMap map[string]float64

func (m floatMap) output() {
	fmt.Println(m)
}

func main() {
	usernames := make([]string, 2, 3) // Create a slice with 2 elements and a capacity of 3
	// usernames := []string{}

	usernames[0] = "itsrkator"
	usernames[1] = "intact.infinity"
	usernames = append(usernames, "hey.auspicious")
	usernames = append(usernames, "rohitashkator")

	fmt.Println("Usernames:", usernames)

	for index, username := range usernames {
		fmt.Println("Index:", index)
		fmt.Println("Username: ", username)
	}

	courseRatings := make(floatMap, 2) // Create a map with 2 key-value pairs

	courseRatings["JavaScript"] = 4.7
	courseRatings["Golang"] = 4.8
	courseRatings["React"] = 4.9
	courseRatings["Angular"] = 4.4

	courseRatings.output()

	for courseName, rating := range courseRatings {
		fmt.Println("Key: ", courseName)
		fmt.Println("Value", rating)
	}
}
