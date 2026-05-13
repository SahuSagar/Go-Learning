package main

import (
	"flag"
	"fmt"
)

var version string

func main() {
	fmt.Println("flags =========")
	// age := flag.Int("age", 23, "aging like a wine====")
	// flag.Parse()
	// fmt.Println(*age)

	var salary int
	flag.IntVar(&salary, "salary", 34, "motherfucker")
	flag.Parse()
	fmt.Println(salary)

	// fmt.Println("version =======", version)
}
