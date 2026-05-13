package main

import "fmt"

type Weekday int

const (
	Sunday Weekday = iota + 1
	Monday
	Tuesday
	Wednesday
	Thursday
	Friday
	Saturday
)

// type status int

// const (
// 	Active   status = 100
// 	Inactive status = 200
// 	Pending  status = 300
// )

type Direction int

const (
	North Direction = iota
	East
	South
	West
)

func (d Direction) String() string {
	return [...]string{"North", "East", "South", "West"}[d]
}

type Permission int

const (
	Read    Permission = 1 << iota //1   (binary 0001)
	Write                          //2   (binary 0010)
	Execute                        //4	 (binary 0100)
)

type Size int

const (
	_ Size = iota
	Small
	Medium
	Large
)

type OrderStatus int

const (
	Pending OrderStatus = iota
	Processing
	Shipped
	Delivered
	Canceled
)

func (s OrderStatus) String() string {
	return [...]string{"Pending", "Processing", "Shipped", "Delivered", "Canceled"}[s]
}

func (s OrderStatus) IsActive() bool {
	return s == Pending || s == Processing || s == Shipped
}

type Order struct {
	id     int
	status OrderStatus
}

func main() {
	fmt.Println("Enums =============")
	// fmt.Println("Sunday =", Sunday)
	// fmt.Println("Monday =", Monday)
	// fmt.Println("Tuesday =", Tuesday)
	// fmt.Println("Wednesday =", Wednesday)
	// fmt.Println("Thursday =", Thursday)
	// fmt.Println("Friday =", Friday)
	// fmt.Println("Saturday =", Saturday)

	// fmt.Println("Status =============")
	// fmt.Println("Active =", Active)
	// fmt.Println("Inactive =", Inactive)
	// fmt.Println("Pending =", Pending)

	// fmt.Println(North)

	// perm := Read | Write | Execute
	// fmt.Println(perm)

	// if perm&Read != 0 {
	// 	fmt.Println("Read permission is set")
	// }

	// if perm&Write != 0 {
	// 	fmt.Println("Write permission is set")
	// }

	// if perm&Execute != 0 {
	// 	fmt.Println("Execute permission is set")
	// } else {
	// 	fmt.Println("Execute permission is not set")
	// }

	fmt.Println(Small)

}
