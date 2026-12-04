package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"example.com/note_practice/note"
)

func main() {
	title, content := getNoteData()

	var userNote note.Note
	userNote, err := note.New(title, content)

	if err != nil {
		fmt.Println(err)
		return
	}

	userNote.Display()
	err = userNote.Save()

	if err != nil {
		fmt.Println("Saving the note failed!")
		return
	}

	fmt.Println("Saving the note succeeded!")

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
