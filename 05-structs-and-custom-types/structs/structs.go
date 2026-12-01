package main

import (
	"fmt"

	"example.com/structs/user"
)

func main() {
	userFirstName := getUserData("Please enter your first name: ")
	userLastName := getUserData("Please enter your last name: ")
	UserBirthDate := getUserData("Please enter your birthdate (MM/DD/YYYY): ")

	var appUser *user.User

	appUser, err := user.New(userFirstName, userLastName, UserBirthDate)

	// Alternate struct initialization (Important: The order must be kept)
	// appUser = User{
	// 	userFirstName,
	// 	userLastName,
	// 	UserBirthDate,
	// 	time.Now(),
	// }

	if err != nil {
		fmt.Println(err)
		return
	}

	admin := user.NewAdmin("test@test.com", "test@123")

	admin.OutputUserDetails()
	admin.ClearUserName()
	admin.OutputUserDetails()

	// ... do something awesome with that gathered data!

	appUser.OutputUserDetails()
	appUser.ClearUserName()
	appUser.OutputUserDetails()

}

func getUserData(promptText string) string {
	fmt.Print(promptText)
	var value string

	fmt.Scanln(&value)

	return value
}
