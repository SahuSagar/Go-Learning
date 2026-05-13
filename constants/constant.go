package main

import (
	"fmt"
)

const name string = "MTB"

const (
	a int     = 34
	b float64 = 3.14
	c string  = "mitro"
	d bool    = true
)

type status int

const (
	active status = iota + 1
	inactive
	pending
	deactive
)

func main() {
	fmt.Println(name)

	// const s = "hell , yaa !"
	// fmt.Println(s)

	// const age int = 45
	// fmt.Println(age)

	// sv := math.Sqrt(4)
	// fmt.Println(sv)

	fmt.Println(active)
	fmt.Println(inactive)
	fmt.Println(pending)
	fmt.Println(deactive)

}

// const a int = 12
// const b float64 = 3.13
// const name string = "Sahil"
// const isActivated bool = true
