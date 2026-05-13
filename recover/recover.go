package main

import "fmt"

func makePanic() {
	panic("something bad happened")
}

func main() {
	fmt.Println("recover in golang =======")

	// defer func() {
	// 	if r := recover(); r != nil {
	// 		fmt.Println("Recovered from panic:", r)
	// 	}

	// }()

	// makePanic()

	// fmt.Println("after panic ============")

	fmt.Printf("bool: %t\n", true)

}
