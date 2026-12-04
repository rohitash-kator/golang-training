package main

import "fmt"

func main() {

	numbers := []int{1, 3, 5, 2, 7}

	sum := sumUp(numbers[0], numbers[1:]...) // Spreading Slice into individual arguments using ...
	anotherSum := sumUp(2, 4, 5, 7, 2, 4)

	fmt.Println(sum)
	fmt.Println(anotherSum)

}

func sumUp(firstNumber int, otherNumbers ...int) int { // Variadic function is a function that takes a variable number of arguments. ... is used to pass a variable number of arguments to the function.
	sum := firstNumber

	for _, val := range otherNumbers {
		sum += val
	}

	return sum
}
