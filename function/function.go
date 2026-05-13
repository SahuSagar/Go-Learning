package main

import (
	"fmt"
	"strconv"
)

func greet(name string) string {
	return "Hello, " + name
}

func greetWithAge(name string, age int) string {
	return "Hello, " + name + ". You are " + strconv.Itoa(age) + " years old."
}

func sum(a, b int) int {
	return a + b
}

func multipleReturnValue(a, b int) (int, string) {
	return a + b, "helo"
}

func namedReturnValue(a, b int) (result int) {
	return a + b
}

func variadicFunction(a int, nums ...int) int {
	total := 0

	for _, num := range nums {
		total += num
	}
	return total * a
}

// Higher-order function
func apply(a, b int, operation func(int, int) int) int {
	return operation(a, b)
}

// Closure function
func closure(factor int) func(int) int {
	return func(x int) int {
		return x * factor
	}
}

func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("can't divide by 0")
	}

	return a / b, nil

}

func main() {
	// fmt.Println("Functions ==========")
	// message := greetWithAge("Nextech", 25)
	// fmt.Println(message)
	// fmt.Println(sum(12, 23))
	// fmt.Println(multipleReturnValue(12, 23))

	// result := namedReturnValue(23, 34)
	// fmt.Println(result)

	// val := []int{1, 2, 3, 4}
	// result := variadicFunction(1, val...)
	// fmt.Println(result)

	// Function as variable can be used in function scope
	// multiply := func(a, b int) int {
	// 	return a * b
	// }

	// result := multiply(12, 13)
	// fmt.Println(result)

	// Immediately invoked function
	// result := func(a, b int) int {
	// 	return a + b
	// }(3, 5)

	// fmt.Println(result)

	// add := func(a, b int) int {
	// 	return a + b
	// }
	// multiply := func(a, b int) int {
	// 	return a * b
	// }

	// fmt.Println(apply(1, 2, add))
	// fmt.Println(apply(1, 2, multiply))

	fmt.Println("main start ===========")
	defer fmt.Println("main end =======")

	// double := closure(2)
	// triple := closure(3)
	// fmt.Println(double(5))
	// fmt.Println(triple(5))

	// if result, err := divide(1, 0); err != nil {
	// 	fmt.Println(err)
	// } else {
	// 	fmt.Println(result)
	// }

	// Recrusive function
	var fact func(n int) int

	fact = func(n int) int {
		if n == 0 {
			return 1
		}
		return n * fact(n-1)
	}

	fmt.Println(fact(4))

}
