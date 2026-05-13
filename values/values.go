package main

import "fmt"

type user struct {
	name string
	age  int
}

func main() {
	println("Hello, World!")
	// fmt.Println("hey bro")
	// fmt.Println(2 + 4)
	// fmt.Println(true)
	// fmt.Println(true && false)
	// fmt.Println(true || false)
	// fmt.Println(474.78)

	// var a int = 12
	// var b float64 = 3.13
	// var u user = user{
	// 	name: "Sahil",
	// 	age:  24,
	// }
	// name := "MTB"
	// isActivated := true
	// var s, h, i = 1, 34, "heelo"
	// age, isLogin, local := 24, true, "India"

	var (
		age1  int    = 23
		limit string = "10"
	)

	var a, b, c int
	fmt.Println(a, b, c)

	fmt.Printf("%d\n", age1)
	fmt.Printf("%s\n", limit)

	// fmt.Printf("%d\n", age)
	// fmt.Printf("%t\n", isLogin)
	// fmt.Printf("%s\n", local)

	// fmt.Printf("%d %d %s\n", s, h, i)

	// fmt.Printf("%d\n", a)
	// fmt.Printf("%v\n", b)
	// fmt.Printf("%+v\n", u)
	// fmt.Printf("%s\n", name)
	// fmt.Printf("%t\n", isActivated)
	// fmt.Printf("%T\n", name)
	// fmt.Printf("%T\n", isActivated)
	// fmt.Printf("Binary representation of a %b\n", a)
}
