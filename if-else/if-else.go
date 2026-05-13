package main

import "fmt"

func main() {
	isLocked := false

	if isLocked {
		fmt.Println("locked ==========")
	} else {
		fmt.Println("released =========")
	}

	if num := 90; num < 0 {
		fmt.Println("horrrryyyy")
	} else if num < 10 {
		fmt.Println("less than 10 =========", num)
	} else {
		fmt.Println("large number ==========", num)
	}
}
