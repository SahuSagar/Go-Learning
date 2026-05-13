package main

import "fmt"

type Speaker interface {
	speak() string
}

type Dog struct {
	name string
}

func (d Dog) speak() string { // here dog implements the Speaker interface by defining the speak method
	return d.name + " says Woof!"
}

type Shape interface {
	area() float64
}

type circle struct {
	radius float64
}

type square struct {
	side float64
}

func (c circle) area() float64 {
	return 3.14 * c.radius * c.radius
}

func (s square) area() float64 {
	return s.side * s.side
}

// Interface as Function Parameter - This function takes a Shape interface as a parameter, allowing it to accept any type that implements the area method.
func calculateArea(s Shape) float64 {
	return s.area()
}

func emptyInterfaceExample() {
	var i interface{}

	i = 43
	fmt.Println("Integer value:", i)

	i = "Hello, World!"
	fmt.Println("String value:", i)

	mixedSlice := []interface{}{42, "Go", 3.14, true}
	fmt.Println(mixedSlice...)
}

func checkType(i interface{}) {
	switch v := i.(type) {
	case int:
		fmt.Println("Integer value:", v)
	case string:
		fmt.Println("String value:", v)
	case float64:
		fmt.Println("Float value:", v)
	default:
		fmt.Println("Unknown type")
	}

}

// Multiple Interfaces - A type can implement multiple interfaces. In this example, the person struct implements both the Reader and Writer interfaces by defining the read and write methods.
type Walker interface {
	walk() string
}

type Talker interface {
	talk() string
}

type person struct {
	name string
}

func (p person) walk() string {
	return p.name + " walks!"
}

func (p person) talk() string {
	return p.name + " talks!"
}

// Interface Embedding - Interfaces can embed other interfaces, allowing you to create more complex interfaces by combining simpler ones. In this example, the ReadWriter interface embeds both the Reader and Writer interfaces, meaning any type that implements ReadWriter must implement both read and write methods.
type Reader interface {
	read() string
}

type Writer interface {
	write(data string)
}

type ReaderWriter interface {
	Reader
	Writer
}

type file struct {
	content string
}

func (f *file) read() string {
	return f.content
}

func (f *file) write(data string) {
	f.content = data
}

// Concrete Example

type Payment interface {
	pay(amount float64) string
}

type CreditCard struct {
	cardNumber string
}

func (c CreditCard) pay(amount float64) string {
	return fmt.Sprintf("Paid %.2f using credit card %s\n", amount, c.cardNumber)
}

type UPI struct {
	upiID string
}

func (u UPI) pay(amount float64) string {
	return fmt.Sprintf("Paid %.2f using UPI ID %s\n", amount, u.upiID)
}

func processPayment(p Payment, amount float64) {
	fmt.Println(p.pay(amount))
}

func main() {
	fmt.Println("interfaces ==========")

	// d := Dog{
	// 	name: "bogo",
	// }
	// fmt.Println(d.speak())

	// c := circle{radius: 3}
	// s := square{side: 4}

	// fmt.Println("circle area  =========", calculateArea(c))
	// fmt.Println("square area  =========", calculateArea(s))

	// emptyInterfaceExample()

	// var i interface{} = "true"
	// var x any = 34
	// b := interface{}(10)
	// fmt.Println(b)

	// fmt.Println(i)
	// fmt.Println(x)

	// if s, ok := i.(string); ok {
	// 	fmt.Println("Successfully converted i to string:", s, ok)
	// } else {
	// 	fmt.Println("Failed to convert i to string")
	// }

	// checkType(x)

	// p := person{name: "Alice"}
	// var w Walker = p
	// var r Talker = p

	// fmt.Println(w.walk())
	// fmt.Println(r.talk())

	// var rw ReaderWriter = &file{}

	// rw.write("Hello, World!")
	// fmt.Println(rw.read())

	cc := CreditCard{cardNumber: "1234-5678-9012-3456"}
	upi := UPI{upiID: "alice@bank"}

	processPayment(cc, 60.9)
	processPayment(upi, 75.9)

}
