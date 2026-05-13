package main

import "fmt"

func main() {

	// i := 1
	// for i <= 10 {
	// 	fmt.Println(i)
	// 	i++
	// }

	// for j := 1; j <= 10; j++ {
	// 	fmt.Println(j)
	// }

	// for i := range 3 {
	// 	fmt.Println(i)
	// }

	for {
		fmt.Println("Infinite loop")
		break
	}

	// for a := range 6 {
	// 	if a%2 == 0 {
	// 		continue
	// 	}
	// 	fmt.Println(a)
	// }

	for i, c := range "golang" {
		fmt.Printf("index: %d, char: %c\n", i, c)
	}

}
