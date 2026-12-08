package main

import (
	"fmt"
	"time"
)

func greet(phrase string) {
	fmt.Println("Hello!", phrase)
}

func slowGreet(phrase string, doneChannel chan bool) {
	time.Sleep(3 * time.Second) // simulate a slow, long-taking task
	fmt.Println("Hello!", phrase)

	doneChannel <- true
}

func main() {
	done := make(chan bool)

	// go greet("Nice to meet you!")
	// go greet("How are you?")
	go slowGreet("How ... are ... you ...?", done)
	// go greet("This will be executed after some time as the slow function is being executed, this will take a time of 3 seconds.")

	<-done
}
