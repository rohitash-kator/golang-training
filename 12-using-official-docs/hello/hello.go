package main

import (
	"fmt"
	"log"

	"example.com/greetings"
)

func main() {
	log.SetPrefix("Greetings: ")
	log.SetFlags(1)

	message, err := greetings.Hello("Virat Kohli")

	if err != nil {
		log.Fatal(err)
		// panic(err)
	}

	fmt.Println(message)

	names := []string{"Harbajan Singh", "Mahendra Singh Dhoni", "Anushka Sharma", "Ajay Devgan"}

	messages, err := greetings.Hellos(names)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(messages)

	// for name, greeting := range messages {
	// 	fmt.Printf("%v: %v\n", name, greeting)
	// }
}
