package todo

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

type Todo struct {
	Text string `json:"text"`
}

func (todo Todo) Display() {
	fmt.Println(todo.Text)
}

func (t Todo) Save() error {
	fileName := "todo.json"

	jsonText, err := json.Marshal(t)

	if err != nil {
		return err
	}

	return os.WriteFile(fileName, jsonText, 0644)
}

func New(content string) (Todo, error) {
	if content == "" {
		return Todo{}, errors.New("Invalid input value.")
	}

	return Todo{
		Text: content,
	}, nil
}
