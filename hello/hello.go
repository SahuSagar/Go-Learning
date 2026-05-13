package main

import (
	"fmt"
	"log"

	"example/greetings"
)

func main() {

	// fmt.Println("hello")
	// fmt.Println("hey there")
	// fmt.Println(quote.Glass())
	names := []string{"Sahil", "Mat", "Jhon"}
	message, err := greetings.MultiGreetings(names)

	if err != nil {
		log.Fatalln(err)
	}

	for name, message := range message {
		fmt.Printf("%v: %v\n", name, message)
	}

	// fmt.Println(message)

}
