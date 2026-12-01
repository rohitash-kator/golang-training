package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"
)

const FILE_NAME = "bank_balance.txt"

func writeBalanceToFile(balance float64) error {
	balanceString := fmt.Sprint(balance)

	return os.WriteFile(FILE_NAME, []byte(balanceString), 0644)
}

func readBalanceFromFile() (float64, error) {
	fileContentBytes, err := os.ReadFile(FILE_NAME)

	if err != nil {
		return 1000, errors.New("Failed to read balance from file.")
	}

	fileContentString := string(fileContentBytes)

	balance, err := strconv.ParseFloat(fileContentString, 64)

	if err != nil {
		return 1000, errors.New("Failed to parse stored balance value")
	}

	return balance, nil
}

func main() {
	var accountBalance, err = readBalanceFromFile()

	if err != nil {
		fmt.Println("Error:")
		fmt.Println(err)
		fmt.Println("----------------------")

		// panic("Can't continue, sorry.")

	}

	fmt.Println("Welcome to Go Bank!")

outer:
	for {
		fmt.Println("What do you want to do?")
		fmt.Println("1. Check balance")
		fmt.Println("2. Deposit money")
		fmt.Println("3. Withdraw money")
		fmt.Println("4. Exit")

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

			writeBalanceToFile(accountBalance)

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

			writeBalanceToFile(accountBalance)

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
