package main

import "fmt"

func main() {
	fmt.Println(factorial(1))
	fmt.Println(factorial(2))
	fmt.Println(factorial(3))
	fmt.Println(factorial(4))
	fmt.Println(factorial(5))
	fmt.Println(factorial(6))
	fmt.Println(factorial(7))
}

func factorial(number int) int {
	// Recursive approach
	if number == 1 || number == 0 {
		return 1
	}

	return number * factorial(number-1)

	// Iterative approach
	// fact := 1
	// for i := 1; i <= number; i++ {
	// 	fact *= i
	// }

	// return fact
}
