package main

import (
	"errors"
	"fmt"
	"os"
)

const FILE_NAME = "financial_records.txt"

func main() {
	revenue, revenueErr := getUserInput("Revenue")
	if revenueErr != nil {
		fmt.Println(revenueErr.Error())
		return
		// panic(err)
	}

	expenses, expensesErr := getUserInput("Expenses")
	if expensesErr != nil {
		fmt.Println(expensesErr.Error())
		return
		// panic(err)
	}

	taxRate, taxRateErr := getUserInput("Tax Rate")
	if taxRateErr != nil {
		fmt.Println(taxRateErr.Error())
		return
		// panic(err)
	}

	ebt, eat, ratio := calculateFinances(revenue, expenses, taxRate)

	fmt.Printf("Earning before tax: %.1f\n", ebt)
	fmt.Printf("Earning after tax (profit): %.1f\n", eat)
	fmt.Printf("Ratio (EBT/profit): %.3f\n", ratio)

	err := writeResultsToFile(revenue, expenses, taxRate, ebt, eat, ratio)
	if err != nil {
		fmt.Printf("Failed to write to file")

		panic(err)
	} else {
		fmt.Println("Successfully wrote the calculations to the file.")
	}

}

func writeResultsToFile(revenue float64, expenses float64, taxRate float64, ebt float64, profit float64, ratio float64) error {
	fileContent := fmt.Sprintf("Revenue: %.1f\nExpenses: %.1f\nTax Rate: %.1f\nEarnings before taxes: %.1f\nEarnings after taxes (profit): %.1f\nratio (EBT/Profit): %.3f\n", revenue, expenses, taxRate, ebt, profit, ratio)

	err := os.WriteFile(FILE_NAME, []byte(fileContent), 0644)

	if err != nil {
		return errors.New("Failed to write results to the file.")
	}

	return nil
}

func getUserInput(fieldName string) (float64, error) {
	var fieldValue float64
	fmt.Printf("Enter %v: ", fieldName)
	fmt.Scan(&fieldValue)

	if fieldValue <= 0 {
		return 0, errors.New("Provide a non zero positive number.")
	}

	return fieldValue, nil
}

func calculateFinances(revenue float64, expenses float64, taxRate float64) (float64, float64, float64) {
	ebt := revenue - expenses
	eat := ebt * (1 - taxRate/100) // Profit
	ratio := ebt / eat

	return ebt, eat, ratio
}
