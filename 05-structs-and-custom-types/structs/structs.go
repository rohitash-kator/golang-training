package main

import (
	"errors"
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

	fmt.Println(u.firstName, u.lastName, u.birthDate, u.createdAt)
}

func (u *User) clearUserName() {
	u.firstName = ""
	u.lastName = ""
}

func newUser(firstName, lastName, birthDate string) (*User, error) {
	if firstName == "" || lastName == "" || birthDate == "" {
		return nil, errors.New("First name, last name and birth date are required")
	}

	return &User{
		firstName: firstName,
		lastName:  lastName,
		birthDate: birthDate,
		createdAt: time.Now(),
	}, nil
}

func main() {
	userFirstName := getUserData("Please enter your first name: ")
	userLastName := getUserData("Please enter your last name: ")
	UserBirthDate := getUserData("Please enter your birthdate (MM/DD/YYYY): ")

	var appUser *User

	appUser, err := newUser(userFirstName, userLastName, UserBirthDate)

	// Alternate struct initialization (Important: The order must be kept)
	// appUser = User{
	// 	userFirstName,
	// 	userLastName,
	// 	UserBirthDate,
	// 	time.Now(),
	// }

	// ... do something awesome with that gathered data!

	if err != nil {
		fmt.Println(err)
		return
	}

	appUser.outputUserDetails()
	appUser.clearUserName()
	appUser.outputUserDetails()

}

func getUserData(promptText string) string {
	fmt.Print(promptText)
	var value string

	fmt.Scanln(&value)

	return value
}
