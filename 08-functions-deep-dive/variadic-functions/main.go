package main

import "fmt"

func main() {

	numbers := []int{1, 3, 5, 2, 7}

	sum := sumUp(numbers...)
	anotherSum := sumUp(2, 4, 5, 7, 2, 4)

	fmt.Println(sum)
	fmt.Println(anotherSum)

}

func sumUp(numbers ...int) int {
	sum := 0

	for _, val := range numbers {
		sum += val
	}

	return sum
}
