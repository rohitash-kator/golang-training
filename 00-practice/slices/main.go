package main

import (
	"fmt"
)

// 7.a.
type Product struct {
	id    string
	title string
	price float64
}

func main() {
	// 1.
	// var hobbies [3]string = [3]string{"Reading", "Movies", "Traveling"}
	hobbies := [3]string{"Reading", "Movies", "Traveling"}

	fmt.Println("1. My Hobbies:", hobbies)

	// 2.
	fmt.Println("2.a. My first Hobby:", hobbies[0])
	fmt.Println("2.b. My rest Hobbies:", hobbies[1:3])
	// fmt.Println("2.b. My rest Hobbies:", hobbies[1:]) // Alternative approach

	// 3.
	mainHobbies := hobbies[0:2]
	// slicedHobbies := hobbies[:2] // Alternative approach

	fmt.Println("3. My first two hobbies (Slices):", mainHobbies)

	// 4.
	updatedMainHobbies := mainHobbies[1:3]

	fmt.Println("4. My hobbies (Re-Slices to contain the original array up to the last element):", updatedMainHobbies)

	// 5.
	courseGoals := []string{"Expert in Golang", "Advanced Backend Go Developer"}
	fmt.Println("5. Course Goals (Dynamic Slices):", courseGoals)

	// 6.a.
	courseGoals[1] = "Senior Go Backend Engineer"
	fmt.Println("6.a. Course Goals (Updated second element):", courseGoals)

	// 6.b.
	courseGoals = append(courseGoals, "Advanced Go Developer")
	fmt.Println("6.b. Course Goals (Added third Element):", courseGoals)

	// 7.b.
	products := []Product{
		{
			id:    "mama_earth_face_wash_123",
			title: "MamaEarth Vitamin C & Turmeric Face Wash",
			price: 599.99,
		},
		{
			id:    "mama_earth_sunscreen_123",
			title: "MamaEarth Vitamin C sunscreen 50x Protection",
			price: 999.99,
		},
	}

	fmt.Println("7.a. Products:", products)

	newProduct := Product{
		id:    "mama_earth_sunscreen_123",
		title: "MamaEarth Vitamin C scrum",
		price: 999.99,
	}

	products = append(products, newProduct)

	fmt.Println("7.b. Updated Products:", products)
}
