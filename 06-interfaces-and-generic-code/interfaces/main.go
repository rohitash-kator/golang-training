package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"example.com/interfaces/note"
	"example.com/interfaces/todo"
)

type Saver interface {
	Save() error
}

// type Displayer interface {
// 	Display()
// }

type Outputtable interface {
	Saver
	Display()
}

// type Outputtable interface {
// 	Save() error
// 	Display()
// }

func main() {

	printSomething(1)
	printSomething("Hello")
	printSomething(1.5)

	title, content := getNoteData()
	todoText := getUserInput("Enter Todo text: ")

	todo, err := todo.New(todoText)

	if err != nil {
		fmt.Println(err)
		return
	}

	printSomething(todo)

	userNote, err := note.New(title, content)

	if err != nil {
		fmt.Println(err)
		return
	}

	err = outputData(todo)

	if err != nil {
		return
	}

	err = outputData(userNote)

	if err != nil {
		return
	}

}

func printSomething(value interface{}) { // Alternative: Can be used `any` instead of `interface{}` to assign any type
	intVal, ok := value.(int)

	if ok {
		fmt.Println("Integer -> ", intVal)
		return
	}

	floatVal, ok := value.(float64)

	if ok {
		fmt.Println("Float -> ", floatVal)
	}

	stringVal, ok := value.(string)

	if ok {
		fmt.Println("String -> ", stringVal)
	}

	// switch value.(type) {
	// case int:
	// 	fmt.Println("Integer:", value)
	// case float64:
	// 	fmt.Println("Float:", value)
	// case string:
	// 	fmt.Println("String:", value)
	// }
}

func outputData(data Outputtable) error {
	data.Display()
	return saveData(data)
}

func saveData(data Saver) error {
	err := data.Save()

	if err != nil {
		fmt.Println("Saving the data failed!")
		return err
	}

	fmt.Println("Saving the data succeeded!")
	return nil
}

func getNoteData() (string, string) {
	title := getUserInput("Enter note title: ")
	content := getUserInput("Enter note content: ")

	return title, content
}

func getUserInput(prompt string) string {
	fmt.Print(prompt)

	// Can be used only for single word
	// var inputValue string
	// fmt.Scanln(&inputValue)

	// For longer text input having spaces and much more
	reader := bufio.NewReader(os.Stdin)
	text, err := reader.ReadString('\n')

	if err != nil {
		return ""
	}

	text = strings.TrimSuffix(text, "\n")
	text = strings.TrimSuffix(text, "\r")

	return text
}
