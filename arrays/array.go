package main

import "fmt"

func main() {
	// var a [5]int
	// fmt.Printf("%T\n", a)
	// a[0] = 36
	// fmt.Println(a)
	// fmt.Println(a[0])
	// fmt.Println(len(a))

	// var b = [4]int{1, 2, 3}
	// fmt.Println(b)

	c := [...]int{1, 2, 3, 4}
	fmt.Println(c)
	fmt.Printf("%T\n", c)

	b := [...]int{100, 60, 3: 400, 500}
	fmt.Println("idx:", b)

	twoD := [2][3]int{
		{1, 2, 3},
		{4, 5, 6},
	}
	fmt.Println(twoD)
}
