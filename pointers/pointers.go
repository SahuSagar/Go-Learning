package main

import "fmt"

func add(n int) {
	n += 10
	fmt.Println("value inside add func ======", n)
}

func addWithPointer(n *int) {
	*n += 10
	fmt.Println("value inside addWithPointer func ======", *n)
}

type Person struct {
	Name string
	Age  int
}

func changeAge(p *Person, age int) {
	p.Age += age
}

func main() {
	fmt.Println("Pointers ==========")

	// var p *int
	// x := 10
	// p = &x
	// fmt.Println("Value of x:", x)
	// fmt.Println("Address of x:", p)
	// fmt.Println("value of p ", *p)
	// *p = 20
	// fmt.Println("Value of x after change:", x)

	// a := 42
	// fmt.Println("Value of a before add function:", a)
	// add(a)
	// addWithPointer(&a)
	// fmt.Println("Value of a after add function:", a)

	// cp := new(bool)
	// fmt.Println("Value of cp before assignment:", *cp)
	// fmt.Println("Address of cp:", cp)
	// *cp = true
	// fmt.Println("Value of cp after assignment:", *cp)

	// var person = Person{
	// 	Name: "John",
	// 	Age:  30,
	// }

	person := Person{
		Name: "John",
		Age:  30,
	}
	p := &person
	// fmt.Println(p.Name, p.Age)
	changeAge(p, 1)
	// fmt.Println(p.Name, p.Age)

	// p.Age = 25
	// fmt.Println("Person after change:", person)

	np := new(int)
	// var np *int
	fmt.Println(np == nil)
	fmt.Println(*np)

}
