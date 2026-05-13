package main

import (
	"fmt"
	"time"
)

func main() {

	// age := 24

	// switch {
	// case age < 18:
	// 	fmt.Println("minor")

	// case age >= 18 && age <= 55:
	// 	fmt.Println("best")

	// default:
	// 	fmt.Println("old")
	// }

	// switch time.Now().Weekday() {
	// case time.Saturday, time.Sunday:
	// 	fmt.Println("weekend")
	// default:
	// 	fmt.Println("weekday")
	// }

	switch day := time.Now().Weekday(); day {
	case time.Saturday, time.Sunday:
		fmt.Println("weekend")
	default:
		fmt.Println("weekday")
	}

	whatAmI :=
		func(i interface{}) {
			switch i.(type) {
			case int:
				fmt.Println("int =========")
			case string:
				fmt.Println("string =========")
			case bool:
				fmt.Println("bool =========")
			default:
				fmt.Printf("unknown type: %T\n", i)
			}

		}

	whatAmI(34.56)

}
