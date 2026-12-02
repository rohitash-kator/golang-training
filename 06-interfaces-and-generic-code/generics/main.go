package main

import (
	"encoding/json"
	"fmt"
)

type AnyStruct struct {
	FirstValue  any `json:"value_1"`
	SecondValue any `json:"value_2"`
}

func main() {
	result := add(1, 2.5)

	fmt.Println(result)

	printValue(result)
	printValue("Hello, World!")

	jsonText, err := json.Marshal(concatAndStringify(1, "Hello, World"))

	if err != nil {
		fmt.Println("Error:", err)
	}

	printValue(string(jsonText))
}

// Generics
func add[T int | float64 | string](a, b T) T {
	return a + b
}

func printValue[T interface{}](value T) {
	fmt.Println(value)
}

func concatAndStringify[T interface{}, K any](arg1 T, arg2 K) any {
	return AnyStruct{
		FirstValue:  arg1,
		SecondValue: arg2,
	}
}
