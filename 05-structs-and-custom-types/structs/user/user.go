package user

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

// type Admin struct {
// 	Email    string
// 	Password string
// 	User     User // Explicit struct embedding similar to inheritance
// }

type Admin struct {
	Email    string
	Password string
	User     // Anonymous struct embedding (don't have the name of the embedded struct name)
}

func (u *User) OutputUserDetails() {
	// ...

	fmt.Println(u.firstName, u.lastName, u.birthDate, u.createdAt)
}

// Important: Must use the reference while working with the struct to update itself
func (u *User) ClearUserName() {
	u.firstName = ""
	u.lastName = ""
}

func NewAdmin(email, password string) Admin {
	return Admin{
		Email:    email,
		Password: password,
		User: User{
			firstName: "ADMIN",
			lastName:  "ADMIN",
			birthDate: "---",
			createdAt: time.Now(),
		},
	}
}

func New(firstName, lastName, birthDate string) (*User, error) {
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
