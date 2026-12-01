package main

import (
	"fmt"
	"time"
)

type User struct {
	firstName string
	lastName  string
	birthDate string
	createdAt time.Time
}

func (u *User) outputUserDetails() {
	// ...

	fmt.Println((*u).firstName, u.lastName, u.birthDate, u.createdAt)
}

func main() {
	userFirstName := getUserData("Please enter your first name: ")
	userLastName := getUserData("Please enter your last name: ")
	UserBirthDate := getUserData("Please enter your birthdate (MM/DD/YYYY): ")

	var appUser User

	appUser = User{
		firstName: userFirstName,
		lastName:  userLastName,
		birthDate: UserBirthDate,
		createdAt: time.Now(),
	}

	// Alternate struct initialization (Important: The order must be kept)
	// appUser = User{
	// 	userFirstName,
	// 	userLastName,
	// 	UserBirthDate,
	// 	time.Now(),
	// }

	// ... do something awesome with that gathered data!

	appUser.outputUserDetails()

}

func getUserData(promptText string) string {
	fmt.Print(promptText)
	var value string

	fmt.Scan(&value)

	return value
}
