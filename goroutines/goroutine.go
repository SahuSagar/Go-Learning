package main

import (
	"fmt"
	"time"
)

func hello() {
	fmt.Println("Hello from goroutine!")
	// time.Sleep(2000 * time.Millisecond)
	fmt.Println("Goroutine finished execution.")
}

func sayHello() {
	fmt.Println("Hello from sayHello function!")
	time.Sleep(1000 * time.Millisecond)
}

func main() {
	fmt.Println("go routines =======")
	go hello()
	go sayHello()
	time.Sleep(1000 * time.Millisecond)

}
