package main

import (
	"fmt"
	"reflect"
)

type person struct {
	name string
	age  int
}

type Rectangle struct {
	width  float64
	height float64
}

// Method with value receiver
func (r Rectangle) area() float64 {
	return r.width * r.height
}

func (r *Rectangle) scale(factor float64) {
	r.width *= factor
	r.height *= factor
}

var dog = struct { // here we can't do dog := struct {} because it's a global variable
	name  string
	breed string
}{
	name:  "Buddy",
	breed: "Golden Retriever",
}

func getConfig() struct {
	Host string
	Port int
} {
	return struct {
		Host string
		Port int
	}{
		Host: "localhost",
		Port: 8080,
	}
}

var testCases = []struct { // slice structs
	Input    string
	Expected int
}{
	{"hello", 5},
	{"world", 5},
	{"", 0},
}

type BankAccount struct {
	AccountNumber string
	Balance       float64
}

func newAccount(accountNumber string, initialBalance float64) *BankAccount {
	return &BankAccount{
		AccountNumber: accountNumber,
		Balance:       initialBalance,
	}
}

func (a *BankAccount) deposit(amount float64) {
	a.Balance += amount
}

func (a *BankAccount) getBalance() float64 {
	return a.Balance
}

type sameStruct struct {
	Name string
	Age  int
}

type Manas struct {
	Name     string `json:"name" validate:"required,name,min=3,max=20"`
	Age      int    `json:"age"`
	Password string `json:"password,omitempty"`
	Internal string `json:"-"` // this field will be ignored during JSON marshalling
}

func main() {
	// fmt.Println(dog)
	config := getConfig()
	fmt.Println(config)

	// p1 := person{name: "Alice", age: 30}
	// fmt.Println(p1.name, p1.age)

	// p2 := person{}
	// p2.name = "Bob"
	// fmt.Println(p2)

	// var p3 person
	// fmt.Println(p3)
	// p3.name = "Charlie"
	// fmt.Println(p3)

	// p4 := new(person)
	// fmt.Println(p4)
	// p4.name = "Dave"
	// p4.age = 40
	// fmt.Println(p4)

	// fmt.Println(person{"vi", 59})
	// fmt.Println(person{name: "ra"})
	// fmt.Println(&person{name: "li"})
	s := person{name: "vi", age: 59}
	// fmt.Println(*s)
	// fmt.Println(s)
	// fmt.Println((*s).name)
	// fmt.Println(s.name)

	sp := &s
	// fmt.Println(sp)
	// fmt.Println(sp.name)
	sp.name = "ra"
	// fmt.Println(s.name)

	// car := struct {
	// 	Name   string
	// 	Brand  string
	// 	Engine string
	// }{
	// 	Name:   "civic",
	// 	Brand:  "honda",
	// 	Engine: "vtec",
	// }

	// fmt.Println(car)

	// v := reflect.ValueOf(car)
	// t := reflect.TypeOf(car)

	// fmt.Println("Type:", t)
	// fmt.Println("Value:", v)

	// for i := 0; i < v.NumField(); i++ {
	// 	fieldName := t.Field(i).Name
	// 	fieldValue := v.Field(i).Interface()
	// 	fmt.Printf("%s: %v\n", fieldName, fieldValue)
	// }

	// Nested struct
	type Address struct {
		City    string
		Country string
	}

	type Employee struct {
		Name    string
		Age     int
		Address Address
	}

	e := &Employee{
		Name: "Alice",
		Age:  30,
		Address: Address{
			City:    "New York",
			Country: "USA",
		},
	}

	// fmt.Printf("Employee: %+v\n", e)
	e.Name = "Bob"
	// e.Address.City = "Los Angeles"
	// fmt.Printf("Updated Employee: %+v\n", e)

	// updateEmployee := func(name string, e *Employee) *Employee {
	// 	e.Name = name
	// 	return e
	// }

	// result := updateEmployee("Charlie", e)
	// fmt.Printf("Updated Employee: %+v\n", result)
	// fmt.Println("original after update ============", e)

	r := Rectangle{
		width:  5,
		height: 10,
	}
	// fmt.Println(r)
	// fmt.Println(r.area())
	r.scale(2)
	// fmt.Println(r)
	// fmt.Println(r.area())

	type point struct {
		x, y int
	}

	// p1 := point{2, 3}
	// p2 := point{2, 3}

	// fmt.Println(p1 == p2) // true because all fields are equal

	// a1 := newAccount("AB123", 23)
	// fmt.Println(a1)
	// a1.deposit(100)
	// fmt.Println(a1.getBalance())

	// var someStruct struct{}
	// fmt.Println(someStruct)

	// if someStruct == (struct{}{}) {
	// 	fmt.Println("someStruct is nil")
	// }
	// fmt.Println(sameStruct{})

	// ss := sameStruct{
	// 	Name: "vi",
	// 	Age:  23,
	// }
	// fmt.Println(ss)

	set := make(map[string]struct{})
	set["apple"] = struct{}{}
	set["banana"] = struct{}{}

	// fmt.Println(set)

	mn := Manas{
		Name: "kal",
		Age:  15,
	}
	fmt.Printf("Manas: %+v\n", mn)

	t := reflect.TypeOf(mn)
	fmt.Println(t.Name())
	fmt.Println(t.Kind())
	field := t.Field(0)
	fmt.Println(field)
	// // fmt.Println(field.Name)
	// fmt.Println(field.Tag)
	// fmt.Println(field.Tag.Lookup("validate"))
	// fmt.Println(field.Tag.Get("validate"))

	// if m, err := json.Marshal(mn); err != nil {
	// 	fmt.Println("Error marshalling Manas:", err)
	// } else {
	// 	fmt.Printf("Manas JSON: %s\n", m)
	// }

}
