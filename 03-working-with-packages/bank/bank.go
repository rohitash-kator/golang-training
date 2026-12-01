package main

import (
	"fmt"

	"example.com/bank/file_operations"
	"github.com/Pallinder/go-randomdata"
)

const FILE_NAME = "bank_balance.txt"

func main() {
	var accountBalance, err = file_operations.ReadFloatFromFile(FILE_NAME)

	if err != nil {
		fmt.Println("Error:")
		fmt.Println(err)
		fmt.Println("----------------------")

		// panic("Can't continue, sorry.")

	}

	fmt.Println("Welcome to Go Bank!")
	fmt.Println("React us 24/7", randomdata.PhoneNumber())

outer:
	for {
		showOptions()

		var userChoice int64

		fmt.Print("Enter your choice: ")
		fmt.Scan(&userChoice)

		switch userChoice {
		case 1:
			fmt.Println("Your current balance is:", accountBalance)
		case 2:
			var depositAmount float64
			fmt.Print("Enter deposit amount: ")
			fmt.Scan(&depositAmount)

			if depositAmount <= 0 {
				fmt.Println("Invalid amount provided. The deposit amount must be greater than 0.")
				continue
			}

			accountBalance += depositAmount

			file_operations.WriteFloatToFile(accountBalance, FILE_NAME)

			fmt.Println("Account balance updated! New balance amount:", accountBalance)
		case 3:
			var withdrawAmount float64
			fmt.Print("Enter withdraw amount: ")
			fmt.Scan(&withdrawAmount)

			if withdrawAmount <= 0 {
				fmt.Println("Invalid amount provided. The withdraw amount must be greater than 0.")
				continue
			}

			if withdrawAmount > accountBalance {
				fmt.Println("Invalid amount provided. You can't withdraw greater than account balance.")
				continue
			}

			accountBalance -= withdrawAmount

			file_operations.WriteFloatToFile(accountBalance, FILE_NAME)

			fmt.Println("Account balance updated! New balance amount:", accountBalance)
		case 4:
			fmt.Println("Exiting...")
			break outer
		default:
			fmt.Printf("Invalid choice. Enter correct choice. Your choice: %v\n", userChoice)

		}
	}

	fmt.Println("Thanks for banking with us. Hope you liked our services. See you soon! Goodbye.")
}
